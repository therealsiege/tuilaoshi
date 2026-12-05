package collection

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// bigFamily is a wiki whose 木 family has as many characters as the real
// one (228), more than the cards pane has rows for.
func bigFamily(t *testing.T) Model {
	t.Helper()
	files := map[string]string{"journey.yaml": "cleared: {}\n"}
	for i := 0; i < 228; i++ {
		ch := string(rune(0x6800 + i))
		files[fmt.Sprintf("characters/c%d.md", i)] = "---\ntype: character\nreview_interval: 7\n---\n\n# " + ch +
			"\n\n- **Character**: " + ch + "\n- **Radical**: 木 wood\n"
	}
	m := New(uitest.Wiki(t, files)).SetSize(100, 30).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	return m
}

// TestABigFamilyFitsTheWindowHeight: a family of 228 characters shows as
// many as the window has rows for, says how many more there are, and
// leaves the help line on screen, side by side and stacked.
func TestABigFamilyFitsTheWindowHeight(t *testing.T) {
	for _, size := range [][2]int{{100, 24}, {120, 30}, {80, 30}, {80, 24}} {
		m := bigFamily(t).SetSize(size[0], size[1])
		v := m.View()
		if h := lipgloss.Height(v); h > size[1] {
			t.Errorf("%dx%d: the collection is %d rows tall:\n%s", size[0], size[1], h, v)
		}
		if !strings.Contains(v, "esc back") || !strings.Contains(v, "more") || !strings.Contains(v, "▸") {
			t.Errorf("%dx%d: the help line, the 'more' count or the cursor is gone:\n%s", size[0], size[1], v)
		}
	}
}
