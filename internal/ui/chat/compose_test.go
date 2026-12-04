package chat

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
)

// Enter while a syllable is being composed picks its character, as the
// other screens do; the next enter sends the whole message (#495).
func TestEnterWhileComposingPicksTheCharacterFirst(t *testing.T) {
	m := New(claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, input.NewFromCards(nil))
	m.width, m.height = 100, 40
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyCtrlAt}, {Type: tea.KeyCtrlAt}, {Type: tea.KeyRunes, Runes: []rune("ni")}, {Type: tea.KeySpace},
		{Type: tea.KeyRunes, Runes: []rune("hao")}, {Type: tea.KeyEnter},
	} {
		m, _ = m.Update(k)
	}
	if len(m.messages) != 0 || m.input.Value() != "你好" {
		t.Fatalf("enter while composing: %d messages %v, input %q", len(m.messages), m.messages, m.input.Value())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.messages) != 1 || m.messages[0].Content != "你好" {
		t.Errorf("sent %v", m.messages)
	}
}
