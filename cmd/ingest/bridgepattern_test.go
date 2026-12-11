package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The sentences here are written for the tests, laid out as the book's.

func TestBridgePattern(t *testing.T) {
	for _, c := range []struct{ name, heading, explanation, want string }{
		{"quoted", "（一）他居然忘了我的名字", "“居然”，副词。与“竟然”同义。", "居然"},
		{"loose quotes", "（一）他居然忘了我的名字", "〝居然””，副词。", "居然"},
		{"noted at the end", "（二）天慢慢黑了下来（“下来2”）", "趋向补语“•••下来”有引申义。", "下来"},
		{"two parts", "（三）妹妹既会唱歌又会跳舞", "“既••又⋯•”表示并列。", "既…又…"},
		{"一 read as a dash", "（四）小李一到家就睡了", "用“—••就••”的句子。", "一…就…"},
		{"one character misread", "（五）难怪他不高兴", "“难柽”，副词。", "难怪"},
		{"not in the heading", "（六）怪可怜的", "“圣”，副词。后边加“的”。", ""},
		{"three characters, one apart", "（七）只要有时间我就去", "“只有时”后边用“就”。", ""},
		{"nothing quoted", "（八）谁会相信这样的话？", "这是一个反问句。", ""},
	} {
		if got := bridgePattern(c.heading, c.explanation); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestBridgePoints(t *testing.T) {
	lines := []bline{
		line("（一）他居然忘了我的名字", 1, 0.06, 0.1, 0),
		line("“居然”，副词。表示没有想到，多用于说话人觉得奇怪的", 1, 0.11, 0.13, 0),
		line("事情。例如：", 1, 0.06, 0.16, 0), // the explanation's tail, at the margin
		line("（1）他居然不认识我。", 1, 0.2, 0.19, 0),
		line("（=）谁会相信这样的话？", 1, 0.07, 0.22, 0),
		line("这是一个反问句。", 1, 0.11, 0.25, 0),
		line("（1）谁不想去呢？", 2, 0.2, 0.1, 0), // a page of examples, the margin theirs
	}
	got := bridgePoints(lines, false)
	if len(got) != 2 {
		t.Fatalf("points %d: %+v", len(got), got)
	}
	if g := got[0]; g.Pattern != "居然" || g.NoPattern || len(g.Examples) != 1 || !strings.HasSuffix(g.Explanation, "事情。例如：") {
		t.Errorf("first %+v", g)
	}
	if g := got[1]; g.Pattern != "" || !g.NoPattern {
		t.Errorf("second %+v", g)
	}
	if g := bridgePoints(lines[:4], true)[0]; g.Pattern != g.Title {
		t.Errorf("a word in use is its heading: %+v", g)
	}
}

func TestWriteBridgeGrammar(t *testing.T) {
	dir := t.TempDir()
	w := writer{wiki: dir, c: bridge, today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := Lesson{Level: 1, Number: 2, Grammar: []GrammarPoint{
		{Number: 1, Title: "妹妹既会唱歌，又会跳舞", Pattern: "既…又…", Explanation: "表示并列。"},
		{Number: 2, Title: "谁会相信，这样的话？", NoPattern: true, Explanation: "反问句。"},
	}}
	old := w.lessonID(l) + "-1-old.md"
	other := w.lessonID(Lesson{Level: 1, Number: 3}) + "-1-kept.md"
	for _, name := range []string{old, other} {
		if err := w.write("grammar/"+name, "x"); err != nil {
			t.Fatal(err)
		}
	}
	for i := range l.Grammar {
		if err := w.grammarPage(l, &l.Grammar[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.dropOldGrammar(l); err != nil {
		t.Fatal(err)
	}
	var names, patterns []string
	cards := 0
	pages, _ := filepath.Glob(w.path("grammar/*.md")) //nolint:errcheck // a fixed pattern
	for _, p := range pages {
		names = append(names, filepath.Base(p))
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if page, err := wiki.ParsePage(p, data); err == nil {
			for _, c := range wiki.CardsFromPages([]wikiPage{page}) {
				cards++
				patterns = append(patterns, c.Chinese)
			}
		}
	}
	if len(names) != 3 || slices.Contains(names, old) || !slices.Contains(names, other) {
		t.Errorf("pages %v", names)
	}
	if cards != 1 || patterns[0] != "既…又…" {
		t.Errorf("cards %v", patterns)
	}
}
