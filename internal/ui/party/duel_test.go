package party

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
)

func TestALateMoveIsNotTakenByTheNextDuel(t *testing.T) {
	m := partyWith(t, "cleared: {}\n")
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		return claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}}, nil
	}
	m, first := m.Update(press("i"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // left while the referee thinks
	m, _ = m.Update(press("i"))
	if m.duel == nil || !m.duel.waiting {
		t.Fatal("no new duel waiting on its opening")
	}
	m = m.onDuel(first().(tea.BatchMsg)[0]().(duelMsg))
	d := m.duel
	if !d.waiting || len(d.Chain) != 0 || d.Lives != bonds.DuelLives || d.Links != 0 {
		t.Errorf("the new duel took the old one's move: waiting %v, chain %v, lives %d, links %d", d.waiting, d.Chain, d.Lives, d.Links)
	}
}
