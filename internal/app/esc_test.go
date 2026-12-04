package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// esc back to camp from a drill shows a milestone reached there, as the
// other ways to camp do.
func TestEscToCampShowsAMilestone(t *testing.T) {
	m, err := New(uitest.Wiki(t, nil).Dir)
	if err != nil {
		t.Fatal(err)
	}
	m.currentView, m.prevLevel = ui.ViewDrill, 0 // level 1 reached in the drill
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if got := next.(Model); got.currentView != ui.ViewDashboard || got.celebration == nil {
		t.Errorf("at %v, celebration %v", got.currentView, got.celebration)
	}
}
