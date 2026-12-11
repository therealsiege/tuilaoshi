package wiki

import (
	"errors"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A week's rest day keeps the streak across it; a second that week is
// refused, and the next week brings another.
func TestARestDayKeepsTheStreakOnceAWeek(t *testing.T) {
	store := newTestStore(t)
	// Wednesday 2026-11-25 and Thursday: studied. Friday: rest. Saturday: studied.
	day := func(d int) time.Time { return time.Date(2026, 11, d, 9, 0, 0, 0, time.Local) }
	study := func(d int) {
		t.Helper()
		writeTestSession(t, store, day(d), model.SessionItem{CardID: "characters/shu1.md", Correct: true})
	}
	study(25)
	study(26)
	if err := store.BurnIncense(day(27)); err != nil {
		t.Fatal(err)
	}
	if rest, err := store.RestThisWeek(day(27)); err != nil || !rest.Today || rest.Taken != "2026-11-27" {
		t.Errorf("rest day %+v %v", rest, err)
	}
	study(28)
	if got := store.Streak(day(28)); got != 4 {
		t.Errorf("streak across the rest day %d, want 4", got)
	}
	if err := store.BurnIncense(day(29)); !errors.Is(err, ErrRestedThisWeek) {
		t.Errorf("a second rest day on Sunday: %v", err)
	}
	if err := store.BurnIncense(day(28)); !errors.Is(err, ErrRestedThisWeek) {
		t.Errorf("a rest day after studying, same week: %v", err)
	}
	// Monday the 30th begins a new week.
	if rest, err := store.RestThisWeek(day(30)); err != nil || rest.Taken != "" {
		t.Errorf("next week %+v %v", rest, err)
	}
	study(30)
	if err := store.BurnIncense(day(30)); !errors.Is(err, ErrStudiedToday) {
		t.Errorf("incense on a day already studied: %v", err)
	}
}
