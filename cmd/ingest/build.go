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
	noPinyin, noEnglish, translated                      int
}

func build(o options, lessons []Lesson, tmp string) error {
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
		if err := placeAudio(o, lessons, tmp); err != nil {
			return err
		}
	}
	w := writer{wiki: o.wiki, today: time.Now(), links: grammarLinks(o.wiki)}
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
		r.add(*l)
	}
	if err := w.indexPage(); err != nil {
		return err
	}
	r.print()
	return nil
}

// placeAudio transcribes the CDs of the parts the lessons are in and finds
// each text's recording among them.
func placeAudio(o options, lessons []Lesson, tmp string) error {
	tracks := map[int][]track{}
	for _, l := range lessons {
		part := 1
		if l.Number > 11 {
			part = 2
		}
		if _, done := tracks[part]; done {
			continue
		}
		paths, err := partTracks(o.books, part)
		if err != nil {
			return err
		}
		for i, p := range paths {
			tr, err := transcribe(p, o, tmp)
			if err != nil {
				return fmt.Errorf("transcribe %s: %w", filepath.Base(p), err)
			}
			tracks[part] = append(tracks[part], tr)
			debugf("  part %d: heard %d of %d\n", part, i+1, len(paths))
		}
	}
	for li := range lessons {
		part := 1
		if lessons[li].Number > 11 {
			part = 2
		}
		for ti := range lessons[li].Texts {
			findAudio(&lessons[li].Texts[ti], tracks[part])
		}
	}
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
	for _, k := range hanKeys(g.Title) {
		if l, ok := w.links[k]; ok && len(k) > best {
			best, link = len(k), l
		}
	}
	return link
}

func (r *report) add(l Lesson) {
	r.lessons++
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
}
