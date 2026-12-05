package radicals

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/mnemonic"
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

// Every example whose parts the mnemonic stories know carries its family's
// radical: 拿 is 合 over 手 (手字底), no example of 扌 提手旁 (#832).
func TestEveryExampleCarriesItsRadical(t *testing.T) {
	for _, g := range defaultRadicals() {
		for _, ch := range g.Examples {
			d, ok := mnemonic.Lookup(ch)
			if !ok {
				continue
			}
			has := false
			for _, c := range d.Components {
				has = has || c.Part == g.Radical
			}
			if !has {
				t.Errorf("%s lists %s, made of %v", g.Radical, ch, d.Components)
			}
		}
	}
}
