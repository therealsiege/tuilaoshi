package reader

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// The reader's key lines wrap to a 40-column window: on the reading list,
// under an open text, and through the listening questions (#855).
func TestTheReaderHelpLinesFitFortyColumns(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	const w = 40
	fits := func(screen, view string) {
		t.Helper()
		for _, l := range strings.Split(view, "\n") {
			if ansi.StringWidth(l) > w {
				t.Errorf("%s: %d columns in a %d-column window: %q", screen, ansi.StringWidth(l), w, ansi.Strip(l))
			}
		}
	}

	text := openRestaurant(t)
	list := press(text, tea.KeyEsc).SetSize(w, 30)
	fits("reading list", list.View())
	fits("open text", text.SetSize(w, 30).View())

	var asked []int
	m := storyteller(t, &asked)
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // back to the shelf
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = typeKey(m, "l")
	m = m.SetSize(w, 30)
	if m.listening == nil {
		t.Fatal("l did not start hearing the chapter")
	}
	fits("listening, asked", m.View())
	m, _ = typeKey(m, "1")
	fits("listening, answered", m.View())
	m = press(m, tea.KeyEnter)
	fits("listening, summed up", m.View())
}
