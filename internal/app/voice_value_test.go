package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The voice picker hands back the game as a Model like every other
// screen, so a game stopped right after a key there (the terminal closed)
// still runs Quit, which needs the final model to be an app.Model (#736).
func TestTheVoicePickerReturnsTheGameAsAModel(t *testing.T) {
	m, err := New(uitest.Wiki(t, nil).Dir)
	if err != nil {
		t.Fatal(err)
	}
	m.currentView = ui.ViewVoicePicker
	for _, k := range []tea.KeyMsg{{Type: tea.KeyDown}, {Type: tea.KeyUp}, {Type: tea.KeyTab}, {Type: tea.KeyEsc}, {Type: tea.KeyEnter}, {Type: tea.KeyRunes, Runes: []rune("x")}} {
		m.currentView = ui.ViewVoicePicker
		next, _ := m.Update(k)
		if _, ok := next.(Model); !ok {
			t.Errorf("after %q on the voice picker the game is a %T, not an app.Model", k.String(), next)
		}
	}
}
