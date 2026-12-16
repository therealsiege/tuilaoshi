package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic scans, written for the tests: what Vision might give for a
// page, and lines of a lesson once read.

func TestPageLines(t *testing.T) {
	p := ocrPage{Obs: []ocrObs{
		{T: "pengyou", C: 1, X: 0.40, Y: 0.200, W: 0.1, H: 0.02},
		{T: "1. 朋友", C: 0.5, X: 0.10, Y: 0.201, W: 0.1, H: 0.02},
		{T: "n", C: 1, X: 0.55, Y: 0.199, W: 0.01, H: 0.02},
		{T: "friend", C: 1, X: 0.60, Y: 0.200, W: 0.1, H: 0.02},
		{T: "我们是好朋友。", C: 1, X: 0.10, Y: 0.30, W: 0.3, H: 0.02},
		{T: "第二行", C: 0.3, X: 0.10, Y: 0.10, W: 0.1, H: 0.02},
	}}
	got := pageLines(p)
	if len(got) != 3 {
		t.Fatalf("lines %d", len(got))
	}
	if got[0].Text != "第二行" || got[2].Text != "我们是好朋友。" {
		t.Errorf("order %q %q", got[0].Text, got[2].Text)
	}
	if got[1].Text != "1. 朋友\tpengyou\tn\tfriend" || got[1].Conf != 0.5 {
		t.Errorf("row %q conf %v", got[1].Text, got[1].Conf)
	}
}

func TestVocabRow(t *testing.T) {
	for _, c := range []struct {
		in, zh, printed, pos, meaning string
	}{
		{"1. 開學\t开学\tkaixue\tv\tto begin school", "开学", "kaixue", "v", "to begin school"},
		{"12.朋友\tpengyou n friend", "朋友", "pengyou", "n", "friend"},
		{"3. 图书馆\ttushuguan\tlibrary", "图书馆", "tushuguan", "", "library"},
	} {
		w, printed, ok := vocabRow(c.in)
		if !ok || w.Chinese != c.zh || printed != c.printed || w.POS != c.pos || w.Meaning != c.meaning {
			t.Errorf("%q: %+v %q %t", c.in, w, printed, ok)
		}
	}
	if _, _, ok := vocabRow("我们是好朋友。"); ok {
		t.Error("a sentence read as a row")
	}
}

func TestToneless(t *testing.T) {
	if toneless("péngyou") != "pengyou" || toneless("lǜshī") != "lushi" || toneless("Peng you") != "pengyou" {
		t.Errorf("%q %q", toneless("péngyou"), toneless("lǜshī"))
	}
	if pin, rest := pinyinPrefix("tushuguan n library", 3); pin != "tushuguan" || rest != "n library" {
		t.Errorf("prefix %q %q", pin, rest)
	}
}

func TestSimilar(t *testing.T) {
	if s := similar("我们是好朋友。", "我們是好朋友"); s < 0.8 {
		t.Errorf("same text %v", s)
	}
	if s := similar("今天天气很好。", "他明年去北京。"); s > 0.3 {
		t.Errorf("other text %v", s)
	}
}

func line(text string, page int, x, y float64, trad int) bline {
	return bline{Text: text, Page: page, X: x, Y: y, H: 0.02, Conf: 1, Trad: trad}
}

