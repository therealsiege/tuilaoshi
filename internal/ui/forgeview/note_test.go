package forgeview

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The note that Claude couldn't be reached wraps to a narrow window
// instead of running past its edge (#861).
func TestTheClaudeDownNoteFitsANarrowWindow(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor) // styled, as in a terminal
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })

	m := unlooked(t)
	m.decompose = func(context.Context, []string) (map[string][]string, error) {
		return nil, errors.New("offline")
	}
	m = m.SetSize(60, 30)
	m, cmd := m.Refresh()
	if cmd == nil {
		t.Fatal("new characters should be looked up first")
	}
	m, _ = m.Update(cmd())
	if m.note == "" {
		t.Fatal("a failed lookup should leave a note")
	}
	view := m.View()
	if !strings.Contains(view, "Couldn't reach Claude") {
		t.Fatalf("the note isn't shown:\n%s", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "Nothing to forge") || strings.Contains(line, "New characters' parts") {
			continue // the empty forge's own lines: #716 wraps those
		}
		if w := lipgloss.Width(line); w > 60 {
			t.Errorf("line %d columns wide in a 60-column window: %q", w, line)
		}
	}
}
