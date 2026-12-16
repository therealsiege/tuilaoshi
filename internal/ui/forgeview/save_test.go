package forgeview

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// failSaves makes every save of the progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, store *wiki.Store) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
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

// A round whose save fails at its end says so and keeps the loot; enter
// tries again, and only then does the next round start.
func TestARoundThatCantBeSavedIsTriedAgain(t *testing.T) {
	m := forgeWith(t)
	for i := range m.round.Queue {
		m = pickParts(m, parts[m.round.Queue[i].Chinese])
		m, _ = m.Update(enter)
		if i < len(m.round.Queue)-1 {
			m, _ = m.Update(enter)
		}
	}
	restore := failSaves(t, m.store)
	m, _ = m.Update(enter)
	if m.loadErr == nil || !strings.Contains(m.View(), "disk full") || len(m.round.Loot) != 3 {
		t.Fatalf("a round that wasn't saved: err %v, loot %v\n%s", m.loadErr, m.round.Loot, m.View())
	}
	restore()
	m, _ = m.Update(enter)
	if m.loadErr != nil {
		t.Fatalf("tried again: %v", m.loadErr)
	}
	if mats, err := m.store.Materials(); err != nil || len(mats) != 3 {
		t.Errorf("materials after the retry: %v %v", mats, err)
	}
}
