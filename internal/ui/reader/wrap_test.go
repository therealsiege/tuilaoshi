package reader

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A line longer than the window wraps to it, so every word, the selected
// one too, is on screen; with pinyin on it still fits the window (#439).
func TestALongLineWrapsToTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})
	long := strings.Repeat("我们去饭馆吃饭，", 20) + "菜单。"
	m := New(store).SetSize(80, 30).Refresh().OpenText("Long", []string{"小张：谢谢。", long}, nil)
	for _, pinyin := range []bool{false, true} {
		if pinyin != m.showPinyin {
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
		}
		for range len(m.words) {
			m = press(m, tea.KeyRight)
		}
		if m.current() != "菜单" {
			t.Fatalf("the cursor ends on %q", m.current())
		}
		out := m.View()
		for _, l := range strings.Split(out, "\n") {
			if w := lipgloss.Width(l); w > 80 {
				t.Errorf("pinyin %v: a row %d columns wide: %s", pinyin, w, l)
			}
		}
		if n := strings.Count(out, "\n") + 1; n > 30 {
			t.Errorf("pinyin %v: %d rows in a 30-row window", pinyin, n)
		}
		if got := strings.Count(out, "菜单"); got < 2 { // the last word, and its gloss
			t.Errorf("pinyin %v: the selected last word isn't shown:\n%s", pinyin, out)
		}
	}
}
