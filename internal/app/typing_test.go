package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/browser"
	"github.com/therealsiege/tuilaoshi/internal/ui/drill"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/review"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

var question = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")}

// ? in an answer or search box is a question mark, not help.
func TestAQuestionMarkIsTypedInAnswerAndSearchBoxes(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	fresh := func() Model {
		return Model{store: store, keys: ui.DefaultGlobalKeys(),
			drill:   drill.New(store, claude.New(), nil, input.NewDict()),
			review:  review.New(store, claude.New(), nil, input.NewDict()),
			browser: browser.New(store)}
	}
	open := func(m Model, v ui.View) Model {
		m, cmd := update(m, ui.SwitchViewMsg{Target: v})
		if cmd != nil {
			m, _ = update(m, cmd())
		}
		return m
	}

	m := open(fresh(), ui.ViewDrill)
	if m, _ := update(m, question); !m.showHelp {
		t.Error("? on the drill's mode picker didn't open help")
	}
	m, cmd := update(m, tea.KeyMsg{Type: tea.KeyEnter}) // the first mode
	m, _ = update(m, cmd())
	if m, _ = update(m, question); m.showHelp || !m.drill.Typing() {
		t.Error("drill: ? opened help instead of being typed")
	}

	m = open(fresh(), ui.ViewReview)
	m, _ = update(m, tea.KeyMsg{Type: tea.KeyEnter}) // the first card
	if m, _ = update(m, question); m.showHelp || !m.review.Typing() {
		t.Error("review: ? opened help instead of being typed")
	}

	m = open(fresh(), ui.ViewSearch)
	if m, _ = update(m, question); m.showHelp || !m.browser.Searching() {
		t.Error("search: ? opened help instead of being typed")
	}
}
