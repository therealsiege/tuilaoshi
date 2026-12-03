package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
)

func TestCtrlCQuitsFromAnyScreen(t *testing.T) {
	for _, v := range []ui.View{ui.ViewDashboard, ui.ViewReview, ui.ViewDrill, ui.ViewBattle, ui.ViewChat, ui.ViewVoicePicker, ui.ViewMap} {
		for _, help := range []bool{false, true} {
			_, cmd := Model{currentView: v, showHelp: help}.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			if cmd == nil {
				t.Errorf("view %v, help %v: ctrl+c did nothing", v, help)
				continue
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Errorf("view %v, help %v: ctrl+c did not quit", v, help)
			}
		}
	}
}
