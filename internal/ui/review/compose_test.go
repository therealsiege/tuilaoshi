package review

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// Enter while a syllable is being composed picks its character; it
// doesn't grade the answer without it (#495).
func TestEnterWhileComposingPicksTheCharacterFirst(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.NewServer("http://127.0.0.1:1", "tok", nil), nil, input.NewFromCards(nil)).SetSize(80, 30)
	m, _ = m.Update(loadDueMsg{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyCtrlAt}, {Type: tea.KeyCtrlAt}, {Type: tea.KeyRunes, Runes: []rune("ni")}, {Type: tea.KeySpace},
		{Type: tea.KeyRunes, Runes: []rune("hao")}, {Type: tea.KeyEnter},
	} {
		m, _ = m.Update(k)
	}
	if m.state != stateDrill || m.input.Value() != "你好" {
		t.Fatalf("enter while composing: state %v, input %q", m.state, m.input.Value())
	}
	if m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}); m.state != stateEval {
		t.Errorf("the next enter didn't send: state %v", m.state)
	}
}