func TestIC2Texts(t *testing.T) {
	// a page in traditional characters, read in simplified (scannedLines
	// counts the characters it changed), and the same page in simplified
	trad := []bline{
		line("第一课 开学", 1, 0.4, 0.08, 2),
		line("Narrative", 1, 0.45, 0.40, 0),
		line("今天是星期一，学校开学了。", 1, 0.1, 0.45, 2),
		line("小明很高兴。", 1, 0.1, 0.48, 1),
		line("Dialogue", 1, 0.45, 0.55, 0),
		line("小明：你好！你也是新同学吗？", 1, 0.1, 0.60, 2),
		line("小红：对，我是新同学。", 1, 0.1, 0.64, 2),
		line("我们一起去吧。", 1, 0.2, 0.67, 1),
	}
	simp := []bline{
		line("第一课 开学", 2, 0.4, 0.08, 0),
		line("Narrative", 2, 0.45, 0.40, 0),
		line("今天是星期一，学校开学了。", 2, 0.1, 0.45, 0),
		line("小明很高兴。", 2, 0.1, 0.48, 0),
		line("Dialogue", 2, 0.45, 0.55, 0),
		line("小明：你好！你也是新同学吗？", 2, 0.1, 0.60, 0),
		line("小红：对，我是新同学。", 2, 0.1, 0.64, 0),
		line("我们一起去吧。", 2, 0.2, 0.67, 0),
		line("一张图", 2, 0.4, 0.95, 0),
	}
	title, texts := ic2Texts([][]bline{trad, simp})
	if title != "开学" || len(texts) != 2 {
		t.Fatalf("title %q texts %d", title, len(texts))
	}
	if n := len(texts[0].Lines); !texts[0].Narrative || n != 2 {
		t.Errorf("narrative %d lines", n)
	}
	d := texts[1].Lines
	if len(d) != 2 || d[0].Speaker != "小明" || d[1].Chinese != "对，我是新同学。我们一起去吧。" {
		t.Errorf("dialogue %+v", d)
	}
}

func TestScannedGrammar(t *testing.T) {
	lines := []bline{
		line("1. 一边…一边", 8, 0.4, 0.1, 0),
		line("This pattern says two actions happen at the same time, one going on while the other does.", 8, 0.1, 0.15, 0),
		line("a. 他一边吃饭一边看书。", 8, 0.1, 0.2, 2),
		line("a. 他一边吃饭一边看书。", 8, 0.1, 0.23, 0),
		line("He reads while he eats.", 8, 0.15, 0.26, 0),
		line("2. 才", 8, 0.4, 0.3, 0),
		line("我九点才起床。", 8, 0.1, 0.35, 0),
		line("I didn't get up until", 8, 0.15, 0.38, 0),
		line("nine.", 8, 0.15, 0.40, 0),
	}
	g := scannedGrammar(lines)
	if len(g) != 2 || g[0].Title != "一边…一边" || !strings.Contains(g[0].Explanation, "same time") {
		t.Fatalf("points %+v", g)
	}
	if len(g[0].Examples) != 1 || g[0].Examples[0].Chinese != "他一边吃饭一边看书。" || g[0].Examples[0].English != "He reads while he eats." {
		t.Errorf("example %+v", g[0].Examples)
	}
	if e := g[1].Examples; len(e) != 1 || e[0].English != "I didn't get up until nine." {
		t.Errorf("wrapped English %+v", e)
	}
}

// A page whose cache was cut off mid-write (ctrl-c, a crash) is read
// again, not failed on every run; the write itself leaves no half file
// (#826).
func TestACutOffPageCacheIsReadAgain(t *testing.T) {
	s := scanned{path: "book.pdf", cache: t.TempDir()}
	if s.cached(1) {
		t.Error("a page never read is cached")
	}
	if err := s.cachePage(1, ocrPage{Width: 10, Height: 20}); err != nil {
		t.Fatal(err)
	}
	if !s.cached(1) {
		t.Error("a page read isn't cached")
	}
	if err := os.WriteFile(s.pageCache(2), []byte(`{"width":10,"obs":[`), 0600); err != nil {
		t.Fatal(err)
	}
	if s.cached(2) {
		t.Error("a page cut off mid-write counts as cached")
	}
	left, err := filepath.Glob(filepath.Join(filepath.Dir(s.pageCache(1)), "*"))
	if err != nil || len(left) != 2 {
		t.Errorf("the cache holds only the two pages: %v %v", left, err)
	}
}
