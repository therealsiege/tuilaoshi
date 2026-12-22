package review

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestAFinishedQueueIsSavedOnce(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadDueMsg{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.input.SetValue(m.items[m.cursor].English)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if got := store.TodayStats(time.Now()); got.CardsReviewed != 1 || got.Correct != 1 {
		t.Fatalf("after the last card: %+v", got)
	}
	m.Leave()
	if got := store.TodayStats(time.Now()); got.CardsReviewed != 1 {
		t.Errorf("leaving a finished queue counted its answers again: %+v", got)
	}
}

func TestASecondPassSavesOnlyItsOwnAnswers(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadDueMsg{})
	first := m.items
	for pass := 1; pass <= 2; pass++ {
		if pass == 2 { // the card is due again
			m.items = first
		}
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m.input.SetValue(m.items[m.cursor].English)
		var cmd tea.Cmd
		m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m, _ = m.Update(cmd())
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
		if got := store.TodayStats(time.Now()).CardsReviewed; got != pass {
			t.Errorf("after pass %d: %d answers counted", pass, got)
		}
	}
}
