package drill

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestAFinishedDeckIsSavedOnce(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m, _ = m.Update(loadCardsMsg{})
	m.input.SetValue(m.cards[m.current].English)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m.state != stateDone {
		t.Fatalf("state %v after the last card", m.state)
	}
	if got := store.TodayStats(time.Now()); got.CardsReviewed != 1 || got.Correct != 1 {
		t.Fatalf("after the last card: %+v", got)
	}
	m = m.Leave()
	// Back to the mode picker, then away without drilling.
	m.Refresh().Leave()
	if got := store.TodayStats(time.Now()); got.CardsReviewed != 1 {
		t.Errorf("the finished deck was counted again: %+v", got)
	}
}

// An earlier load's error doesn't stay to hide a later drill's result.
func TestALoadErrorDoesntOutliveTheLoad(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict()).SetSize(80, 30)
	m.err, m.state = errors.New("reading the wiki: disk on fire"), stateDone // as a failed load leaves it
	m, _ = m.Update(loadCardsMsg{})
	m.input.SetValue(m.cards[m.current].English)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if v := m.View(); m.state != stateDone || strings.Contains(v, "disk on fire") || !strings.Contains(v, "Session Complete") {
		t.Errorf("state %v after the last card:\n%s", m.state, v)
	}
}
