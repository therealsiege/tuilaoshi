package mobile

import (
	"strings"
	"testing"
)

func TestBeforeAFestivalTheQuizCountsDown(t *testing.T) {
	c := openCore(t)
	if err := c.FestivalDay("2026-11-23"); err != nil {
		t.Fatal(err)
	}
	f := decode[festivalOut](t)(c.Festival())
	if !f.OK || f.On || f.Days != 29 || f.Name == "" || f.Pinyin == "" || len(f.Words) == 0 || len(f.Questions) != 0 || f.Text != "" {
		t.Fatalf("late November: %+v", f)
	}
	if f = decode[festivalOut](t)(c.FestivalAsk(0)); f.Asking != nil || f.Note == "" {
		t.Errorf("a question opened before the festival: %+v", f)
	}
}

// On the festival a miss shuts a question for the day; the next day both
// right pay each question and the festival's 元宝.
func TestTheFestivalQuizPays(t *testing.T) {
	c := openCore(t)
	if err := c.FestivalDay("2026-12-22"); err != nil {
		t.Fatal(err)
	}
	f := decode[festivalOut](t)(c.Festival())
	if !f.On || f.Text == "" || f.TextEnglish == "" || len(f.Questions) != 2 || f.Added != len(f.Words) || f.Questions[0].State != "open" || f.Questions[0].Pinyin == "" {
		t.Fatalf("on the solstice: %+v", f)
	}
	if _, err := c.FestivalAnswer(0); err == nil {
		t.Error("answered with no question open")
	}
	f = decode[festivalOut](t)(c.FestivalAsk(0))
	a := f.Asking
	if a == nil || a.N != 0 || len(a.Choices) < 2 || a.Answered != -1 || a.Right != -1 || a.Question.Pinyin == "" {
		t.Fatalf("the question, its answer hidden: %+v", a)
	}
	wrong := 0
	if wrong == rightChoice(t, c) {
		wrong = 1
	}
	f = decode[festivalOut](t)(c.FestivalAnswer(wrong))
	if f.Asking == nil || f.Asking.Answered != wrong || f.Asking.Right < 0 || f.Paid || !strings.Contains(f.Note, "tomorrow") || f.Questions[0].State != "locked" {
		t.Fatalf("a miss: %+v", f)
	}
	if f = decode[festivalOut](t)(c.FestivalAsk(0)); f.Asking != nil || !strings.Contains(f.Note, "Not today") {
		t.Errorf("a missed question reopened the same day: %+v", f)
	}
	if err := c.FestivalDay("2026-12-23"); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		decode[festivalOut](t)(c.FestivalAsk(i))
		f = decode[festivalOut](t)(c.FestivalAnswer(rightChoice(t, c)))
		if !f.Paid || f.Questions[i].State != "done" {
			t.Fatalf("question %d right: %+v", i, f)
		}
	}
	if !f.Claimed || !strings.Contains(f.Note, "元宝") {
		t.Errorf("both right: %+v", f)
	}
	w, err := c.store.Wallet()
	if err != nil || w.Tongqian != 2*f.QuestionPay+f.FestivalPay || w.Yuanbao != f.Ingots {
		t.Errorf("purse %+v %v", w, err)
	}
	if f = decode[festivalOut](t)(c.FestivalAsk(1)); f.Asking != nil || f.Note != "Answered already." {
		t.Errorf("answered twice: %+v", f)
	}
}

func rightChoice(t *testing.T, c *Core) int {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.festivalAsk == nil {
		t.Fatal("no question open")
	}
	return c.festivalAsk.right
}
