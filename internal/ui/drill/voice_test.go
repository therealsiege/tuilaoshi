package drill

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// speaks reports whether a screen's command includes speech: the cursor's
// blink alone, or nothing, is silence. It never plays anything.
func speaks(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, batch := cmd().(tea.BatchMsg)
	return batch
}

// A card that asks for the Chinese to be typed from its meaning or its
// sentence doesn't say it first, nor on ctrl+r; the others do.
func TestACardDoesntSayItsAnswer(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("FISH_AUDIO_API_KEY", "a voice, never called")
	word := func(id string) model.Card {
		return model.Card{ID: id, Chinese: "书", English: "book", Type: model.CardCharacter, Examples: []string{"- 我有一本书。"}}
	}
	for mode, want := range map[model.DrillMode]bool{
		model.ModeRecognition: true,
		model.ModeListening:   true,
		model.ModeProduction:  false,
		model.ModeSentence:    false,
	} {
		t.Run(string(mode), func(t *testing.T) {
			store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
			m := New(store, claude.New(), audio.New(), input.NewDict()).SetSize(80, 30)
			m.mode = mode
			first, cmd := m.Update(loadCardsMsg{})
			if first.state != statePrompt {
				t.Fatalf("state %v, want the first card", first.state)
			}
			if first.effectiveMode() == mode && speaks(cmd) != want {
				t.Errorf("the first card spoken: %v, want %v", !want, want)
			}

			m.cards, m.state = []model.Card{word("a"), word("b")}, statePrompt
			_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
			if (cmd != nil) != want {
				t.Errorf("ctrl+r speaks: %v, want %v", cmd != nil, want)
			}
			if got := strings.Contains(m.View(), "ctrl+r replay"); got != want {
				t.Errorf("the help offers ctrl+r: %v, want %v", got, want)
			}

			m.state = stateEval
			graded, cmd := m.Update(evalResultMsg{result: model.DrillResult{Correct: true}})
			if (cmd != nil) == want {
				t.Errorf("the word said once graded: %v, want %v", cmd != nil, !want)
			}
			next, cmd := graded.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if next.state != statePrompt || speaks(cmd) != want {
				t.Errorf("the next card (state %v) spoken: %v, want %v", next.state, speaks(cmd), want)
			}
		})
	}
}
