package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// course is what the writer needs to know of a book: where its pages go
// in the wiki (git-ignored: the books are copyrighted) and its names.
type course struct {
	dir   string // its folder under wiki/private/courses
	name  string // e.g. "Integrated Chinese 1", the reader's course tag
	title string // the course index's title, for all its levels
	id    string // prefixes its pages' and episodes' names, e.g. "br1"
	hsk   func(Lesson) string
	start int // days from today the first lesson's words are due
}

// integratedChinese is Integrated Chinese at a level (1 or 2).
func integratedChinese(level int) course {
	return course{
		dir: "integrated-chinese", name: fmt.Sprintf("Integrated Chinese %d", level), title: "Integrated Chinese",
		id: fmt.Sprintf("ic%d", level),
		hsk: func(l Lesson) string {
			switch {
			case l.Level >= 2:
				return "HSK3"
			case l.Number <= 11:
				return "HSK1"
			}
			return "HSK2"
		},
	}
}

// bridge is Bridge: A Practical Intermediate Chinese Course, volume 1,
// the learner's reactivation frontier. Its lessons' words are due a day
// after Integrated Chinese 2's, so the two courses alternate.
var bridge = course{
	dir: "bridge", name: "Bridge 1", title: "Bridge: A Practical Intermediate Chinese Course",
	id: "br1", hsk: func(Lesson) string { return "HSK4" }, start: 1,
}

// courseDir is where a course goes, relative to the wiki.
func (c course) courseDir() string { return wiki.PrivateCoursesDir + "/" + c.dir }

// writer writes a course's pages and episodes under a wiki.
type writer struct {
	wiki  string    // the wiki directory
	c     course    // the course
	today time.Time // the first lesson's words start today, later ones later
	links map[string]string
	store *wiki.Store // the progress, for carrying a renamed page's reviews
}

func (w writer) path(rel string) string { return filepath.Join(w.wiki, w.c.courseDir(), rel) }

func (w writer) write(rel, content string) error {
	p := w.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	if old, err := os.ReadFile(p); err == nil {
		content = keepNextReview(string(old), content)
	}
	return os.WriteFile(p, []byte(content), 0644)
}

var nextReviewLine = regexp.MustCompile(`(?m)^next_review: .*$`)

// keepNextReview carries an existing page's next_review into its rewrite,
// so rerunning ingest days later doesn't push the lesson's dates on.
func keepNextReview(old, content string) string {
	kept := nextReviewLine.FindString(old)
	if kept == "" {
		return content
	}
	done := false
	return nextReviewLine.ReplaceAllStringFunc(content, func(line string) string {
		if done {
			return line
		}
		done = true
		return kept
	})
}

// lessonID names a lesson's pages: "l1-03" for Integrated Chinese 1.
func (w writer) lessonID(l Lesson) string {
	if w.c.dir == "integrated-chinese" {
		return fmt.Sprintf("l%d-%02d", l.Level, l.Number)
	}
	return fmt.Sprintf("%s-%02d", w.c.id, l.Number)
}

// tags are a lesson's pages' tags.
func (w writer) tags(l Lesson) string {
	return fmt.Sprintf("%s, level-%d, lesson-%02d", w.c.dir, l.Level, l.Number)
}

// due spreads the course's new cards out: a lesson every two days.
func (w writer) due(l Lesson) string {
	return wiki.FormatDate(w.today.AddDate(0, 0, w.c.start+2*(l.Number-1)))
}

// cell makes text safe for a table cell: one line (merged OCR text can
// hold line breaks) and no pipes.
func cell(s string) string { return strings.ReplaceAll(oneLine(s), "|", "/") }

// oneLine joins text onto a single line, collapsing runs of whitespace.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// exampleLine writes an example as the wiki does:
// "- 我喝茶。(Wǒ hē chá.) — I drink tea."
func exampleLine(e Example) string {
	return fmt.Sprintf("%s (%s) — %s", e.Chinese, e.Pinyin, e.English)
}

