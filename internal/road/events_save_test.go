package road

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// A choice whose trail can't be saved changes nothing, so it can be made
// again: the coins come back, and so do the supplies, the party's health
// and the warning.
func TestAChoiceThatCantBeSavedCanBeMadeAgain(t *testing.T) {
	for _, coins := range []int{-5, 20} {
		w := open(t, 0)
		if err := w.Store.Earn(wiki.Wallet{Tongqian: 30}); err != nil {
			t.Fatal(err)
		}
		w.Trail.Forewarned = true
		food, health := w.Trail.Food, w.Trail.Health[journey.Master]
		e := event(journey.Outcome{Coins: coins, Food: -10, Health: -20})

		db, err := sql.Open("sqlite", "file:"+filepath.Join(w.Store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
		if _, err := db.Exec(`CREATE TRIGGER full BEFORE INSERT ON docs WHEN NEW.body LIKE '%food: 35%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
		effect, err := w.Choose(e, 0)
		if err == nil || effect != "" {
			t.Errorf("coins %+d: a choice that couldn't be saved: %q %v", coins, effect, err)
		}
		if w.Trail.Food != food || w.Trail.Health[journey.Master] != health || !w.Trail.Forewarned {
			t.Errorf("coins %+d: the trail changed: %+v", coins, w.Trail)
		}
		if purse, err := w.Store.Wallet(); err != nil || purse.Tongqian != 30 {
			t.Errorf("coins %+d: purse %+v %v, want 30", coins, purse, err)
		}
		if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Choose(e, 0); err != nil {
			t.Fatal(err)
		}
		if purse, err := w.Store.Wallet(); err != nil || purse.Tongqian != 30+coins || w.Trail.Food != food-5 {
			t.Errorf("coins %+d: chosen again, purse %+v %v, food %d", coins, purse, err, w.Trail.Food)
		}
	}
}
