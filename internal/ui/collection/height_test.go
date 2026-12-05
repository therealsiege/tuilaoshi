package collection

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// chromeRows is the rows of a 100-column window that aren't the list: the
// title, blurb, tabs, blank rows, the note's row and the help.
const chromeRows = 9

// TestTheCollectionFitsTheWindowHeight: below 88 columns the list sits
// above the set's cards; both, and the help line, fit a 24-row window, and
// the cursor stays on screen as it moves down the list.
func TestTheCollectionFitsTheWindowHeight(t *testing.T) {
	for _, w := range []int{60, 80, 100} {
		m := collectionWiki(t).SetSize(w, 24)
		for i := 0; i < 30; i++ {
			v := m.View()
			if h := lipgloss.Height(v); h > 24 {
				t.Fatalf("%d cols, cursor %d: the collection is %d rows tall on a 24-row window:\n%s", w, i, h, v)
			}
			if !strings.Contains(v, "esc back") || !strings.Contains(v, "collected · reward") {
				t.Fatalf("%d cols, cursor %d: the help line or the set's cards are gone:\n%s", w, i, v)
			}
			if !strings.Contains(v, "▸") {
				t.Fatalf("%d cols, cursor %d: the cursor is off screen:\n%s", w, i, v)
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
}

// TestALongClaimNoteFitsTheCollection: a note that wraps still leaves the
// help line on screen.
func TestALongClaimNoteFitsTheCollection(t *testing.T) {
	m := collectionWiki(t).SetSize(80, 24)
	m.note, m.noteErr = "Not saved: "+strings.Repeat("disk I/O error while writing the purse ", 3), true
	v := m.View()
	if h := lipgloss.Height(v); h > 24 || !strings.Contains(v, "esc back") {
		t.Errorf("%d rows tall:\n%s", h, v)
	}
	for _, line := range strings.Split(v, "\n") {
		if lw := lipgloss.Width(line); lw > 80 {
			t.Errorf("a line %d columns wide on an 80-column window: %q", lw, line)
		}
	}
}
