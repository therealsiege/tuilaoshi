package stats

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Scrolled to its last strand, the web says the strands it hides are
// above the list, not more below it (#850).
func TestTheWebSaysWhereItsHiddenStrandsAre(t *testing.T) {
	m := webModel(t, 80, 24)
	n := len(m.strands())
	rows := max(3, 24-9)
	if n <= rows {
		t.Fatalf("the fixture's %d strands fit %d rows; the test needs more", n, rows)
	}
	if out := uitest.Plain(m.View()); !strings.Contains(out, fmt.Sprintf("… %d more", n-(rows-1))) {
		t.Fatalf("unscrolled, the web should count the strands below:\n%s", out)
	}
	for range n - 1 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	}
	out := uitest.Plain(m.View())
	if strings.Contains(out, "more") {
		t.Errorf("at the last strand nothing is below, yet the web says more:\n%s", out)
	}
	if want := fmt.Sprintf("… %d above", n-(rows-1)); !strings.Contains(out, want) {
		t.Errorf("want %q:\n%s", want, out)
	}
}
