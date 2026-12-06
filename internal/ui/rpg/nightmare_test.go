package rpg

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A nightmare is a rematch at camp: the Inner Demon's intro and a fight
// on the road don't offer one, and n there changes nothing.
func TestANightmareIsFoughtOnlyFromCampPractice(t *testing.T) {
	store := stageWiki(t, 0, 8) // the boss of stage 8 is beaten
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	sess := model.Session{StartedAt: time.Now(), EndedAt: time.Now(), Type: "review"}
	for _, c := range cards {
		sess.Items = append(sess.Items, model.SessionItem{CardID: c.ID, Correct: false})
	}
	if err := store.WriteSession(sess); err != nil {
		t.Fatal(err)
	}
	if err := store.SetWounds(40); err != nil {
		t.Fatal(err)
	}
	if m := skipScene(New(store, nil, nil).Spar()); !strings.Contains(m.View(), "n nightmare rematch") {
		t.Fatalf("camp practice doesn't offer a nightmare:\n%s", m.View())
	}
	n := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}
	for name, m := range map[string]Model{
		"the Inner Demon":  New(store, nil, nil).InnerDemon(),
		"a road encounter": New(store, nil, nil).Encounter(journey.SoldiersAt(5)[0]),
	} {
		if strings.Contains(m.View(), "nightmare rematch") {
			t.Errorf("%s offers a nightmare:\n%s", name, m.View())
		}
		enemy, hp, inner := m.battle.Enemy.Chinese, m.battle.Player.HP, m.inner
		m, _ = m.Update(n)
		if m.nightmare != nil || m.battle.Enemy.Chinese != enemy || m.battle.Player.HP != hp || m.inner != inner {
			t.Errorf("n on %s: nightmare %v, enemy %s (was %s), HP %d (was %d)",
				name, m.nightmare, m.battle.Enemy.Chinese, enemy, m.battle.Player.HP, hp)
		}
	}
}
