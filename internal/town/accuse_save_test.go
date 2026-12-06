package town

import (
	"database/sql"
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// failSaves makes every save of the progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, dir string) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	run := func(q string) {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full_i`) }
}

func TestAnAccusationThatCantBeSavedCanBeMadeAgain(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	r, _, err := OpenRumour(s, tw, day, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	restore := failSaves(t, s.Dir)
	if err := r.Accuse(s, r.Demon, day); err == nil || r.Accused != -1 || r.Foe != nil || r.Materials {
		t.Fatalf("an accusation that wasn't saved: %v, accused %d, foe %v, core %v", err, r.Accused, r.Foe, r.Materials)
	}
	restore()
	if err := r.Accuse(s, r.Demon, day); err != nil || r.Accused != r.Demon {
		t.Fatalf("accused again: %v, accused %d", err, r.Accused)
	}
	deeds, err := s.Deeds()
	if purse(t, s) != journey.MysteryBounty || err != nil || len(deeds) != 1 {
		t.Errorf("purse %d, deeds %+v %v", purse(t, s), deeds, err)
	}
}
