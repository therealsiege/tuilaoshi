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
