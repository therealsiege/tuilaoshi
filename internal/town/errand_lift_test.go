package town

import (
	"context"
	"database/sql"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// An errand's reward and the lift to the party's spirits are saved
// together: a save that fails after the reward is paid can't keep the
// copper and lose the lift for good (the errand is finished, so it is
// never lifted again).
func TestAnErrandsRewardAndLiftAreSavedTogether(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	morale := func() map[string]int {
		t.Helper()
		cleared, err := s.ClearedStages()
		if err != nil {
			t.Fatal(err)
		}
		tr, _, err := journey.LoadTrail(s, cleared) // reads, never saves
		if err != nil {
			t.Fatal(err)
		}
		return tr.Morale
	}
	if err := WithTrail(s, func(tr *journey.Trail, ms []string) {
		for _, m := range ms {
			tr.Morale[m] = 10
		}
	}); err != nil {
		t.Fatal(err)
	}
	before := morale()
	e, note, err := StartErrand(s, tw, day)
	if err != nil || note != "" {
		t.Fatalf("start %q %v", note, err)
	}
	// From here, the first save goes through and every one after fails.
	db, err := sql.Open("sqlite", "file:"+filepath.Join(s.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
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
	var all []string
	for _, p := range e.Errand.Points {
		all = append(all, p.ID)
	}
	err = e.Talk(context.Background(), s, replies("好的！\nEN: Fine!\nDONE: "+strings.Join(all, ", ")), "我们要……", day)
	after := morale()
	lifted := true
	for m, v := range before {
		lifted = lifted && after[m] == min(v+journey.ErrandMorale, 100)
	}
	switch {
	case err == nil && (purse(t, s) != e.Errand.Reward || !lifted):
		t.Errorf("saved: purse %d, morale %v -> %v: want %d and lifted", purse(t, s), before, after, e.Errand.Reward)
	case err != nil && (purse(t, s) != 0 || !maps.Equal(after, before)):
		t.Errorf("failed (%v): purse %d, morale %v -> %v: want 0 and no change", err, purse(t, s), before, after)
	}
}
