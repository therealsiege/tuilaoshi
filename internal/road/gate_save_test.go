package road

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// failSaves makes every save of w's progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, w Walk) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(w.Store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	run := func(stmts ...string) {
		for _, q := range stmts {
			if _, err := db.Exec(q); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
		`CREATE TRIGGER full_u BEFORE UPDATE ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	return func() { run(`DROP TRIGGER full_i`, `DROP TRIGGER full_u`) }
}

func TestAPassThatIsntSavedLeavesTheLairShutUntilItIs(t *testing.T) {
	w := open(t, 0)
	g := gateOf(t, false)
	restore := failSaves(t, w)
	if err := w.PassGate(&g); err == nil {
		t.Fatal("passing with saves failing gave no error")
	}
	if !g.Passed() || w.GatePassed() || !w.Unsaved(&g) {
		t.Fatalf("after a failed save: through %v, lair open %v, unsaved %v", g.Passed(), w.GatePassed(), w.Unsaved(&g))
	}
	restore()
	if err := w.PassGate(&g); err != nil || !w.GatePassed() || w.Unsaved(&g) {
		t.Fatalf("trying again: %v, lair open %v", err, w.GatePassed())
	}
	if !reloaded(t, w).GatePassed() {
		t.Error("the pass tried again wasn't saved")
	}
}
