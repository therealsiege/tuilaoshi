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

// Every journey tab fits an 80-column window, and a town's idiom stone an
// 80- or 60-column one: the tab bar and the stone's lines wrap (#717).
func TestJourneyTabsAndStoneFitTheWindow(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	open := func(width int, v ui.View) Model {
		t.Helper()
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: width, Height: 40})
		m = step(t, m, ui.SwitchTo(v)())
		m.celebration = nil
		return m
	}
	check := func(width int, where string, m Model) {
		t.Helper()
		for _, l := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(l) > width {
				t.Errorf("%d columns, %s: a line %d wide: %q", width, where, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
	for _, width := range []int{80, 60} {
		if width == 80 { // narrower journey tabs: #718
			m := open(width, ui.ViewJourney)
			for tab := range 8 {
				check(width, "journey tab "+string(rune('0'+tab)), m)
				m = step(t, m, tea.KeyMsg{Type: tea.KeyTab})
			}
		}
		m := open(width, ui.ViewWorld)
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
		if !strings.Contains(m.View(), "type the whole idiom") {
			t.Fatalf("s didn't open the idiom stone:\n%s", m.View())
		}
		check(width, "idiom stone", m)
	}
}
