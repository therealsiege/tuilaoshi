package fight

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// failDefeats makes saving a beaten enemy to the collection fail, as a
// full disk would, until the returned func is called. The other journey
// writes (the purse, the wounds) still go through.
func failDefeats(t *testing.T, store *wiki.Store) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) //nolint:errcheck // a test's own handle
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`CREATE TRIGGER fail_` + op + ` BEFORE ` + op + ` ON docs WHEN new.body LIKE '%defeated:%'
			BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
	}
	return func() {
		for _, op := range []string{"INSERT", "UPDATE"} {
			if _, err := db.Exec("DROP TRIGGER fail_" + op); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// A battle whose save fails partway is saved again from where it stopped:
// the session written and paid the first time isn't written or paid again.
func TestASaveTriedAgainWritesTheSessionOnce(t *testing.T) {
	store := testWiki(t, 0, 0)
	foe := journey.SoldiersAt(1)[0]
	r, err := Encounter(store, foe, "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	restore := failDefeats(t, store)
	fightOut(t, r, true)
	if !r.Result.Won || r.Result.Err == nil || r.saved {
		t.Fatalf("a win whose defeat can't be saved: %+v, saved %v", r.Result, r.saved)
	}
	xp, purse := store.TotalXP(), wallet(t, store)
	if xp == 0 {
		t.Fatal("the session wasn't written before the defeat")
	}
	restore()
	var paid Paid
	if err := r.save(&paid); err != nil || !r.saved {
		t.Fatalf("saving again: %v, saved %v", err, r.saved)
	}
	if got := store.TotalXP(); got != xp {
		t.Errorf("lifetime XP %d after saving again, want %d: the session was logged twice", got, xp)
	}
	if got := wallet(t, store); got != purse {
		t.Errorf("purse %+v after saving again, want %+v: the win was paid twice", got, purse)
	}
	if paid.Earned != r.Result.Paid.Earned {
		t.Errorf("saving again reports %+v earned, want the first save's %+v", paid.Earned, r.Result.Paid.Earned)
	}
	c, err := store.Collection()
	if err != nil || !slices.Contains(c.Defeated, foe.Name) {
		t.Errorf("collection %v (%v), want %s beaten", c.Defeated, err, foe.Name)
	}
}

func wallet(t *testing.T, store *wiki.Store) wiki.Wallet {
	t.Helper()
	w, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return w
}