func (w writer) vocabRel(l Lesson) string {
	slug := pinyin.Slug(l.TitlePin)
	if slug == "" {
		slug = "words"
	}
	return fmt.Sprintf("vocabulary/%s-%s.md", w.lessonID(l), slug)
}

// vocabPage writes a lesson's words as a vocabulary table, each with its
// pinyin, meaning and a sentence of the lesson using it.
func (w writer) vocabPage(l Lesson) error {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: vocabulary\nlevel: %s\nstatus: active\ntags: [%s]\nnext_review: %s\n---\n\n",
		w.c.hsk(l), w.tags(l), w.due(l))
	fmt.Fprintf(&b, "# %s (%s) %s: words of lesson %d\n\n", l.TitleZh, l.TitlePin, l.Title, l.Number)
	b.WriteString("| Word | Pinyin | Meaning | Example |\n|------|--------|---------|---------|\n")
	seen := map[string]bool{}
	for _, t := range l.Texts {
		for _, v := range t.Vocab {
			if seen[v.Chinese] {
				continue
			}
			seen[v.Chinese] = true
			meaning := v.Meaning
			if v.POS != "" {
				meaning += " (" + v.POS + ")"
			}
			ex := ""
			if v.Example != nil {
				ex = exampleLine(*v.Example)
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", cell(v.Chinese), cell(v.Pinyin), cell(meaning), cell(ex))
		}
	}
	return w.write(w.vocabRel(l), b.String())
}

// grammarPage writes a grammar point the wiki has no page for. A point with
// no pattern has nothing to ask, so it is a page to read, not a card.
func (w writer) grammarPage(l Lesson, g *GrammarPoint) error {
	slug := pinyin.Slug(strings.Join(hanKeysPinyin(g), " "))
	if slug == "" {
		slug = englishSlug(g.Title)
	}
	g.Page = w.grammarPrefix(l, g.Number) + slug + ".md"
	var b strings.Builder
	kind, pattern := "grammar", g.pattern()
	if pattern == "" {
		kind = "reference"
	}
	fmt.Fprintf(&b, "---\ntype: %s\nlevel: %s\nstatus: active\ntags: [%s]\nnext_review: %s\n---\n\n",
		kind, w.c.hsk(l), w.tags(l), w.due(l))
	fmt.Fprintf(&b, "# %s\n\n", g.Title)
	if pattern != "" {
		fmt.Fprintf(&b, "- **Pattern**: %s\n", pattern)
	}
	fmt.Fprintf(&b, "- **Source**: %s, lesson %d, grammar point %d\n\n", w.c.name, l.Number, g.Number)
	if g.Explanation != "" {
		fmt.Fprintf(&b, "## Explanation\n\n%s\n\n", g.Explanation)
	}
	writeExamples(&b, g.Examples)
	return w.write(g.Page, b.String())
}

