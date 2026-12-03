package mobile

import (
	"context"
	"testing"
	"time"

	campnews "github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Before the app passed its zone in, the engine kept UTC days, so what was
// done on a Chicago evening was saved under tomorrow's date. The switch is
// played here between zones 25 hours apart, so the engine's own clock
// changes date whatever time the test runs.
func TestTheSwitchToLocalDaysLosesNothing(t *testing.T) {
	was := time.Local
	defer func() { time.Local = was }()
	zone := func(name string) {
		t.Helper()
		if err := SetTimeZone(name); err != nil {
			t.Fatal(err)
		}
	}
	zone("Pacific/Kiritimati") // the engine's day is tomorrow
	c, err := Open(fixtureWiki(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	grade := func(context.Context, string, string, string) (int, string, error) { return 2, "好", nil }
	write := func(now time.Time) error {
		_, err := campnews.WriteDiary(context.Background(), c.store, grade, "今天走了很远。", now)
		return err
	}
	due := func() int {
		t.Helper()
		n, err := c.DueCount()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := write(time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Review("characters/shu1.md", 2); err != nil {
		t.Fatal(err)
	}

	zone("Pacific/Pago_Pago") // the same evening, dated as the learner's day
	if n := due(); n != 0 {
		t.Errorf("%d due again the evening it was reviewed", n)
	}
	if today, err := c.store.NewToday(time.Now()); err != nil || today.Learned != 1 {
		t.Errorf("new words learned today %d (%v), want the one from before the switch", today.Learned, err)
	}
	if err := write(time.Now()); err == nil {
		t.Error("a second entry was taken the evening of the switch")
	}

	// The days after: no date is written twice or out of order, and the
	// diary and the card come round again.
	for day := 1; day <= 4; day++ {
		now := time.Now().AddDate(0, 0, day)
		if err := write(now); err != nil && day > 2 {
			t.Errorf("%d days on the diary is still shut: %v", day, err)
		}
	}
	entries, err := c.store.Diary()
	if err != nil || len(entries) < 3 {
		t.Fatalf("entries %+v %v", entries, err)
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].Date <= entries[i-1].Date {
			t.Errorf("entry dated %s after %s", entries[i].Date, entries[i-1].Date)
		}
	}
	if later, err := wiki.DueItems(c.store, time.Now().AddDate(0, 0, 14)); err != nil || len(later) != 1 {
		t.Errorf("the card isn't due two weeks on: %d %v", len(later), err)
	}
}

func TestADiaryDateFarAheadClosesNothing(t *testing.T) {
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.Local)
	for date, want := range map[string]bool{"2026-11-28": false, "2026-11-29": true, "2026-11-30": true, "2030-01-01": false} {
		if got := wiki.DiaryWritten([]wiki.DiaryEntry{{Date: date}}, now); got != want {
			t.Errorf("%s: written %v, want %v", date, got, want)
		}
	}
}
