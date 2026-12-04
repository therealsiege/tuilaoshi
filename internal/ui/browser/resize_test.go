package browser

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A page shown in a wide window is wrapped again when the window narrows,
// not kept at the old width from the cache and cropped at the pane's edge.
func TestAPageIsWrappedAgainWhenTheWindowNarrows(t *testing.T) {
	body := "---\ntype: reference\n---\n\n# Long\n\n" + strings.Repeat("word ", 80) + "\n"
	m := New(uitest.Wiki(t, map[string]string{"reference/long.md": body})).SetSize(200, 40).Refresh()
	m = m.SetSize(200, 40) // shown and cached at 200 columns
	m = m.SetSize(90, 40)
	view := m.viewport.View()
	for _, l := range strings.Split(view, "\n") {
		if w := lipgloss.Width(l); w > m.viewport.Width {
			t.Fatalf("a row %d wide in a %d-wide pane: %q", w, m.viewport.Width, l)
		}
	}
	if n := strings.Count(view, "word"); n != 80 { // none cropped off the edge
		t.Errorf("%d of the 80 words shown at %d columns:\n%s", n, m.viewport.Width, view)
	}
}

// Resizing the window while reading a long page keeps the reading place
// (about the same share of the page), not the top.
func TestResizingKeepsThePlaceInAPage(t *testing.T) {
	var body strings.Builder
	body.WriteString("---\ntype: reference\n---\n\n# Long\n\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&body, "line %d\n\n", i)
	}
	m := New(uitest.Wiki(t, map[string]string{"reference/long.md": body.String()})).SetSize(120, 40).Refresh()
	m.viewport.SetYOffset(200)
	before := m.viewport.ScrollPercent()

	m = m.SetSize(120, 30)
	if m.viewport.YOffset == 0 {
		t.Fatal("a resize went back to the top of the page")
	}
	m = m.SetSize(90, 30)
	if got := m.viewport.ScrollPercent(); got < before-0.1 || got > before+0.1 {
		t.Errorf("after narrowing, %.2f of the way down the page, want about %.2f", got, before)
	}
}

// A window that shrinks keeps the selected page's row on screen.
func TestShrinkingKeepsTheSelectedRowInView(t *testing.T) {
	m := testBrowser(t, 100, 40)
	for i := 0; i < 30; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	m = m.SetSize(100, 14)
	if !strings.Contains(uitest.Plain(m.View()), "▸") {
		t.Errorf("the selected row is off the list after the window shrank:\n%s", uitest.Plain(m.View()))
	}
}
