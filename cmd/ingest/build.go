package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

var debug = os.Getenv("INGEST_DEBUG") != ""

func debugf(format string, args ...any) {
	if debug {
		fmt.Fprintf(os.Stderr, format, args...)
	}
}

type wikiPage = model.Page

// counts of a run, the only thing it reports.
type report struct {
	lessons, episodes, withAudio, lines, timed, fallback int
	words, wordsNoExample, grammarLinked, grammarPages   int
	dropped, staleLeft                                   int // old pages a rerun deleted, and left with nothing in their place
	noPinyin, noEnglish, translated                      int
	ocr                                                  ocrCounts
}

func build(o options, src source, lessons []Lesson, tmp string) error {
	d := courseDict(o.wiki, lessons)
	fillPinyin(lessons, d)
	if o.translate {
		n, err := translate(lessons)
		if err != nil {
			return err
		}
		fmt.Printf("translated %d lines the book gives no English for\n", n)
	}
	findExamples(lessons)
	if o.translate {
		fmt.Printf("wrote examples for %d words no sentence of the course uses\n", inventExamples(lessons))
	}
	if o.audio {
		if err := placeAudio(o, src, lessons, tmp); err != nil {
			return err
		}
	}
	store := wiki.NewStore(o.wiki)
	defer store.Close() //nolint:errcheck // each move is committed when made
	w := writer{wiki: o.wiki, c: src.course, today: time.Now(), links: grammarLinks(o.wiki), store: store}
	var r report
	for li := range lessons {
		l := &lessons[li]
		for gi := range l.Grammar {
			g := &l.Grammar[gi]
			if g.Link = w.linkFor(g); g.Link != "" {
				r.grammarLinked++
				continue
			}
			if err := w.grammarPage(*l, g); err != nil {
				return err
			}
			r.grammarPages++
		}
		if err := w.dropOldGrammar(*l); err != nil {
			return err
		}
		for k := range l.Texts {
			if err := w.episode(*l, k); err != nil {
				return fmt.Errorf("lesson %d text %d: %w", l.Number, k+1, err)
			}
		}
		if err := w.vocabPage(*l); err != nil {
			return err
		}
		if err := w.lessonPage(*l); err != nil {
			return err
		}
		dropped, left, err := w.dropStale(*l)
		if err != nil {
			return fmt.Errorf("lesson %d: %w", l.Number, err)
		}
		r.dropped += dropped
		r.staleLeft += left
		r.add(*l)
	}
	if err := w.indexPage(); err != nil {
		return err
	}
	r.print()
	return nil
}

// grammarLinks maps the Chinese of each wiki grammar page's title and
// pattern to the page, for linking a lesson's points to it.
func grammarLinks(wikiDir string) map[string]string {
	links := map[string]string{}
	paths, _ := filepath.Glob(filepath.Join(wikiDir, "grammar", "*.md")) //nolint:errcheck // a fixed pattern
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		page, err := wiki.ParsePage(p, data)
		if err != nil {
			continue
		}
		link := "grammar/" + strings.TrimSuffix(filepath.Base(p), ".md")
		keys := hanKeys(page.Title)
		for _, line := range strings.Split(page.Body, "\n") {
			if strings.HasPrefix(strings.ToLower(line), "- **pattern") {
				keys = append(keys, hanKeys(line)...)
			}
		}
		for _, k := range keys {
			if _, taken := links[k]; !taken {
				links[k] = link
			}
		}
	}
	return links
}

// linkFor finds the wiki page of a point's pattern, by its longest key.
func (w writer) linkFor(g *GrammarPoint) string {
	best, link := 0, ""
	for _, k := range g.keys() {
		if l, ok := w.links[k]; ok && len(k) > best {
			best, link = len(k), l
		}
	}
	return link
}

func (r *report) add(l Lesson) {
	r.lessons++
	r.ocr.lines += l.OCR.lines
	r.ocr.low += l.OCR.low
	r.ocr.mid += l.OCR.mid
	r.ocr.high += l.OCR.high
	for _, t := range l.Texts {
		r.episodes++
		if t.Audio != nil {
			r.withAudio++
		}
		for _, line := range t.Lines {
			r.lines++
			if line.Timed {
				r.timed++
			} else {
				r.fallback++
			}
			if line.Pinyin == "" {
				r.noPinyin++
			}
			if line.English == "" {
				r.noEnglish++
			}
			if line.Translated {
				r.translated++
			}
		}
		for _, v := range t.Vocab {
			r.words++
			if v.Example == nil || v.Pinyin == "" || v.Meaning == "" {
				r.wordsNoExample++
			}
		}
	}
	for _, g := range l.Grammar {
		for _, e := range g.Examples {
			if e.Pinyin == "" || pinyin.Syllables(e.Pinyin) == nil {
				r.noPinyin++
			}
			if e.English == "" {
				r.noEnglish++
			}
		}
	}
}

func (r report) print() {
	fmt.Printf("lessons %d, episodes %d (%d with audio), lines %d (timed %d, fallback-timed %d, English by the tool %d)\n",
		r.lessons, r.episodes, r.withAudio, r.lines, r.timed, r.fallback, r.translated)
	fmt.Printf("vocabulary words %d (without pinyin, meaning or example: %d), grammar points linked %d, grammar pages %d\n",
		r.words, r.wordsNoExample, r.grammarLinked, r.grammarPages)
	fmt.Printf("lines and examples without pinyin %d, without English %d\n", r.noPinyin, r.noEnglish)
	if r.dropped > 0 {
		fmt.Printf("pages an earlier run wrote and this one did not, deleted %d (reviews carried to the page in each one's place)\n", r.dropped)
	}
	if r.staleLeft > 0 {
		fmt.Printf("grammar pages of points this run didn't find, left as they were %d\n", r.staleLeft)
	}
	if r.ocr.lines > 0 {
		fmt.Printf("scanned lines read %d: confidence below 0.5 %d, 0.5 to 0.9 %d, 0.9 and up %d\n", r.ocr.lines, r.ocr.low, r.ocr.mid, r.ocr.high)
	}
}
