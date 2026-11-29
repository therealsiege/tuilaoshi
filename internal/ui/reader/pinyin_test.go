package reader

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestCourseDialogueShowsItsPinyin(t *testing.T) {
	cue := "1\n00:00:01,000 --> 00:00:02,000\n"
	store := uitest.Wiki(t, map[string]string{
		"private/courses/c/episodes/c1-l01-1/zh.srt":     cue + "小明：我去公园。\n",
		"private/courses/c/episodes/c1-l01-1/pinyin.srt": cue + "Wǒ qù gōngyuán.\n",
		"private/courses/c/episodes/c1-l01-1/title.txt":  "Lesson 1 · At the Park\nA Course · Lesson 1\n",
	})
	m := New(store).SetSize(80, 30).Refresh()
	if len(m.items) != 1 || m.items[0].tag != "A Course · Lesson 1" || m.items[0].title != "Lesson 1 · At the Park" {
		t.Fatalf("items %+v; want the course dialogue", m.items)
	}
	m = press(m, tea.KeyEnter)
	if v := m.View(); !strings.Contains(v, "y: pinyin under every line") || strings.Contains(v, "gōngyuán.") {
		t.Errorf("before y:\n%s", v)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	if v := m.View(); !strings.Contains(v, "gōngyuán") {
		t.Errorf("y didn't show the pinyin:\n%s", v)
	}
}
