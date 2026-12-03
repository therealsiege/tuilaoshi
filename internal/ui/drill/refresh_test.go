package drill

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A new drill starts its own combo: nothing of the last drill's is left.
func TestANewDrillStartsItsOwnCombo(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	for range 6 {
		m.cards = append(m.cards, model.Card{ID: "characters/shu1.md", Chinese: "书"})
	}
	for range 5 {
		m.state = stateEval // an answer is out to be graded
		m, _ = m.Update(evalResultMsg{result: model.DrillResult{Correct: true}})
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m.combo != 5 || m.maxCombo != 5 || m.comboMsg == "" {
		t.Fatalf("combo %d, best %d, message %q after five right", m.combo, m.maxCombo, m.comboMsg)
	}
	m = m.Leave().Refresh()
	if m.combo != 0 || m.maxCombo != 0 || m.comboMsg != "" {
		t.Errorf("the next drill starts at combo %d, best %d, message %q", m.combo, m.maxCombo, m.comboMsg)
	}
}
