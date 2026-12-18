package fight

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// firstWinRetried pays a won fight while every journey save after the
// first fails, then pays it again once saves work, as leaving the battle
// retries; it returns the purse before and after.
func firstWinRetried(t *testing.T, f For) (before, after wiki.Wallet) {
	t.Helper()
	store := testWiki(t, 4, 0)
	before, err := store.Wallet() // opens the progress
	if err != nil {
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
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	run := func(stmts ...string) {
		for _, q := range stmts {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Every docs save is an upsert, so count the journey's saves in AFTER
	// triggers (a RAISE would roll back a count kept in its own trigger)
	// and refuse each one after the first.
	run(`CREATE TABLE writes (n INTEGER)`, `INSERT INTO writes VALUES (0)`,
		`CREATE TRIGGER count_i AFTER INSERT ON docs WHEN NEW.name = 'journey.yaml' BEGIN UPDATE writes SET n = n + 1; END`,
		`CREATE TRIGGER count_u AFTER UPDATE ON docs WHEN NEW.name = 'journey.yaml' BEGIN UPDATE writes SET n = n + 1; END`,
		`CREATE TRIGGER full BEFORE INSERT ON docs WHEN NEW.name = 'journey.yaml' AND (SELECT n FROM writes) >= 1 BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	b := rpg.NewSoldierBattle(nil, journey.SoldiersAt(1)[0], 0)
	b.Enemy.HP, b.Answered, b.CorrectHits = 0, 3, 3
	Pay(store, b, f, before, false) //nolint:errcheck // the first save holds; what follows may fail
	run(`DROP TRIGGER full`)
	again, err := store.Wallet() // Save reads the purse afresh each try
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Pay(store, b, f, again, false); err != nil {
		t.Fatalf("tried again: %v", err)
	}
	after, err = store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return before, after
}

// The week's first Inner Demon win is paid in the save that claims the
// week, so a save failing after the claim can't lose the reward.
func TestTheInnerDemonsRewardIsSavedWithItsClaim(t *testing.T) {
	before, after := firstWinRetried(t, For{Inner: true})
	want := wiki.Wallet{Tongqian: before.Tongqian + InnerDemonPay, Yuanbao: before.Yuanbao + 1}
	if after != want {
		t.Errorf("purse %+v after the week's first Inner Demon win, want %+v", after, want)
	}
}

// A nightmare's first win is paid in the save that records it, so a save
// failing after the record can't lose the ingot.
func TestANightmaresIngotIsSavedWithItsRecord(t *testing.T) {
	before, after := firstWinRetried(t, For{Nightmare: "白骨精"})
	if after.Yuanbao != before.Yuanbao+1 {
		t.Errorf("purse %+v after a nightmare's first win, want one ingot more than %+v", after, before)
	}
}
