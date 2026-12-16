package town

import (
	"database/sql"
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// failAfterOneSave lets the next save of the progress through and makes
// every one after it fail.
func failAfterOneSave(t *testing.T, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	for _, q := range []string{
		`CREATE TABLE saves (n INTEGER)`,
		`CREATE TRIGGER one_save_u BEFORE UPDATE ON docs WHEN (SELECT count(*) FROM saves) > 0 BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER one_save_i BEFORE INSERT ON docs WHEN (SELECT count(*) FROM saves) > 0 BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER count_u AFTER UPDATE ON docs BEGIN INSERT INTO saves VALUES (1); END`,
		`CREATE TRIGGER count_i AFTER INSERT ON docs BEGIN INSERT INTO saves VALUES (1); END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

// An accusation is saved whole or not at all: a settled mystery can't be
// accused again, so what it brings (the deed, the core, or the party's
// sunk spirits for a wrong one) is saved with the settlement.
func TestAnAccusationIsSavedWholeOrNotAtAll(t *testing.T) {
	for _, right := range []bool{true, false} {
		s, tw := store(t, 0), changan(t)
		r, _, err := OpenRumour(s, tw, day, rand.New(rand.NewSource(1)))
		if err != nil {
			t.Fatal(err)
		}
		n := r.Demon
		if !right {
			n = (r.Demon + 1) % len(r.Mystery.Villagers)
		}
		spirits := func() (sum int) { // read without saving, unlike WithTrail
			cleared, err := s.ClearedStages()
			if err != nil {
				t.Fatal(err)
			}
			tr, members, err := journey.LoadTrail(s, cleared)
			if err != nil {
				t.Fatal(err)
			}
			for _, who := range members {
				sum += tr.Morale[who]
			}
			return sum
		}
		before := spirits()
		failAfterOneSave(t, s.Dir)
		r.Accuse(s, n, day) //nolint:errcheck // checked by what was saved
		settled, err := s.MysteriesSettled()
		if err != nil {
			t.Fatal(err)
		}
		_, isSettled := settled[tw.ID]
		deeds, err := s.Deeds()
		if err != nil {
			t.Fatal(err)
		}
		brought := len(deeds) == 1 && deeds[0].Kind == wiki.DeedUnmask
		if !right {
			brought = spirits() < before
		}
		if isSettled != brought {
			t.Errorf("right %v: settled %v, but what it brings saved %v: half an accusation", right, isSettled, brought)
		}
	}
}
