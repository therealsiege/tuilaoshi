package browser

import (
	"strings"
	"testing"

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
