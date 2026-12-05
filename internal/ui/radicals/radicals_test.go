package radicals

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
