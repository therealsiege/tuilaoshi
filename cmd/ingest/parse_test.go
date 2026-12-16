package main

import (
	"strings"
	"testing"
)

// A lesson in the book's layout, written for the test: a title, a text's
// heading and vocabulary, the text in pinyin and in characters, grammar,
// and the text in English.
const fixture = "Lesson 1: At the Park\n" +
	"\t第一课\t\t公园\n" +
	"Dì yī kè\tGōngyuán\n\n" +
	"Dialogue I: Meeting a Friend\n\n" +
	"Vocabulary\n" +
	"1.  公园\t\tgōngyuán\t\tn\t\tpark\n" +
	"2.  朋友\t\tpéngyou\t\tn\t\tfriend\n" +
	"3.  散步\t\tsànbù\t\tv\t\tto take a walk;\n" +
	"\t\t\t\t\t\tto stroll\n\n" +
	"Dialogue I\n\n" +
	"Xiǎo Míng:\tNǐ hǎo! Nǐ qù gōngyuán ma?\n" +
	"Xiǎo Hóng:\tDuì, wǒ qù sànbù.\n" +
	"Xiǎo Míng:\tWǒ yě qù.\n\n" +
	"Dialogue I\n" +
	"(In the street)\n" +
	"小明﹕你好！你去公园(1)吗？\n" +
	"小红﹕对，我去散步。\n" +
	"小明﹕我也去。\n\n" +
	"Grammar\n\n" +
	"1. The Particle 吗\n" +
	"A question ends with 吗 when the speaker expects a yes or a no, and the order of the words stays as in the statement.\n" +
	"(1)\t你去公园吗？\n" +
	"\tNǐ qù gōngyuán ma?\n" +
	"\t(Are you going to the park?)\n\n" +
	"English Text\n\n" +
	"Dialogue I\n" +
	"Xiao Ming:\tHi! Are you going to the park?\n" +
	"Xiao Hong:\tYes, I'm going for a walk.\n" +
	"Xiao Ming:\tMe too.\n"

func TestParseLesson(t *testing.T) {
	l := parseLesson(fixture, 1, 1)
	if l.Title != "At the Park" || l.TitleZh != "公园" || l.TitlePin != "Gōngyuán" {
		t.Errorf("titles %q %q %q", l.Title, l.TitleZh, l.TitlePin)
	}
	if len(l.Texts) != 1 {
		t.Fatalf("texts %d", len(l.Texts))
	}
	text := l.Texts[0]
	if text.Title != "Dialogue I: Meeting a Friend" || text.Narrative {
		t.Errorf("text %q narrative %t", text.Title, text.Narrative)
	}
	if len(text.Vocab) != 3 || text.Vocab[2].Meaning != "to take a walk; to stroll" || text.Vocab[0].Pinyin != "gōngyuán" || text.Vocab[0].POS != "n" {
		t.Errorf("vocab %+v", text.Vocab)
	}
	want := []Line{
		{Speaker: "小明", Chinese: "你好！你去公园吗？", Pinyin: "Nǐ hǎo! Nǐ qù gōngyuán ma?", English: "Hi! Are you going to the park?"},
		{Speaker: "小红", Chinese: "对，我去散步。", Pinyin: "Duì, wǒ qù sànbù.", English: "Yes, I'm going for a walk."},
		{Speaker: "小明", Chinese: "我也去。", Pinyin: "Wǒ yě qù.", English: "Me too."},
	}
	if len(text.Lines) != len(want) {
		t.Fatalf("lines %+v", text.Lines)
	}
	for i, w := range want {
		if text.Lines[i] != w {
			t.Errorf("line %d = %+v, want %+v", i, text.Lines[i], w)
		}
	}
	if len(l.Grammar) != 1 {
		t.Fatalf("grammar %+v", l.Grammar)
	}
	g := l.Grammar[0]
	if g.Title != "The Particle 吗" || !strings.Contains(g.Explanation, "yes or a no") || len(g.Examples) != 1 {
		t.Fatalf("grammar point %+v", g)
	}
	if e := g.Examples[0]; e.Chinese != "你去公园吗？" || e.Pinyin != "Nǐ qù gōngyuán ma?" || e.English != "Are you going to the park?" {
		t.Errorf("example %+v", e)
	}
}

func TestNarrativeLines(t *testing.T) {
	lines, narrative := textUnits([]string{"十月五日", "今天天气很好。我和朋友去", "公园散步。我们很高兴！"})
	want := []string{"十月五日", "今天天气很好。", "我和朋友去公园散步。", "我们很高兴！"}
	if !narrative || len(lines) != len(want) {
		t.Fatalf("narrative %t lines %+v", narrative, lines)
	}
	for i, w := range want {
		if lines[i].Chinese != w {
			t.Errorf("line %d = %q, want %q", i, lines[i].Chinese, w)
		}
	}
}

func TestLegacyFont(t *testing.T) {
	if legacyFont("Wǒ qù, nǐ hǎo") {
		t.Error("standard tone marks taken for the old font")
	}
	old := "Nî hâo. Zhër. Wô qù. Tà"
	if !legacyFont(old) {
		t.Fatal("the old font not recognised")
	}
	if got := decodeLegacy(old); got != "Nǐ hǎo. Zhèr. Wǒ qū. Tā" {
		t.Errorf("decoded %q", got)
	}
}

// A narrated quote, a name and a verb of saying before the colon, is prose,
// not a dialogue turn by "妈妈说" (#647).
func TestANarratedQuoteIsNotATurn(t *testing.T) {
	if who, _, ok := turn("妈妈说：“快起床！”"); ok {
		t.Errorf("a narrated quote taken for a turn by %q", who)
	}
	if who, speech, ok := turn("妈妈：快起床！"); !ok || who != "妈妈" || speech != "快起床！" {
		t.Errorf("a turn: %q %q %t", who, speech, ok)
	}
	lines, narrative := textUnits([]string{"早上妈妈叫我。", "妈妈说：“快起床！”", "我问：“几点了？”", "她说已经七点了。"})
	if !narrative {
		t.Fatalf("prose with narrated quotes read as dialogue: %+v", lines)
	}
	for _, l := range lines {
		if l.Speaker != "" {
			t.Errorf("a prose line with speaker %q: %q", l.Speaker, l.Chinese)
		}
	}
}

// A short line after prose that ends in a curly quote stands alone (#641).
func TestAShortLineAfterACurlyQuoteStandsAlone(t *testing.T) {
	b := readUnits([]string{"He said, “See you tomorrow.”", "Li You", "Then we all went home."}, englishSentences)
	if len(b.units) != 3 || b.units[1] != "Li You" {
		t.Errorf("units %q, want Li You alone between the sentences", b.units)
	}
}
