package festival

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestTheFestivalFitsTheWindowHeight: on every festival's day, its story
// with the English shown and a note under it still fit an 80x24 window
// with the help line on screen; the words line gives way first.
func TestTheFestivalFitsTheWindowHeight(t *testing.T) {
	for _, day := range []string{"2026-12-22", "2027-01-15", "2027-02-06", "2027-02-20", "2026-04-05", "2027-06-09", "2027-08-08", "2027-09-15", "2026-10-18"} {
		m := festivalOn(t, day).SetSize(80, 24)
		m, _ = m.Update(press("e"))
		m.note = "Not today: read the story again and try tomorrow."
		v := m.View()
		if h := lipgloss.Height(v); h > 24 {
			t.Errorf("%s %s: the festival is %d rows tall on a 24-row window:\n%s", day, m.occ.Name, h, v)
		}
		if !strings.Contains(v, "esc back") || !strings.Contains(v, "Not today") {
			t.Errorf("%s: the help line or the note is gone:\n%s", day, v)
		}
	}
}

// TestATallWindowKeepsTheFestivalWords: with room, the words line stays.
func TestATallWindowKeepsTheFestivalWords(t *testing.T) {
	m := festivalOn(t, "2027-01-15").SetSize(80, 40)
	m, _ = m.Update(press("e"))
	if !strings.Contains(m.View(), "Words:") {
		t.Errorf("the words line is gone on a 40-row window:\n%s", m.View())
	}
}
