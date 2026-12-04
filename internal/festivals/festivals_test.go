package festivals

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func day(t *testing.T, d string) time.Time {
	t.Helper()
	at, err := time.ParseInLocation("2006-01-02", d, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	return at.Add(10 * time.Hour)
}

func TestAFestivalAheadAsksNothing(t *testing.T) {
	s := wiki.NewStore(t.TempDir())
	v, err := Open(s, day(t, "2026-11-23"))
	if err != nil || !v.OK || v.On || v.Added != 0 {
		t.Fatalf("late November: %+v %v", v, err)
	}
	if v.Refusal(0) == "" {
		t.Error("a question opens before the festival")
	}
}

// A miss locks a question for the day; both right pay each question and
// the festival's reward, once.
func TestAFestivalsQuestionsPay(t *testing.T) {
	s := wiki.NewStore(t.TempDir())
	now := day(t, "2026-12-22")
	v, err := Open(s, now)
	if err != nil || !v.On || v.Added != len(v.Occ.Words) || len(v.Occ.Questions) != 2 {
		t.Fatalf("on the solstice: %+v %v", v, err)
	}
	choices, right := v.Shuffle(0, 7)
	if choices[right] != v.Occ.Questions[0].Choices[0] || len(choices) != len(v.Occ.Questions[0].Choices) {
		t.Fatalf("shuffled %v, right %d", choices, right)
	}
	if note, err := v.Answer(s, 0, false, now); err != nil || note != "" {
		t.Fatal(note, err)
	}
	if v.Refusal(0) != LockedNote {
		t.Errorf("a miss: %q", v.Refusal(0))
	}
	if again, err := Open(s, now); err != nil || again.Refusal(0) != LockedNote || again.Added != 0 {
		t.Errorf("reopened the same day: %q, %d added", again.Refusal(0), again.Added)
	}
	next := now.AddDate(0, 0, 1)
	v, err = Open(s, next)
	if err != nil || v.Refusal(0) != "" {
		t.Fatalf("the next day: %q %v", v.Refusal(0), err)
	}
	if note, err := v.Answer(s, 0, true, next); err != nil || note != "" || v.Refusal(0) != AnsweredNote {
		t.Fatalf("the first right: %q %v %q", note, err, v.Refusal(0))
	}
	note, err := v.Answer(s, 1, true, next)
	if err != nil || note == "" || !v.Claimed {
		t.Fatalf("both right: %q %v", note, err)
	}
	w, err := s.Wallet()
	if err != nil || w.Tongqian != 2*QuestionPay+FestivalPay || w.Yuanbao != FestivalIngots {
		t.Errorf("purse %+v %v", w, err)
	}
	if v, err = Open(s, next); err != nil || !v.Claimed {
		t.Error("the reward isn't remembered")
	}
}
