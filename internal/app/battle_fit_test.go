package app

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A practice battle's screens, before and after it begins, fit an 80- or
// 60-column window: the help lines wrap (#734).
func TestABattleFitsTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{80, 60} {
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 40})
		m = step(t, m, ui.SwitchTo(ui.ViewBattle)())
		for _, k := range []tea.KeyMsg{{}, {Type: tea.KeyEnter}, {Type: tea.KeyTab}, {Type: tea.KeyEnter}} {
			if k.Type != 0 || len(k.Runes) > 0 {
				m = step(t, m, k)
			}
			m.celebration = nil
			for _, l := range strings.Split(m.View(), "\n") {
				if lipgloss.Width(l) > width {
					t.Errorf("%d columns, after %q: a line %d wide: %q", width, k.String(), lipgloss.Width(l), uitest.Plain(l))
				}
			}
		}
	}
}
