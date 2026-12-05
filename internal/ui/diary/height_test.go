package diary

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// TestTheDiaryFitsTheWindowHeight: four long earlier entries and a long
// note from the master on an 80x24 window still leave the help line on
// screen; the earlier entries give way, newest kept first.
func TestTheDiaryFitsTheWindowHeight(t *testing.T) {
	long := strings.Repeat("今天我们走了很远的路，山上下雨了，大家都很累，可是晚上看到了很多星星。", 2)
	for _, written := range []bool{false, true} {
		m := diaryWith(t, 1).SetSize(80, 24)
		m.written = written
		m.feedback = strings.Repeat("The second sentence needs a measure word before the noun. ", 3)
		for d := 1; d <= 6; d++ {
			m.entries = append(m.entries, wiki.DiaryEntry{Date: "2026-11-2" + string(rune('0'+d)), Day: d, Text: long})
		}
		v := m.View()
		if h := lipgloss.Height(v); h > 24 {
			t.Errorf("written=%v: the diary is %d rows tall on a 24-row window:\n%s", written, h, v)
		}
		if !strings.Contains(v, "esc back to camp") {
			t.Errorf("written=%v: the help line is gone:\n%s", written, v)
		}
		if !strings.Contains(v, "第6天") {
			t.Errorf("written=%v: the newest entry should stay on screen:\n%s", written, v)
		}
	}
}

// TestTheDiaryShowsEveryEntryThatFits: a tall window still shows all four
// earlier entries.
func TestTheDiaryShowsEveryEntryThatFits(t *testing.T) {
	m := diaryWith(t, 1).SetSize(100, 60)
	for d := 1; d <= 6; d++ {
		m.entries = append(m.entries, wiki.DiaryEntry{Date: "2026-11-2" + string(rune('0'+d)), Day: d, Text: "今天走了很远。"})
	}
	v := m.View()
	for d := 3; d <= 6; d++ {
		if !strings.Contains(v, "第"+string(rune('0'+d))+"天") {
			t.Errorf("entry for day %d is missing:\n%s", d, v)
		}
	}
}
