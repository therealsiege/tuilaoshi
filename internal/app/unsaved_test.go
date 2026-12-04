package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// step sends msg and then what its command answers, once.
func step(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	m = next.(Model)
	if cmd != nil {
		if reply := cmd(); reply != nil {
			if _, batch := reply.(tea.BatchMsg); !batch {
				next, _ = m.Update(reply)
				m = next.(Model)
			}
		}
	}
	return m
}

// A review left with esc whose session can't be saved says so at camp,
// and camp's own refresh doesn't hide it.
func TestASessionThatCantBeSavedOnEscIsToldAtCamp(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	store := uitest.Wiki(t, map[string]string{
		"characters/shu1.md": uitest.OverdueCharacter,
		"sessions":           "a file where the sessions folder should be",
	})
	m, err := New(store.Dir)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, ui.SwitchTo(ui.ViewReview)())
	if m.currentView != ui.ViewReview {
		t.Fatalf("at %v", m.currentView)
	}
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("book")})
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.currentView != ui.ViewDashboard {
		t.Fatalf("esc went to %v", m.currentView)
	}
	if m.celebration != nil { // a level reached in the review comes first
		m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	if v := m.View(); !strings.Contains(v, "Could not save progress") {
		t.Errorf("camp doesn't say the session wasn't saved:\n%s", v)
	}
	m = step(t, m, tea.KeyMsg{Type: tea.KeyDown})
	if strings.Contains(m.View(), "Could not save progress") {
		t.Error("still shown after a key")
	}
}

// A battle fled with esc whose session can't be saved says so on the map
// it returns to, and the map's own refresh doesn't hide it (#570).
func TestABattleFledThatCantBeSavedIsToldOnTheMap(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	store := uitest.Wiki(t, map[string]string{
		"characters/shu1.md": uitest.OverdueCharacter,
		"sessions":           "a file where the sessions folder should be",
	})
	m, err := New(store.Dir)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, ui.SwitchTo(ui.ViewBattle)())
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // past the intro
	if strings.Contains(m.battle.View(), "Write in Chinese") {
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("书")})
		m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	} else {
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	}
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.currentView != ui.ViewMap {
		t.Fatalf("esc went to %v", m.currentView)
	}
	if m.battle.SaveErr() == nil {
		t.Fatalf("the fled battle saved: the test can't see the notice\n%s", m.battle.View())
	}
	if m.celebration != nil { // a level reached in the battle comes first
		m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	if v := m.View(); !strings.Contains(v, "Could not save progress") {
		t.Errorf("the map doesn't say the battle wasn't saved:\n%s", v)
	}
	m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	if strings.Contains(m.View(), "Could not save progress") {
		t.Errorf("the notice outlived a key:\n%s", m.View())
	}
}
