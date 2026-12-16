package road

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// A collapse is saved whole or not at all: the party's place and the
// master's health are one write, so a save that fails part way can't leave
// him carried back to town still collapsed, or revived where he fell.
func TestACollapseIsSavedWholeOrNotAtAll(t *testing.T) {
	for _, name := range []string{"walked", "rested"} {
		w := open(t, 0)
		fell := journey.Point{X: w.Region.Start.X - 3, Y: w.Region.Start.Y}
		w.Pos = fell
		w.Trail.Health[journey.Master], w.Trail.Food, w.Trail.Water = 5, 0, 0
		if name == "walked" {
			endOfDay(&w)
		}
		if err := w.Save(); err != nil {
			t.Fatal(err)
		}
		if err := w.SaveTrail(); err != nil {
			t.Fatal(err)
		}
		// From here, the first save goes through and every one after fails.
		db, err := sql.Open("sqlite", "file:"+filepath.Join(w.Store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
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
		if name == "walked" {
			if d, _ := w.Walked("", always, always); !d.Collapsed { //nolint:errcheck // checked by the reload
				t.Fatalf("%s: no collapse: %+v", name, d)
			}
		} else {
			w.Rest("") //nolint:errcheck // checked by the reload
		}
		if w.Pos != w.Region.Start {
			t.Fatalf("%s: not carried back: %v", name, w.Pos)
		}
		again := reloaded(t, w)
		carried, health := again.Pos == w.Region.Start, again.Trail.Health[journey.Master]
		if carried != (health == 30) {
			t.Errorf("%s: saved at %v (fell at %v) with the master's health %d: half a collapse", name, again.Pos, fell, health)
		}
	}
}
