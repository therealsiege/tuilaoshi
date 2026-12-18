package radicals

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A window that shrinks keeps the selected radical inside the list.
func TestShrinkingKeepsTheSelectedRadicalInView(t *testing.T) {
	m := New().SetSize(100, 45)
	for i := 0; i < 25; i++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m = m.SetSize(100, 20)
	if m.cursor < m.scrollOff || m.cursor >= m.scrollOff+m.visibleRows() {
		t.Errorf("radical %d selected, list shows %d to %d", m.cursor, m.scrollOff, m.scrollOff+m.visibleRows()-1)
	}
}

// Both panes fit a window narrower than their full 72 columns, and the
// selected radical's examples still show (#702).
func TestThePanesFitANarrowWindow(t *testing.T) {
	for _, w := range []int{100, 72, 60, 50} {
		v := uitest.Plain(New().SetSize(w, 30).View())
		for _, l := range strings.Split(v, "\n") {
			if lw := lipgloss.Width(l); lw > w {
				t.Errorf("a %d-column line in a %d-column window: %q", lw, w, l)
			}
		}
		if !strings.Contains(v, "河  海  湖  洗  流") || !strings.Contains(v, "三点水") {
			t.Errorf("at %d columns the detail lost its examples or name:\n%s", w, v)
		}
	}
}

// Scrolled to the last radical, then the window grows: the list scrolls
// back so it fills the window, rather than leaving blank rows below.
func TestGrowingShowsTheRadicalsAboveAgain(t *testing.T) {
	m := New().SetSize(100, 20)
	for range 40 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m = m.SetSize(100, 45)
	if want := max(0, len(m.groups)-m.visibleRows()); m.scrollOff != want {
		t.Errorf("after growing the list starts at radical %d, want %d (%d fit)", m.scrollOff, want, m.visibleRows())
	}
}

// The screen fits the window at every place in the list, so the app never
// has to cut through its boxes (#831).
func TestTheScreenFitsTheWindowHeight(t *testing.T) {
	for _, h := range []int{20, 24, 30, 45} {
		m := New().SetSize(100, h)
		for i := range len(m.groups) {
			if got := lipgloss.Height(m.View()); got > h {
				t.Errorf("%d-row window, radical %d selected: %d rows drawn", h, i, got)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
}
