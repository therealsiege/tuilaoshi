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

// While the settings can't be read, a change isn't saved over them: the
// learner's other settings would be lost to the defaults (#482). Once they
// read again, the change is made on top of them.
func TestUnreadSettingsArentSavedOver(t *testing.T) {
	defer func(p wiki.Settings) { ui.Prefs = p }(ui.Prefs)
	store := uitest.Wiki(t, nil)
	set, err := store.Settings()
	if err != nil {
		t.Fatal(err)
	}
	set.ClaudeCap, set.Encounters = 7, "fewer"
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	var good string
	if err := db.QueryRow(`SELECT body FROM docs WHERE name = 'settings.yaml'`).Scan(&good); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE docs SET body = 'claude_cap: [unclosed' WHERE name = 'settings.yaml'`); err != nil {
		t.Fatal(err)
	}

	m := New(store).Refresh()
	if m.loadErr == nil {
		t.Fatalf("the broken settings read as %+v", m.set)
	}
	m.cursor = row(t, "Wild encounters")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.saved || m.saveErr == nil || strings.Contains(m.View(), "Saved.") {
		t.Fatalf("a change was saved over unread settings:\n%s", m.View())
	}
	var body string
	if err := db.QueryRow(`SELECT body FROM docs WHERE name = 'settings.yaml'`).Scan(&body); err != nil || body != "claude_cap: [unclosed" {
		t.Fatalf("the unread settings were overwritten with %q (%v)", body, err)
	}

	if _, err := db.Exec(`UPDATE docs SET body = ? WHERE name = 'settings.yaml'`, good); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	got, err := store.Settings()
	if err != nil || !m.saved || got.ClaudeCap != 7 || got.Encounters != "off" || strings.Contains(m.View(), "Could not") {
		t.Errorf("once readable: cap %d, encounters %q, saved %v, %v\n%s", got.ClaudeCap, got.Encounters, m.saved, err, m.View())
	}
}
