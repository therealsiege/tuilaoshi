package drill

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A call that fails grades nothing: the answer waits to be sent again, or
// to be checked without Claude.
func TestAFailedGradeIsNotAWrongAnswer(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadCardsMsg{})
	answer := m.cards[m.current].English
	m.input.SetValue(answer)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state != stateEval {
		t.Fatalf("not sent: state %v", m.state)
	}

	m, _ = m.Update(evalResultMsg{asked: m.asked, err: errors.New("no connection")})
	if m.state != statePrompt || m.input.Value() != answer || m.total != 0 || len(m.session.Items) != 0 {
		t.Errorf("state %v, input %q, total %d", m.state, m.input.Value(), m.total)
	}
	if v := m.View(); !strings.Contains(v, "no connection") || strings.Contains(v, "Incorrect") {
		t.Errorf("the screen:\n%s", v)
	}

	again, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if again.state != stateEval {
		t.Errorf("enter did not try again: state %v", again.state)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.state != stateDifficulty || !m.result.Correct || m.total != 1 || m.gradeErr != nil {
		t.Errorf("checked without Claude: state %v, %+v, total %d, err %v", m.state, m.result, m.total, m.gradeErr)
	}
}

// A grade that comes after its card was left grades nothing: not the screen
// opened again, and not the answer sent from it.
func TestALateGradeIsDropped(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	answer := func(m Model, text string) (Model, tea.Cmd) {
		m, _ = m.Update(loadCardsMsg{})
		m.input.SetValue(text)
		return m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	m, late := answer(m, "not a book")
	m = m.Leave().Refresh()
	opened := m.state
	m, _ = m.Update(late())
	if m.state != opened || m.total != 0 {
		t.Errorf("the late grade was taken: state %v, total %d", m.state, m.total)
	}

	m, cmd := answer(m, "book")
	m, _ = m.Update(late())
	if m.state != stateEval {
		t.Errorf("the late grade answered another card: state %v", m.state)
	}
	m, _ = m.Update(cmd())
	if m.state != stateDifficulty || !m.result.Correct || m.total != 1 {
		t.Errorf("its own grade: state %v, %+v, total %d", m.state, m.result, m.total)
	}
}

// Claude's feedback is wrapped to the window, as in review: long feedback,
// and Chinese two columns a character, is not cut at the right edge.
func TestFeedbackIsWrappedToTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, input.NewDict()).SetSize(60, 40)
	m, _ = m.Update(loadCardsMsg{})
	m.input.SetValue("a book")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	feedback := "Close: 书 (shū) is a book, and 书本、书籍、图书馆 all build on it, so remember the radical 乙 hiding inside the shape of the character."
	m, _ = m.Update(evalResultMsg{asked: m.asked, result: model.DrillResult{Correct: true, Feedback: feedback}})
	if m.state != stateDifficulty {
		t.Fatalf("state %v, want difficulty", m.state)
	}
	v := m.View()
	for _, line := range strings.Split(v, "\n") {
		if w := lipgloss.Width(line); w > 60 {
			t.Errorf("line %d columns wide in a 60-column window: %q", w, line)
		}
	}
	if !strings.Contains(v, "图书馆") || !strings.Contains(v, "character.") {
		t.Errorf("feedback lost:\n%s", v)
	}
}
