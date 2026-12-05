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

// Answering in drill and review, the storyteller, and a town's shop and
// gate fit a 60-column window (#725).
func TestAnswerStoryShopAndGateFitSixtyColumns(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	const width = 60
	for _, tc := range []struct {
		name string
		view ui.View
		key  tea.KeyMsg
		want string
	}{
		{"drill", ui.ViewDrill, tea.KeyMsg{Type: tea.KeyEnter}, "enter submit"},
		{"review", ui.ViewReview, tea.KeyMsg{Type: tea.KeyEnter}, "enter submit"},
		{"storyteller", ui.ViewReading, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")}, "retold"},
		{"shop", ui.ViewWorld, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")}, "shopkeeper"},
		{"gate", ui.ViewWorld, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")}, "通关文牒"},
	} {
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 40})
		m = step(t, m, ui.SwitchTo(tc.view)())
		m.celebration = nil
		m = step(t, m, tc.key)
		out := m.View()
		if !strings.Contains(out, tc.want) {
			t.Fatalf("%s: no %q on screen:\n%s", tc.name, tc.want, out)
		}
		for _, l := range strings.Split(out, "\n") {
			if lipgloss.Width(l) > width {
				t.Errorf("%s: a line %d wide: %q", tc.name, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
}
