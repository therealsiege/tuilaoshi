package roam

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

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

func TestAGatePassThatIsntSavedIsTriedAgain(t *testing.T) {
	fixGateRand(t)
	m, _ := lairOpen(t)
	m = m.openGate()
	restore := failSaves(t, m.store)
	for round := 0; round < gateRounds; round++ {
		m = pressAll(m, rightOrder(m.gate))
	}
	if !m.gate.passed() || m.gatePassed() {
		t.Fatalf("a pass that wasn't saved: through %v, lair open %v", m.gate.passed(), m.gatePassed())
	}
	if !strings.Contains(m.View(), "Couldn't save the pass") || strings.Contains(m.View(), "The gate opens") {
		t.Errorf("the gate doesn't say the pass wasn't saved:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.gate == nil || m.gatePassed() {
		t.Fatal("enter with saves still failing left the gate, or opened the lair")
	}
	restore()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.gate == nil || !m.gatePassed() || strings.Contains(m.View(), "Couldn't save") {
		t.Fatalf("enter once saves work: gate %v, lair open %v\n%s", m.gate, m.gatePassed(), m.View())
	}
	if !New(m.store, nil).Refresh().gatePassed() {
		t.Error("the pass tried again isn't kept on reload")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.gate != nil {
		t.Error("enter after the pass is saved should walk on")
	}
}

// A pass through the grammar gate that wasn't saved is saved again when
// the map is left, as when the game quits; one that still can't be saved
// is reported (#729).
func TestAnUnsavedGatePassIsSavedOnLeaving(t *testing.T) {
	fixGateRand(t)
	m, _ := lairOpen(t)
	m = m.openGate()
	restore := failSaves(t, m.store)
	for round := 0; round < gateRounds; round++ {
		m = pressAll(m, rightOrder(m.gate))
	}
	if m.gatePassed() {
		t.Fatal("the pass was saved with saves failing")
	}
	if m = m.Leave(); m.SaveErr() == nil {
		t.Error("leaving with saves still failing reports nothing")
	}
	restore()
	if m = m.Leave(); m.SaveErr() != nil || !m.gatePassed() {
		t.Fatalf("leaving: err %v, lair open %v; want the pass saved", m.SaveErr(), m.gatePassed())
	}
	if !New(m.store, nil).Refresh().gatePassed() {
		t.Error("the pass saved on leaving isn't kept on reload")
	}
}
