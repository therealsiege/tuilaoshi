package town

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// Alms asked well are saved with their food in one write: when the
// journey can be written only once more, the party isn't left marked as
// having asked today with no food to show for it. (Every save is an
// upsert, so the INSERT trigger sees each one.)
func TestAlmsAskedAreSavedWithTheirFood(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	if _, _, err := journey.LoadTrail(s, nil); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(s.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	for _, stmt := range []string{
		`CREATE TABLE writes (n INTEGER)`,
		`INSERT INTO writes VALUES (0)`,
		`CREATE TRIGGER one_more_in BEFORE INSERT ON docs WHEN NEW.name = 'journey.yaml' OR NEW.name LIKE 'saves/%'
			BEGIN UPDATE writes SET n = n + 1; SELECT RAISE(ABORT, 'disk full') WHERE (SELECT n FROM writes) > 1; END`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	askErr := AskAlms(s, tw, day, true)
	if _, err := db.Exec(`DROP TRIGGER one_more_in`); err != nil {
		t.Fatal(err)
	}
	asked, err := s.AlmsAsked(tw.ID, day)
	if err != nil {
		t.Fatal(err)
	}
	tr, _, err := journey.LoadTrail(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	fed := tr.Food == journey.StartFood+journey.AlmsFood
	if asked != fed {
		t.Errorf("asked today %v, food given %v (food %d, AskAlms %v); want both or neither", asked, fed, tr.Food, askErr)
	}
}
