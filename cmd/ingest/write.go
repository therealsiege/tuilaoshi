package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// courseDir is where the course goes in the wiki (git-ignored).
const courseDir = wiki.PrivateCoursesDir + "/integrated-chinese"

const courseName = "Integrated Chinese 1"

// writer writes a course's pages and episodes under a wiki.
type writer struct {
	wiki  string    // the wiki directory
	today time.Time // the first lesson's words start today, later ones later
	links map[string]string
}

func (w writer) path(rel string) string { return filepath.Join(w.wiki, courseDir, rel) }

func (w writer) write(rel, content string) error {
	p := w.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0644)
}

func lessonID(l Lesson) string { return fmt.Sprintf("l%d-%02d", l.Level, l.Number) }

func level(l Lesson) string {
	if l.Number <= 11 {
		return "HSK1"
	}
	return "HSK2"
}

// due spreads the course's new cards out: a lesson every two days.
func (w writer) due(l Lesson) string {
	return wiki.FormatDate(w.today.AddDate(0, 0, 2*(l.Number-1)))
}

func cell(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "|", "/") }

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
	return fmt.Sprintf("vocabulary/%s-%s.md", lessonID(l), slug)
}

// vocabPage writes a lesson's words as a vocabulary table, each with its
// pinyin, meaning and a sentence of the lesson using it.
func (w writer) vocabPage(l Lesson) error {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: vocabulary\nlevel: %s\nstatus: active\ntags: [integrated-chinese, level-%d, lesson-%02d]\nnext_review: %s\n---\n\n",
		level(l), l.Level, l.Number, w.due(l))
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

// grammarPage writes a grammar point the wiki has no page for.
func (w writer) grammarPage(l Lesson, g *GrammarPoint) error {
	slug := pinyin.Slug(strings.Join(hanKeysPinyin(g), " "))
	if slug == "" {
		slug = englishSlug(g.Title)
	}
	g.Page = fmt.Sprintf("grammar/%s-%d-%s.md", lessonID(l), g.Number, slug)
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: grammar\nlevel: %s\nstatus: active\ntags: [integrated-chinese, level-%d, lesson-%02d]\nnext_review: %s\n---\n\n",
		level(l), l.Level, l.Number, w.due(l))
	fmt.Fprintf(&b, "# %s\n\n", g.Title)
	pattern := strings.Join(hanKeys(g.Title), " / ")
	if pattern == "" {
		pattern = g.Title
	}
	fmt.Fprintf(&b, "- **Pattern**: %s\n- **Source**: %s, lesson %d, grammar point %d\n\n", pattern, courseName, l.Number, g.Number)
	if g.Explanation != "" {
		fmt.Fprintf(&b, "## Explanation\n\n%s\n\n", g.Explanation)
	}
	writeExamples(&b, g.Examples)
	return w.write(g.Page, b.String())
}

func writeExamples(b *strings.Builder, ex []Example) {
	if len(ex) == 0 {
		return
	}
	b.WriteString("## Example Sentences\n\n")
	for _, e := range ex {
		fmt.Fprintf(b, "- %s\n", exampleLine(e))
	}
	b.WriteString("\n")
}

// hanKeysPinyin gives the pinyin of a point's pattern from its examples'
// pinyin, for its file name; none when it can't be found.
func hanKeysPinyin(g *GrammarPoint) []string {
	var out []string
	for _, key := range hanKeys(g.Title) {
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
	fmt.Fprintf(&b, "---\ntype: reference\nlevel: %s\nstatus: active\ntags: [integrated-chinese, level-%d, lesson-%02d]\n---\n\n", level(l), l.Level, l.Number)
	fmt.Fprintf(&b, "# Lesson %d: %s %s (%s)\n\n## Texts\n\n", l.Number, l.Title, l.TitleZh, l.TitlePin)
	for _, t := range l.Texts {
		audio := "with its recording"
		if t.Audio == nil {
			audio = "no recording found"
		}
		fmt.Fprintf(&b, "- %s: %d lines, %s (in the reader)\n", t.Title, len(t.Lines), audio)
	}
	fmt.Fprintf(&b, "\n## Vocabulary\n\n- [[%s]]\n\n## Grammar\n\n", strings.TrimSuffix(courseDir+"/"+w.vocabRel(l), ".md"))
	for _, g := range l.Grammar {
		if g.Link != "" {
			fmt.Fprintf(&b, "### %d. %s\n\nSee [[%s]].\n\n", g.Number, g.Title, g.Link)
			if g.Explanation != "" {
				fmt.Fprintf(&b, "%s\n\n", g.Explanation)
			}
			writeExamples(&b, g.Examples)
			continue
		}
		fmt.Fprintf(&b, "### %d. %s\n\nSee [[%s]].\n\n", g.Number, g.Title, strings.TrimSuffix(courseDir+"/"+g.Page, ".md"))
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
	b.WriteString("---\ntype: reference\nlevel: HSK2\nstatus: active\ntags: [integrated-chinese, course]\n---\n\n")
	fmt.Fprintf(&b, "# %s\n\nThe course's lessons in order: each lesson's dialogues are in the reader with their recording, pinyin and English; its words join the reviews a lesson every two days.\n\n", courseName)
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
