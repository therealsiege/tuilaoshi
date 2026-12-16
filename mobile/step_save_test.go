package mobile

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// A step whose place was saved but whose trail wasn't is still walked:
// the trail kept in hand saves it with the next step, as on the Mac, so a
// failed trail save can't make a step free of the day's walking.
func TestAStepWhoseTrailWasntSavedStillCounts(t *testing.T) {
	fixRolls(t, never, never)
	c, rm := openRoad(t)
	before := c.walk.Trail
	run := onProgress(t, c)
	// From here, the first save (the step's place) goes through and every one after fails.
	for _, q := range []string{
		`CREATE TABLE saves (n INTEGER)`,
		`CREATE TRIGGER one_save_u BEFORE UPDATE ON docs WHEN (SELECT count(*) FROM saves) > 0 BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER one_save_i BEFORE INSERT ON docs WHEN (SELECT count(*) FROM saves) > 0 BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER count_u AFTER UPDATE ON docs BEGIN INSERT INTO saves VALUES (1); END`,
		`CREATE TRIGGER count_i AFTER INSERT ON docs BEGIN INSERT INTO saves VALUES (1); END`,
	} {
		run(q)
	}
	if _, err := c.Step(-1, 0); err == nil {
		t.Fatal("a step whose trail couldn't be saved said it was")
	}
	run(`DROP TRIGGER one_save_u`)
	run(`DROP TRIGGER one_save_i`)
	if o := step(t, c, -1, 0); o.Kind != "moved" || o.Pos.X != rm.Pos.X-2 {
		t.Fatalf("the next step went to %+v, want two cells west of %+v", o.Pos, rm.Pos)
	}
	var tr journey.Trail
	if _, err := c.store.Trail(&tr); err != nil {
		t.Fatal(err)
	}
	if tr.Day != before.Day || tr.Steps != before.Steps+2 {
		t.Errorf("the trail saved day %d, %d steps after two steps west: a step went free", tr.Day, tr.Steps)
	}
}
