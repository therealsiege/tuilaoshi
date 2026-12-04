package reader

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/model"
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

// A long gloss under a long text still fits the window: the text gives
// up the rows, so the status at the bottom isn't cut off (#560).
func TestALongGlossFitsTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})
	long := strings.Repeat("我们去饭馆吃饭，", 40) + "菜单。"
	two := []model.Card{{Chinese: "我们", Pinyin: "wǒmen", English: "we"}, {Chinese: "我们", Pinyin: "wǒmen", English: "us"}}
	m := New(store).SetSize(80, 24).Refresh().OpenText("Long", []string{long}, two)
	if m.current() != "我们" {
		t.Fatalf("the cursor starts on %q", m.current())
	}
	m.english, m.audio = []string{"We go to the restaurant to eat."}, "clip.mp3"
	m.status = "我们 will come back for review tomorrow"
	out := m.View()
	if n := strings.Count(out, "\n") + 1; n > 24 {
		t.Errorf("%d rows in a 24-row window:\n%s", n, out)
	}
	if !strings.Contains(out, "will come back for review tomorrow") {
		t.Errorf("no status:\n%s", out)
	}
}

// A long English line and a long status wrap to the window too, on the
// text and on the storyteller's shelf (#557).
func TestEnglishAndTheStatusWrapToTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh().OpenText("Long", []string{"小张：谢谢。"}, nil)
	long := strings.Repeat("The monk thanks the cook for the rice and walks on west, ", 3) + "toward the mountain."
	m.english = []string{long}
	m.status = "The storyteller lost his voice: " + strings.Repeat("a long reason why the call failed, ", 3) + "and that is all."
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	for name, out := range map[string]string{"text": m.View(), "shelf": m.viewShelf()} {
		for _, l := range strings.Split(out, "\n") {
			if w := lipgloss.Width(l); w > 80 {
				t.Errorf("%s: a row %d columns wide: %s", name, w, l)
			}
		}
		if !strings.Contains(out, "all.") {
			t.Errorf("%s: the end of the status is missing:\n%s", name, out)
		}
	}
	if !strings.Contains(m.View(), "toward the mountain.") {
		t.Errorf("the end of the English is missing:\n%s", m.View())
	}
}
