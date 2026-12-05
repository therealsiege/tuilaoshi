package app

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The map's first-day hint and a town's lantern riddle, asked and
// told, fit a 60-column window, styled as in a terminal (#738).
func TestMapHintAndRiddleFitSixtyColumns(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	store := uitest.Wiki(t, nil)
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	const width = 60
	check := func(where, want string, m Model) {
		t.Helper()
		out := m.View()
		if !strings.Contains(uitest.Plain(out), want) {
			t.Fatalf("%s: no %q on screen:\n%s", where, want, uitest.Plain(out))
		}
		for _, l := range strings.Split(out, "\n") {
			if lipgloss.Width(l) > width {
				t.Errorf("%s: a line %d wide: %q", where, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
	open := func(v ui.View) Model {
		t.Helper()
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 40})
		m = step(t, m, ui.SwitchTo(v)())
		m.celebration = nil
		return m
	}
	check("map", "Walk west", open(ui.ViewMap))
	m := step(t, open(ui.ViewWorld), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})
	check("riddle", "lantern", m)
	for try := 0; try < 5 && !strings.Contains(m.View(), "谜底"); try++ { // wrong until the keeper tells it
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("错")})
		m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	check("riddle told", "谜底", m)
}
