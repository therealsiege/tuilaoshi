package town

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// lastWrite lets one more save of the journey through and fails the rest,
// as a disk that fills up mid-purchase would.
func lastWrite(t *testing.T, dir string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	for _, q := range []string{
		`CREATE TABLE writes (n INTEGER)`,
		`INSERT INTO writes VALUES (0)`,
		`CREATE TRIGGER filling BEFORE UPDATE ON docs WHEN NEW.name = 'journey.yaml' BEGIN
			UPDATE writes SET n = n + 1;
			SELECT RAISE(ABORT, 'disk full') WHERE (SELECT n FROM writes) > 1;
		END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

func food(t *testing.T, s *wiki.Store) int {
	t.Helper()
	cleared, err := s.ClearedStages()
	if err != nil {
		t.Fatal(err)
	}
	tr, _, err := journey.LoadTrail(s, cleared)
	if err != nil {
		t.Fatal(err)
	}
	return tr.Food
}

// Food bought is paid for in the write that packs it: a disk that fills
// up mid-purchase never takes the coins without the food.
func TestFoodIsPaidForInTheWriteThatPacksIt(t *testing.T) {
	s, tw := store(t, 100), changan(t)
	coins, packed := purse(t, s), food(t, s)
	lastWrite(t, s.Dir)
	_, sold, err := Buy(s, tw, 0)
	paid, got := coins-purse(t, s), food(t, s)-packed
	switch {
	case sold && (err != nil || paid != tw.Price(journey.FoodPrice) || got != journey.FoodBundle):
		t.Errorf("sold with %v: paid %d, packed %d", err, paid, got)
	case !sold && (paid != 0 || got != 0):
		t.Errorf("not sold (%v), yet paid %d and packed %d", err, paid, got)
	}
}
