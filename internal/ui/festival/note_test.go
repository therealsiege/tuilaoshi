package festival

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// shows reports whether the view has the note, wrapped, in style's colour.
func shows(m Model, style lipgloss.Style) bool {
	var note strings.Builder
	m.para(&note, style, m.note)
	return m.note != "" && strings.Contains(m.View(), strings.TrimSuffix(note.String(), "\n"))
}

// A save that fails is shown as a warning, not in the colour of good news;
// the festival's reward is good news on either screen.
func TestOnlyTheRewardIsShownAsGoodNews(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor) // styled, as in a terminal
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	m := festivalOn(t, "2026-12-22")
	m, _ = m.Update(press("1"))
	restore := failSaves(t, m.store.Dir)
	m, _ = m.Update(press(string(rune('1' + m.right))))
	if !shows(m, ui.WarningStyle) {
		t.Errorf("a save that failed, not shown as a warning:\n%s", m.View())
	}
	restore()

	for i := range m.occ.Questions {
		if i > 0 { // the first is still open
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			m, _ = m.Update(press(string(rune('1' + i))))
		}
		m, _ = m.Update(press(string(rune('1' + m.right))))
	}
	if !m.claimed || !shows(m, ui.SuccessStyle) {
		t.Errorf("the reward, not shown as good news on the question:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !shows(m, ui.SuccessStyle) {
		t.Errorf("the reward, not shown as good news back on the festival:\n%s", m.View())
	}
	m, _ = m.Update(press("1"))
	if !shows(m, ui.WarningStyle) {
		t.Errorf("%q, not shown as a warning:\n%s", m.note, m.View())
	}
}
