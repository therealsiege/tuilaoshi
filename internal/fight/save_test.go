package fight

import (
	"database/sql"
	"path/filepath"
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
