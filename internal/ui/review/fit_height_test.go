package review

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The queue still fits the window when a save error shows above it: the
// error lines take rows the list gives up (#837).
func TestTheQueueFitsTheWindowUnderASaveError(t *testing.T) {
	pages := map[string]string{}
	for i := range 40 {
		pages[fmt.Sprintf("characters/c%02d.md", i)] = strings.Replace(uitest.OverdueCharacter, "book", fmt.Sprintf("book %d", i), 1)
	}
	store := uitest.Wiki(t, pages)
	set := wiki.DefaultSettings()
	set.NewWords = 40
	if err := store.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	for _, h := range []int{18, 24, 30} {
		m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, h)
		m, _ = m.Update(loadDueMsg{})
		m.saveErr, m.unsaved = errors.New("disk full"), errors.New("database is locked")
		for i := range len(m.items) {
			if got := lipgloss.Height(m.View()); got > h {
				t.Errorf("80x%d window, card %d selected: %d rows drawn", h, i, got)
				break
			}
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	}
}
