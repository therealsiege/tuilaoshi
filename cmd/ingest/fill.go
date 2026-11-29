package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// courseDict knows the pinyin of the wiki's words and of everything in
// the course written with its pinyin, for lines the book gives without.
func courseDict(wikiDir string, lessons []Lesson) *pinyin.Dict {
	d := pinyin.NewDict()
	for _, l := range lessons {
		for _, t := range l.Texts {
			for _, w := range t.Vocab {
				d.Add(w.Chinese, w.Pinyin)
			}
			for _, line := range t.Lines {
				d.AddText(line.Chinese, line.Pinyin)
			}
		}
		for _, g := range l.Grammar {
			for _, e := range g.Examples {
				d.AddText(e.Chinese, e.Pinyin)
			}
		}
	}
	_ = filepath.Walk(wikiDir, func(path string, info os.FileInfo, err error) error { //nolint:errcheck // best effort
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		p, err := wiki.ParsePage(path, data)
		if err != nil {
			return nil
		}
		for _, c := range wiki.CardsFromPages([]wikiPage{p}) {
			d.Add(c.Chinese, c.Pinyin)
		}
		return nil
	})
	return d
}

var punctPinyin = strings.NewReplacer("，", ",", "。", ".", "？", "?", "！", "!", "、", ",", "：", ":", "；", ";", "“", "\"", "”", "\"")

// dictPinyin spells a line from the dictionary, a syllable a character;
// it returns "" when a character's reading is unknown.
func dictPinyin(d *pinyin.Dict, chinese string) string {
	var b strings.Builder
	for _, r := range chinese {
		switch {
		case isHan(r):
			s := d.Char(r)
			if s == "" {
				return ""
			}
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(s)
		case strings.ContainsRune("，。？！、：；", r):
			b.WriteString(punctPinyin.Replace(string(r)))
		}
	}
	return b.String()
}

// fillPinyin gives pinyin to the lines, examples and words without it.
func fillPinyin(lessons []Lesson, d *pinyin.Dict) {
	for li := range lessons {
		l := &lessons[li]
		for ti := range l.Texts {
			for i := range l.Texts[ti].Lines {
				line := &l.Texts[ti].Lines[i]
				if line.Pinyin == "" || pinyin.ForHan(line.Chinese, line.Pinyin) == nil && len(pinyin.Syllables(line.Pinyin))*2 < hanOf(line.Chinese) {
					line.Pinyin = dictPinyin(d, line.Chinese)
				}
			}
		}
		for gi := range l.Grammar {
			for ei := range l.Grammar[gi].Examples {
				if e := &l.Grammar[gi].Examples[ei]; e.Pinyin == "" {
					e.Pinyin = dictPinyin(d, e.Chinese)
				}
			}
		}
	}
}

// findExamples gives each word the first line of its lesson using it,
// or of the lesson's grammar examples, or of any lesson.
func findExamples(lessons []Lesson) {
	var all []Example
	for _, l := range lessons {
		all = append(all, lessonSentences(l)...)
	}
	for li := range lessons {
		own := lessonSentences(lessons[li])
		for ti := range lessons[li].Texts {
			for wi := range lessons[li].Texts[ti].Vocab {
				w := &lessons[li].Texts[ti].Vocab[wi]
				key, _, _ := strings.Cut(strings.ReplaceAll(w.Chinese, "…", "..."), "...")
				for _, pool := range [][]Example{own, all} {
					if e := firstWith(pool, key); e != nil {
						w.Example = e
						break
					}
				}
			}
		}
	}
}

func lessonSentences(l Lesson) []Example {
	var out []Example
	for _, t := range l.Texts {
		for _, line := range t.Lines {
			out = append(out, Example{Chinese: line.Chinese, Pinyin: line.Pinyin, English: line.English})
		}
	}
	for _, g := range l.Grammar {
		out = append(out, g.Examples...)
	}
	return out
}

func firstWith(pool []Example, key string) *Example {
	for _, e := range pool {
		if key != "" && strings.Contains(e.Chinese, key) && e.Pinyin != "" && e.English != "" {
			e := e
			return &e
		}
	}
	return nil
}

// loadKey reads the API key from the game's env file when the
// environment has none.
func loadKey() {
	if claude.KeyPresent() {
		return
	}
	home, _ := os.UserHomeDir() //nolint:errcheck // no key then
	f, err := os.Open(filepath.Join(home, ".config/tuilaoshi/env"))
	if err != nil {
		return
	}
	defer f.Close() //nolint:errcheck // read-only
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimPrefix(trim(sc.Text()), "export "), "=")
		if ok && trim(k) == "ANTHROPIC_API_KEY" {
			_ = os.Setenv("ANTHROPIC_API_KEY", strings.Trim(trim(v), `"'`)) //nolint:errcheck // checked by Ready
		}
	}
}

const translateSystem = `You translate short Chinese sentences from a beginners' textbook into natural, plain English for an English-speaking learner. Reply with only a JSON array of strings, one translation per input, in order.`

// translate writes English for the lines and examples the book gives
// without, through Claude, a few at a time. It reports how many it wrote.
func translate(lessons []Lesson) (int, error) {
	type slot struct {
		zh  string
		set func(string)
	}
	var todo []slot
	for li := range lessons {
		l := &lessons[li]
		for ti := range l.Texts {
			for i := range l.Texts[ti].Lines {
				line := &l.Texts[ti].Lines[i]
				if line.English == "" {
					todo = append(todo, slot{line.Chinese, func(s string) { line.English, line.Translated = s, true }})
				}
			}
		}
		for gi := range l.Grammar {
			for ei := range l.Grammar[gi].Examples {
				if e := &l.Grammar[gi].Examples[ei]; e.English == "" {
					todo = append(todo, slot{e.Chinese, func(s string) { e.English = s }})
				}
			}
		}
		if l.Title == "" && l.TitleZh != "" {
			todo = append(todo, slot{l.TitleZh, func(s string) { l.Title = strings.Trim(s, ". ") }})
		}
	}
	if len(todo) == 0 {
		return 0, nil
	}
	loadKey()
	client := claude.New()
	if !client.Ready() {
		return 0, fmt.Errorf("%d lines need English: %s", len(todo), claude.NeedsKey)
	}
	done := 0
	for start := 0; start < len(todo); start += 15 {
		batch := todo[start:min(start+15, len(todo))]
		var zh []string
		for _, s := range batch {
			zh = append(zh, s.zh)
		}
		in, _ := json.Marshal(zh) //nolint:errcheck // strings
		var en []string
		for try := 0; try < 3 && len(en) != len(batch); try++ {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			reply, err := client.ChatAs(ctx, translateSystem, nil, string(in))
			cancel()
			if err != nil {
				return done, err
			}
			en = nil
			if a, b := strings.Index(reply, "["), strings.LastIndex(reply, "]"); a >= 0 && b > a {
				_ = json.Unmarshal([]byte(reply[a:b+1]), &en) //nolint:errcheck // checked by length
			}
		}
		if len(en) != len(batch) {
			fmt.Fprintf(os.Stderr, "ingest: translation batch at %d: %d answers for %d, skipped\n", start, len(en), len(batch))
			continue
		}
		for i, s := range batch {
			if e := trim(en[i]); e != "" {
				s.set(e)
				done++
			}
		}
	}
	return done, nil
}
