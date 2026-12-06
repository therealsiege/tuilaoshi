package claude

import (
	"strings"
	"testing"
)

func TestParseChapter(t *testing.T) {
	reply := "TITLE: 灵根孕育 石猴出世\nTEXT: 很久以前，有一座花果山。\n山上有一块石头。\n\n石头里出来一只猴子。欲知后事如何，且听下回分解。\nENGLISH: A stone monkey is born\non the Mountain of Flowers and Fruit."
	ch, err := ParseChapter(reply)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Title != "灵根孕育 石猴出世" {
		t.Errorf("title %q", ch.Title)
	}
	if want := "很久以前，有一座花果山。\n山上有一块石头。\n石头里出来一只猴子。欲知后事如何，且听下回分解。"; ch.Text != want {
		t.Errorf("text %q, want %q", ch.Text, want)
	}
	if ch.English != "A stone monkey is born on the Mountain of Flowers and Fruit." {
		t.Errorf("english %q", ch.English)
	}
}

func TestParseChapterAddsTheStorytellersEnding(t *testing.T) {
	ch, err := ParseChapter("TITLE: 第二回\nTEXT: 猴王去学本事。\nENGLISH: The Monkey King goes to learn.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(ch.Text, "\n"+StoryEnding) {
		t.Errorf("text %q doesn't end with the storyteller's words", ch.Text)
	}
	if _, err := ParseChapter("TITLE: 空\nENGLISH: nothing"); err == nil {
		t.Error("a reply without text should be an error")
	}
}

func TestParseChapterQuestions(t *testing.T) {
	ch, err := ParseChapter("TITLE: 题\nTEXT: 猴子出来了。欲知后事如何，且听下回分解。\nENGLISH: A monkey.\nQ: 谁出来了？ | 猴子 | 老虎 | 和尚\nQ: 坏的问题\n")
	if err != nil || len(ch.Questions) != 1 || ch.Questions[0].Ask != "谁出来了？" || ch.Questions[0].Choices[0] != "猴子" || len(ch.Questions[0].Choices) != 3 {
		t.Errorf("questions %+v %v", ch.Questions, err)
	}
	if strings.Contains(ch.English, "Q:") {
		t.Errorf("a question leaked into the English: %q", ch.English)
	}
}

// Labels written bold, as headings or with a full-width colon read the
// same as bare ones; a colon in the story itself is no label.
func TestParseChapterReadsLabelsHoweverWritten(t *testing.T) {
	for _, reply := range []string{
		"**TITLE:** 第二回\n**TEXT:** 祖师说：你去吧。且听下回分解。\n**Q:** 谁说话？ | 祖师 | 猴子\n**ENGLISH:** The master speaks.",
		"TITLE：第二回\nTEXT：祖师说：你去吧。且听下回分解。\nQ：谁说话？ | 祖师 | 猴子\nENGLISH：The master speaks.",
		"## Title: 第二回\n## Text:\n祖师说：你去吧。且听下回分解。\nQ: 谁说话？ | 祖师 | 猴子\n## English:\nThe master speaks.",
	} {
		ch, err := ParseChapter(reply)
		if err != nil || ch.Title != "第二回" || ch.Text != "祖师说：你去吧。且听下回分解。" ||
			len(ch.Questions) != 1 || ch.Questions[0].Ask != "谁说话？" || strings.TrimSpace(ch.English) != "The master speaks." {
			t.Errorf("%q: got %+v %v", reply, ch, err)
		}
	}
}

// A question whose choices are set apart with a full-width ｜ is kept.
func TestParseChapterQuestionWithFullWidthBars(t *testing.T) {
	ch, err := ParseChapter("TITLE: 题\nTEXT: 猴子出来了。且听下回分解。\nQ: 谁出来了？｜猴子｜老虎 | 和尚\n")
	if err != nil || len(ch.Questions) != 1 || ch.Questions[0].Ask != "谁出来了？" ||
		len(ch.Questions[0].Choices) != 3 || ch.Questions[0].Choices[1] != "老虎" {
		t.Errorf("questions %+v %v", ch.Questions, err)
	}
}
