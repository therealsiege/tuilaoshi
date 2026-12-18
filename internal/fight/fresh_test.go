package fight

import (
	"fmt"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A road win recalling only words already paid for today pays nothing,
// even when its answers reach the day's goal and the daily bonus is paid
// in the same save (#694).
func TestAWinWithNoFreshWordIsNotPaidByTheDailyBonus(t *testing.T) {
	store := testWiki(t, 0, 0)
	var items []model.SessionItem
	for i := 0; i < 4; i++ { // the encounter's words, paid already
		items = append(items, model.SessionItem{CardID: fmt.Sprintf("characters/c%d.md", i), Correct: true})
	}
	for i := 0; i < 15; i++ {
		items = append(items, model.SessionItem{CardID: fmt.Sprintf("other%d", i), Correct: true})
	}
	// The earlier drill is today's even just after midnight, so its
	// answers count toward today's goal.
	now := time.Now()
	start := now.Add(-time.Hour)
	if midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()); start.Before(midnight) {
		start = midnight
	}
	if err := store.WriteSession(model.Session{StartedAt: start, EndedAt: start.Add(now.Sub(start) / 2), Type: "drill", Items: items}); err != nil {
		t.Fatal(err)
	}
	before, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	fightOut(t, r, true)
	if r.Result.Err != nil || !r.Result.Won {
		t.Fatalf("the encounter: %+v", r.Result)
	}
	after, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	bonus := after.Tongqian - before.Tongqian
	if want := 10 + 1; bonus != want { // the daily bonus and a day's streak, no win coins
		t.Errorf("the purse rose %d, want the daily bonus %d alone", bonus, want)
	}
	if len(r.Result.Paid.Bonded) != 0 {
		t.Errorf("bonds rose for a win that paid nothing: %v", r.Result.Paid.Bonded)
	}
}
