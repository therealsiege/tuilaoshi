package fight

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// A fall is saved whole or not at all: being carried back to town and
// waking with half HP are one write, so a save that fails part way can't
// leave the pilgrim in town with the lost battle's wounds (the iPhone never
// retries the fall), or at half HP where they fell.
func TestAFallIsSavedWholeOrNotAtAll(t *testing.T) {
	store := testWiki(t, 4, 0)
	region := journey.Regions()[0]
	rm := journey.BuildMap(0)
	fell := wiki.Place{Region: region.ID, X: rm.Start.X - 1, Y: rm.Start.Y, Wounds: 99}
	if err := store.SetPlace(fell); err != nil {
		t.Fatal(err)
	}
	if err := store.SetWounds(fell.Wounds); err != nil {
		t.Fatal(err)
	}
	b := &rpg.Battle{Player: rpg.Fighter{MaxHP: 100, HP: 0}}
	dir := store.Progress
	if dir == "" {
		dir = store.Dir
	}
	// From here, the first save goes through and every one after fails.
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
	Fall(store, b) //nolint:errcheck // checked by the reload
	saved, err := store.Place()
	if err != nil {
		t.Fatal(err)
	}
	carried := saved.X != fell.X || saved.Y != fell.Y
	if carried != (saved.Wounds == 50) {
		t.Errorf("saved at %d,%d (fell at %d,%d) with %d wounds: half a fall", saved.X, saved.Y, fell.X, fell.Y, saved.Wounds)
	}
	if !carried {
		// The whole fall still saves once the disk has room.
		if _, err := db.Exec(`DROP TRIGGER one_save_u; DROP TRIGGER one_save_i`); err != nil {
			t.Fatal(err)
		}
		if err := Fall(store, b); err != nil {
			t.Fatal(err)
		}
		if saved, _ = store.Place(); saved.Wounds != 50 || (saved.X == fell.X && saved.Y == fell.Y) { //nolint:errcheck // zero place fails the check
			t.Errorf("after the retry: %+v", saved)
		}
	}
}
