package main

import "testing"

// A lesson laid out as Bridge lays its lessons, written for the test.

func TestBridgeRow(t *testing.T) {
	w, printed, ok := bridgeRow("3. 熟悉\t（动）\tshuxi\tto know well\t乙")
	if !ok || w.Chinese != "熟悉" || w.POS != "v" || printed != "shuxi" || w.Meaning != "to know well" {
		t.Errorf("%+v %q %t", w, printed, ok)
	}
	if _, _, ok := bridgeRow("他们很熟悉这个地方。"); ok {
		t.Error("a sentence read as a row")
	}
}

func TestParseBridge(t *testing.T) {
	big := func(text string, page int, x, y float64) bline {
		b := line(text, page, x, y, 0)
		b.H = 0.03
		return b
	}
	lines := []bline{
		big("第一课", 1, 0.4, 0.1),
		line("一 我的朋友", 1, 0.3, 0.2, 0),
		line("我有一个好朋友，他叫小王。", 1, 0.1, 0.3, 0),
		line("我们常常一起去公园散步。", 1, 0.05, 0.33, 0),
		line("二 生词", 1, 0.4, 0.5, 0),
		line("1. 朋友\t（名）\tpengyou\tfriend\t甲", 1, 0.05, 0.55, 0),
		line("amigo", 1, 0.5, 0.57, 0),
		line("2. 散步\t（动）\tsanbu\tto take a walk\t乙", 1, 0.05, 0.6, 0),
		line("三 词语例释", 2, 0.35, 0.1, 0),
		line("（一）常常", 2, 0.06, 0.15, 0),
		line("表示动作多次发生。", 2, 0.11, 0.18, 0),
		line("他常常来看我。", 2, 0.2, 0.21, 0),
		line("五 练习", 2, 0.4, 0.5, 0),
		line("用下面的词造句。", 2, 0.1, 0.55, 0),
		big("第二课", 3, 0.4, 0.1),
		line("今天下雨了。", 3, 0.1, 0.3, 0),
	}
	ls := parseBridge(lines)
	if len(ls) != 2 || ls[0].Number != 1 || ls[1].Number != 2 {
		t.Fatalf("lessons %d", len(ls))
	}
	l := ls[0]
	if l.TitleZh != "我的朋友" || len(l.Texts) != 1 || len(l.Texts[0].Lines) != 2 {
		t.Fatalf("title %q texts %+v", l.TitleZh, l.Texts)
	}
	if v := l.Texts[0].Vocab; len(v) != 2 || v[1].Meaning != "to take a walk" {
		t.Errorf("words %+v", v)
	}
	if g := l.Grammar; len(g) != 1 || g[0].Title != "常常" || len(g[0].Examples) != 1 || g[0].Explanation == "" {
		t.Errorf("points %+v", g)
	}
}
