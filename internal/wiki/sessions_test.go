package wiki

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func writeTestSession(t *testing.T, store *Store, start time.Time, items ...model.SessionItem) {
	t.Helper()
	sess := model.Session{StartedAt: start, EndedAt: start.Add(time.Minute), Type: "drill", Items: items}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
}

func TestTodayStatsCountsOnlyCorrectAnswers(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	writeTestSession(t, store, now,
		model.SessionItem{CardID: "a", UserAnswer: "book", Correct: true, Difficulty: model.DiffGood},
		model.SessionItem{CardID: "b", UserAnswer: "water", Correct: false, Difficulty: model.DiffAgain},
		model.SessionItem{CardID: "c", UserAnswer: "fire", Correct: false, Difficulty: model.DiffEasy},
	)

	got := store.TodayStats(now)

	if got.CardsReviewed != 3 || got.Correct != 1 {
		t.Errorf("TodayStats() = %d reviewed, %d correct; want 3 and 1", got.CardsReviewed, got.Correct)
	}
}

// A session left open overnight and saved this morning counts today, the
// day its coins are paid, not the day it began (#578).
func TestASessionCountsOnTheDayItEnds(t *testing.T) {
	store := newTestStore(t)
	now := time.Now()
	sess := model.Session{
		StartedAt: now.AddDate(0, 0, -1), EndedAt: now, Type: "review",
		Items: []model.SessionItem{{CardID: "a", UserAnswer: "book", Correct: true, Difficulty: model.DiffGood}},
	}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	if got := store.TodayStats(now); got.CardsReviewed != 1 {
		t.Errorf("today counts %d answers, want 1", got.CardsReviewed)
	}
	if got := store.Streak(now); got != 1 {
		t.Errorf("streak %d, want 1 (today)", got)
	}
}

func TestParseResultRow(t *testing.T) {
	tests := []struct {
		line        string
		wantCorrect bool
		wantOK      bool
	}{
		{"| characters/a.md | book | correct | Good |", true, true},
		{"| characters/a.md | book | incorrect | Good |", false, true},
		{"| vocabulary/x.md#好 | either | or | correct | Hard |", true, true},
		{resultHeader, false, false},
		{"|------|--------|--------|------------|", false, false},
		{"| Word | Pinyin | English |", false, false},
		{"- **Cards**: 3", false, false},
	}
	for _, tt := range tests {
		correct, ok := parseResultRow(tt.line)
		if correct != tt.wantCorrect || ok != tt.wantOK {
			t.Errorf("parseResultRow(%q) = %v, %v; want %v, %v", tt.line, correct, ok, tt.wantCorrect, tt.wantOK)
		}
	}
}

func TestStreakAndWeekStats(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	for _, daysAgo := range []int{0, 1, 2, 4} {
		writeTestSession(t, store, now.AddDate(0, 0, -daysAgo),
			model.SessionItem{CardID: "a", Correct: true})
	}

	if got := store.Streak(now); got != 3 {
		t.Errorf("Streak() = %d, want 3", got)
	}

	week := store.WeekStats(now)
	wantReviewed := [7]int{0, 0, 1, 0, 1, 1, 1}
	for i, day := range week {
		if day.CardsReviewed != wantReviewed[i] || day.Correct != wantReviewed[i] {
			t.Errorf("day %d (%s): %d reviewed, %d correct; want %d", i, day.Date, day.CardsReviewed, day.Correct, wantReviewed[i])
		}
	}
}

func TestStreakStartsYesterdayWhenNothingToday(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 11, 25, 9, 0, 0, 0, time.Local)
	writeTestSession(t, store, now.AddDate(0, 0, -1), model.SessionItem{CardID: "a"})

	if got := store.Streak(now); got != 1 {
		t.Errorf("Streak() = %d, want 1", got)
	}
}

func TestParseSessionSkipsMalformedXP(t *testing.T) {
	rec := parseSession("2026-11-21", xpLinePrefix+" 12\n"+xpLinePrefix+" lots\n")
	if rec.XP != 12 {
		t.Errorf("XP = %d, want 12 (malformed line ignored)", rec.XP)
	}
}

func TestStatsReportsUnreadableWiki(t *testing.T) {
	store := NewStore(t.TempDir() + "/missing")
	if _, err := store.Stats(); err == nil {
		t.Error("Stats on a missing wiki returned no error")
	}
}

// A session that can't be paid for isn't kept, so writing it again logs
// it once (#614).
func TestASessionThatCantBePaidForIsNotKept(t *testing.T) {
	store := NewStore(t.TempDir())
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`CREATE TRIGGER fail_` + op + ` BEFORE ` + op + ` ON docs WHEN new.name = '` + store.journeyDoc() + `'
			BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
	}
	sess := answers(time.Now(), 3, 1)
	if err := store.WriteSession(sess); err == nil {
		t.Fatal("a session whose pay can't be saved was written")
	}
	if n := len(store.readSessions()); n != 0 {
		t.Fatalf("%d sessions kept after the pay failed, want none", n)
	}
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec("DROP TRIGGER fail_" + op); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	if n := len(store.readSessions()); n != 1 {
		t.Errorf("%d sessions after writing again, want 1", n)
	}
}
