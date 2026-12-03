package review

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A call that fails grades nothing: the answer waits to be sent again, or
// to be checked without Claude.
func TestAFailedGradeIsNotAWrongAnswer(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadDueMsg{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	answer := m.items[m.cursor].English
	m.input.SetValue(answer)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state != stateEval {
		t.Fatalf("not sent: state %v", m.state)
	}

	m, _ = m.Update(reviewEvalMsg{err: errors.New("no connection")})
	if m.state != stateDrill || m.input.Value() != answer || m.total != 0 || len(m.session.Items) != 0 {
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
