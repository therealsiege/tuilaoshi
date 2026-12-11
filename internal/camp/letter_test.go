package camp

import (
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestTheLetterCountsOnlyLastWeeksMisses(t *testing.T) {
	store := wiki.NewStore(t.TempDir())
	wednesday := time.Date(2026, 12, 2, 18, 0, 0, 0, time.Local)
	lastWeek := wednesday.AddDate(0, 0, -7)
	missed := func(at time.Time, ids ...string) {
		t.Helper()
		sess := model.Session{StartedAt: at, EndedAt: at, Type: "practice", CardsTotal: len(ids)}
		for _, id := range ids {
			sess.Items = append(sess.Items, model.SessionItem{CardID: id})
		}
		if err := store.WriteSession(sess); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RecordReview(&model.Card{ID: "characters/a.md"}, model.DiffAgain, lastWeek); err != nil {
		t.Fatal(err)
	}
	missed(lastWeek, "characters/a.md")
	missed(wednesday.AddDate(0, 0, -1), "characters/b.md", "characters/c.md") // this week
	l, ok, err := WeekLetter(store, wednesday)
	if err != nil || !ok {
		t.Fatalf("letter: %v %v", ok, err)
	}
	if !strings.Contains(l.English, "You missed 1 words last week") {
		t.Errorf("last week's misses only:\n%s", l.English)
	}
}
