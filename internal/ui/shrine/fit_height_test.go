package shrine

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The shelf scrolls with the cursor, so the screen fits the window and
// the selected item is always on it, side by side or stacked (#839).
func TestTheShelfFitsTheWindowHeight(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	for _, size := range [][2]int{{100, 30}, {100, 40}, {60, 45}, {60, 55}} {
		w, h := size[0], size[1]
		m := shrineWith(t, 100).SetSize(w, h)
		for i := range len(m.items) {
			v := m.View()
			if got := lipgloss.Height(v); got > h {
				t.Errorf("%dx%d window, item %d selected: %d rows drawn", w, h, i, got)
				break
			}
			if !strings.Contains(v, "▸") {
				t.Errorf("%dx%d window, item %d selected: not on screen", w, h, i)
				break
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
}