// dropOldGrammar deletes the grammar pages an earlier run wrote for a
// lesson that this one didn't: a point's page is named for its pattern, so
// a better reading of the book would leave the old page beside the new.
func (w writer) dropOldGrammar(l Lesson) error {
	keep := map[string]bool{}
	for _, g := range l.Grammar {
		keep[filepath.Base(g.Page)] = true
	}
	pages, err := filepath.Glob(w.path("grammar/" + w.lessonID(l) + "-*.md"))
	if err != nil {
		return err
	}
	for _, p := range pages {
		if keep[filepath.Base(p)] {
			continue
		}
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

func writeExamples(b *strings.Builder, ex []Example) {
	if len(ex) == 0 {
		return
	}
	b.WriteString("## Example Sentences\n\n")
	for _, e := range ex {
		fmt.Fprintf(b, "- %s\n", oneLine(exampleLine(e)))
	}
	b.WriteString("\n")
}

// hanKeysPinyin gives the pinyin of a point's pattern from its examples'
// pinyin, for its file name; none when it can't be found.
func hanKeysPinyin(g *GrammarPoint) []string {
	var out []string
	for _, key := range g.keys() {
		key = strings.ReplaceAll(key, "...", "")
		for _, e := range g.Examples {
			syl := pinyin.ForHan(e.Chinese, e.Pinyin)
			if i := strings.Index(e.Chinese, key); i >= 0 && syl != nil {
				at := len(hanOnly(e.Chinese[:i]))
				n := len(hanOnly(key))
				if at+n <= len(syl) {
					out = append(out, strings.Join(syl[at:at+n], ""))
					break
				}
			}
		}
	}
	return out
}

func englishSlug(s string) string {
	var words []string
	for _, f := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if len(words) < 5 {
			words = append(words, f)
		}
	}
	if len(words) == 0 {
		return "point"
	}
	return strings.Join(words, "-")
}

// lessonPage writes a lesson's own page: its texts, words and grammar.
func (w writer) lessonPage(l Lesson) error {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: reference\nlevel: %s\nstatus: active\ntags: [%s]\n---\n\n", w.c.hsk(l), w.tags(l))
	fmt.Fprintf(&b, "# Lesson %d: %s %s (%s)\n\n## Texts\n\n", l.Number, l.Title, l.TitleZh, l.TitlePin)
	for _, t := range l.Texts {
		audio := "with its recording"
		if t.Audio == nil {
			audio = "no recording found"
		}
		fmt.Fprintf(&b, "- %s: %d lines, %s (in the reader)\n", t.Title, len(t.Lines), audio)
	}
	fmt.Fprintf(&b, "\n## Vocabulary\n\n- [[%s]]\n\n## Grammar\n\n", strings.TrimSuffix(w.c.courseDir()+"/"+w.vocabRel(l), ".md"))
	for _, g := range l.Grammar {
		if g.Link != "" {
			fmt.Fprintf(&b, "### %d. %s\n\nSee [[%s]].\n\n", g.Number, g.Title, g.Link)
			if g.Explanation != "" {
				fmt.Fprintf(&b, "%s\n\n", g.Explanation)
			}
			writeExamples(&b, g.Examples)
			continue
		}
		fmt.Fprintf(&b, "### %d. %s\n\nSee [[%s]].\n\n", g.Number, g.Title, strings.TrimSuffix(w.c.courseDir()+"/"+g.Page, ".md"))
	}
	return w.write(fmt.Sprintf("level%d/lesson-%02d.md", l.Level, l.Number), b.String())
}

// indexPage lists every lesson written so far, in order, with its English
// title and its topic (its texts).
func (w writer) indexPage() error {
	pages, err := filepath.Glob(w.path("level*/lesson-*.md"))
	if err != nil {
		return err
	}
	sort.Strings(pages)
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: reference\nlevel: %s\nstatus: active\ntags: [%s, course]\n---\n\n", w.c.hsk(Lesson{Level: 1, Number: 1}), w.c.dir)
	fmt.Fprintf(&b, "# %s\n\nThe course's lessons in order: each lesson's texts are in the reader with their recording, pinyin and English; its words join the reviews a lesson every two days.\n\n", w.c.title)
	for _, p := range pages {
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		page, err := wiki.ParsePage(p, data)
		if err != nil {
			return err
		}
		var topics []string
		inTexts := false
		for _, line := range strings.Split(page.Body, "\n") {
			switch {
			case strings.HasPrefix(line, "## "):
				inTexts = line == "## Texts"
			case inTexts && strings.HasPrefix(line, "- "):
				item := strings.TrimPrefix(line, "- ")
				if i := strings.LastIndex(item, ": "); i >= 0 {
					item = item[:i] // drop ": 6 lines, ..."
				}
				if _, topic, ok := strings.Cut(item, ": "); ok {
					item = topic // "Dialogue I: Greetings" is about greetings
				}
				topics = append(topics, item)
			}
		}
		rel, _ := filepath.Rel(filepath.Join(w.wiki), p) //nolint:errcheck // under the wiki
		fmt.Fprintf(&b, "- [[%s]] %s; topic: %s\n", strings.TrimSuffix(rel, ".md"), strings.TrimPrefix(page.Title, ""), strings.Join(topics, "; "))
	}
	return w.write("index.md", b.String())
}
