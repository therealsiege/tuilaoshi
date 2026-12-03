package chat

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

// A failed call gives the message back to send again, and the error never
// joins the talk that is sent to Claude.
func TestAFailedCallGivesTheMessageBack(t *testing.T) {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, nil)
	m.width, m.height = 100, 40
	m.messages = []Message{{Role: "user", Content: "你好"}, {Role: "assistant", Content: "你好！"}}

	m.input.SetValue("我想学习")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state != stateWaiting || len(m.messages) != 3 {
		t.Fatalf("not sent: state %v, %d messages", m.state, len(m.messages))
	}

	m, _ = m.Update(chatResponseMsg{err: errors.New("no connection")})
	if len(m.messages) != 2 || m.input.Value() != "我想学习" || m.state != stateReady {
		t.Errorf("messages %v, input %q", m.messages, m.input.Value())
	}
	if !strings.Contains(m.View(), "no connection") {
		t.Error("the screen doesn't say why")
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.messages) != 3 || m.callErr != nil {
		t.Errorf("sent again: %v, err %v", m.messages, m.callErr)
	}
}
