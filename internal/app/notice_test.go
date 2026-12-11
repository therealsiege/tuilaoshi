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

// A town notice, asked and answered, and the diary without Claude fit a
// 60-column window (#731).
func TestNoticeAndDiaryFitSixtyColumns(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	const width = 60
	check := func(where string, m Model) {
		t.Helper()
		for _, l := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(l) > width {
				t.Errorf("%s: a line %d wide: %q", where, lipgloss.Width(l), uitest.Plain(l))
			}
		}
	}
	open := func(v ui.View) Model {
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
	m := step(t, open(ui.ViewWorld), tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "1-4 answer") {
		t.Fatalf("enter didn't open a notice:\n%s", m.View())
	}
	check("notice", m)
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	check("notice answered", m)

	m = open(ui.ViewDiary)
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("今天很好")})
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "ANTHROPIC_API_KEY") {
		t.Fatalf("the diary didn't say it needs Claude:\n%s", m.View())
	}
	check("diary", m)
}
