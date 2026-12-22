package town

import (
	"context"
	"database/sql"
	"math/rand"
	"path/filepath"
	"strings"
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

// An errand finished on its last turn whose reward couldn't be saved is
// owed, not over: the next try pays it, once (#484).
func TestAnErrandRewardThatCantBeSavedIsPaidOnTheNextTry(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	e, _, err := StartErrand(s, tw, day)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, p := range e.Errand.Points {
		all = append(all, p.ID)
	}
	e.Turns = journey.ErrandTurns - 1
	restore := failSaves(t, s.Dir)
	if err := e.Talk(context.Background(), s, replies("好的！\nDONE: "+strings.Join(all, ", ")), "我们要……", day); err == nil {
		t.Fatal("a reward that wasn't saved said nothing")
	}
	if e.Finished || e.OutOfTurns() || !e.Owed() || purse(t, s) != 0 {
		t.Fatalf("finished %v, out of turns %v, owed %v, purse %d", e.Finished, e.OutOfTurns(), e.Owed(), purse(t, s))
	}
	restore()
	if err := e.Talk(context.Background(), s, replies(), "谢谢", day); err != nil {
		t.Fatal(err)
	}
	if !e.Finished || e.Owed() || purse(t, s) != e.Errand.Reward || e.Turns != journey.ErrandTurns {
		t.Fatalf("tried again: finished %v, purse %d, turns %d", e.Finished, purse(t, s), e.Turns)
	}
	if err := e.Settle(s, day); err != nil || purse(t, s) != e.Errand.Reward {
		t.Errorf("paid twice: purse %d %v", purse(t, s), err)
	}
}
