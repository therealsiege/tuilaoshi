package fight

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// wonStage saves a won fight with a stage's last foe and returns the purse
// after; fail, when set, makes the first save's defeat fail and then
// tries the save again, as leaving the battle does.
func wonStage(t *testing.T, fail bool) wiki.Wallet {
	t.Helper()
	store := testWiki(t, 4, 0)
	if _, err := store.Wallet(); err != nil { // opens the progress
		t.Fatal(err)
	}
	stage := journey.Stages(journey.Counts{}, nil)[0]
	b := rpg.NewSoldierBattle(nil, journey.SoldiersAt(1)[0], 0)
	b.Enemy.HP, b.Answered, b.CorrectHits, b.XPEarned = 0, 3, 3, 30
	f := For{Stage: &stage, LastFoe: true}
	session := model.Session{Items: []model.SessionItem{{CardID: "x", Correct: true}}}
	if !fail {
		if saved, _, err := Save(store, b, f, &session); !saved || err != nil {
			t.Fatalf("saved %v, %v", saved, err)
		}
	} else {
		dir := store.Progress
		if dir == "" {
			dir = store.Dir
		}
		db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
		if _, err := db.Exec(`CREATE TRIGGER full BEFORE INSERT ON docs WHEN NEW.name = 'journey.yaml' AND NEW.body LIKE '%defeated:%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
		if saved, _, err := Save(store, b, f, &session); saved || err == nil {
			t.Fatalf("a defeat that couldn't be saved: saved %v, %v", saved, err)
		}
		if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
			t.Fatal(err)
		}
		if saved, _, err := Save(store, b, f, &session); !saved || err != nil {
			t.Fatalf("tried again: saved %v, %v", saved, err)
		}
	}
	if cleared, err := store.ClearedStages(); err != nil || cleared[stage.Number] == "" {
		t.Errorf("stage %d not cleared: %v %v", stage.Number, cleared, err)
	}
	w, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// A win whose defeat can't be saved pays once, when it is tried again.
func TestAWinWhoseDefeatFailsPaysOnceOnTheRetry(t *testing.T) {
	once, retried := wonStage(t, false), wonStage(t, true)
	if retried != once {
		t.Errorf("purse after a failed save and a retry %+v; one save pays %+v", retried, once)
	}
}

// failDefeats makes saving a beaten enemy to the collection fail, as a
// full disk would, until the returned func is called. The other journey
// writes (the purse, the wounds) still go through.
func failDefeats(t *testing.T, store *wiki.Store) (restore func()) {
	t.Helper()
	if _, err := store.Wallet(); err != nil { // opens the progress
		t.Fatal(err)
	}
	dir := store.Progress
	if dir == "" {
		dir = store.Dir
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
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

// A run whose save fails partway is saved again when tried again, and the
// session is logged and paid once (#614).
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
	restore()
	var paid Paid
	if err := r.save(&paid); err != nil || !r.saved {
		t.Fatalf("saving again: %v, saved %v", err, r.saved)
	}
	if got, want := store.TotalXP(), r.Battle.XPEarned; got != want || want == 0 {
		t.Errorf("lifetime XP %d after saving again, want the battle's %d once", got, want)
	}
	if paid.Earned == (wiki.Wallet{}) {
		t.Error("saving again reports nothing earned for the win")
	}
	c, err := store.Collection()
	if err != nil || !slices.Contains(c.Defeated, foe.Name) {
		t.Errorf("collection %v (%v), want %s beaten", c.Defeated, err, foe.Name)
	}
}
