package app

import (
	"fmt"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// forgeOpen is the game at the forge, over three characters whose parts
// are known, with sessions where it says (a file there makes saves fail).
func forgeOpen(t *testing.T, sessions bool) Model {
	t.Helper()
	pages := map[string]string{}
	for ch, rad := range map[string]string{"河": "氵(water)", "林": "木(wood)", "好": "女(woman)"} {
		pages["characters/"+ch+".md"] = fmt.Sprintf("---\ntype: character\nreview_interval: 1\n---\n\n# %s\n\n- **Character**: %s\n- **Pinyin**: p\n- **Meaning**: m %s\n- **Radical**: %s\n", ch, ch, ch, rad)
	}
	if !sessions {
		pages["sessions"] = "a file where the sessions folder should be"
	}
	store := uitest.Wiki(t, pages)
	if err := store.SaveComponents(map[string][]string{"河": {"氵", "可"}, "林": {"木", "木"}, "好": {"女", "子"}}); err != nil {
		t.Fatal(err)
	}
	m, err := New(store.Dir)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, ui.SwitchTo(ui.ViewForge)())
	if m.currentView != ui.ViewForge {
		t.Fatalf("at %v", m.currentView)
	}
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")}) // one part
	return step(t, m, tea.KeyMsg{Type: tea.KeyEnter})                  // struck
}

// Quitting mid forge keeps the characters struck so far as a session, as
// esc does.
func TestQuittingMidForgeKeepsItsSession(t *testing.T) {
	m := forgeOpen(t, true)
	if err := m.Quit(); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(m.store.Dir, "sessions", "*.md"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d sessions written on quitting (%v), want the forge's 1", len(files), err)
	}
}

// A forge quit whose session can't be saved says so.
func TestQuittingMidForgeReportsAFailedSave(t *testing.T) {
	m := forgeOpen(t, false)
	if err := m.Quit(); err == nil {
		t.Error("a forge session that couldn't be saved isn't reported")
	}
}
