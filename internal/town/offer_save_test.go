package town

import (
	"database/sql"
	"maps"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// An offering whose day can't be saved lifts no spirits for free: what is
// saved is the whole offering or none of it, so it can't be made again
// and again at no cost.
func TestAnOfferingThatCantBeSavedLiftsNoSpirits(t *testing.T) {
	s, tw := store(t, 500), changan(t)
	morale := func() map[string]int {
		t.Helper()
		var tr journey.Trail
		if err := WithTrail(s, func(got *journey.Trail, _ []string) { tr = *got }); err != nil {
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
	db, err := sql.Open("sqlite", "file:"+filepath.Join(s.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	if _, err := db.Exec(`CREATE TRIGGER no_offered BEFORE UPDATE ON docs WHEN NEW.body LIKE '%offered:%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := Offer(s, tw, day); err == nil {
		t.Fatal("an offering whose day wasn't saved said nothing")
	}
	if after := morale(); purse(t, s) != 500 || !maps.Equal(after, before) {
		t.Errorf("purse %d, morale %v -> %v: want 500 and no change", purse(t, s), before, after)
	}
}
