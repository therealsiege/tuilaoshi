package roam

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// A crossing the purse can't pay for leaves the party where it is, to
// choose another way across; walking on is not crossing it.
func TestACrossingThatCantBePaidForIsChosenAgain(t *testing.T) {
	m := roadWith(t, 0, 0)
	if w, err := m.store.Wallet(); err != nil || w.Tongqian >= 10 {
		t.Fatalf("purse %+v %v: want under 10 铜钱 for the boatman", w, err)
	}
	cr := m.region.CrossAt
	m.pos.X, m.pos.Y = cr.X+1, cr.Y
	m, _ = m.step(-1, 0)
	if m.event == nil || !m.event.cross {
		t.Fatalf("no crossing at the river: %+v", m.event)
	}
	m, _ = m.Update(press("2")) // pay a boatman
	if m.event == nil || m.event.chose != -1 {
		t.Fatalf("an unpaid boatman is still chosen: %+v", m.event)
	}
	if !strings.Contains(m.View(), "choose another way across") {
		t.Errorf("not told why:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.hasCrossed() {
		t.Fatal("the party crossed without paying")
	}
	m, _ = m.Update(press("3")) // wait a day
	if strings.Contains(m.View(), "choose another way across") {
		t.Error("the note outlived a choice that was paid")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.hasCrossed() {
		t.Errorf("waiting a day should cross: event %+v, error %v", m.event, m.loadErr)
	}
}
