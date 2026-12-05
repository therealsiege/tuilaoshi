package app

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The journey, assessment, collection, map and forge screens fit a
// 60-column window: no line runs past its edge (#715).
func TestScreensFitASixtyColumnWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	const width = 60
	for _, v := range []ui.View{ui.ViewJourney, ui.ViewAssess, ui.ViewCollection, ui.ViewMap, ui.ViewForge} {
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 30})
		m = step(t, m, ui.SwitchTo(v)())
		if m.currentView != v {
			t.Fatalf("at %v, want %v", m.currentView, v)
		}
		for _, l := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(l) > width {
				t.Errorf("view %v: a line %d wide: %q", v, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
}
