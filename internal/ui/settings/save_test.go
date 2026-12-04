package settings

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// failSaves makes every save of the progress fail until the returned
// function lets them through again.
func failSaves(t *testing.T, dir string) (restore func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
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

// A change that can't be saved isn't made: the saved choice stays chosen and
// in effect, the screen says what failed instead of "Saved.", and the next
// change that saves clears it.
func TestAChangeThatCantBeSavedIsntMade(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	m := New(uitest.Wiki(t, nil)).Refresh()
	m.cursor = row(t, "Wild encounters")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.set.Encounters != "fewer" || !m.saved {
		t.Fatalf("first change: %q saved %v", m.set.Encounters, m.saved)
	}
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	out := m.View()
	if m.set.Encounters != "fewer" || ui.Prefs.Encounters != "fewer" || strings.Contains(out, "Saved.") ||
		!strings.Contains(out, "Could not save the change") || strings.Contains(out, "Could not read") {
		t.Fatalf("a change that failed to save: %q, prefs %q\n%s", m.set.Encounters, ui.Prefs.Encounters, out)
	}
	restore()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	out = m.View()
	if m.set.Encounters != "off" || ui.Prefs.Encounters != "off" || !strings.Contains(out, "Saved.") || strings.Contains(out, "Could not") {
		t.Errorf("tried again: %q\n%s", m.set.Encounters, out)
	}
	if s, err := m.store.Settings(); err != nil || s.Encounters != "off" {
		t.Errorf("on disk %q %v", s.Encounters, err)
	}
}
