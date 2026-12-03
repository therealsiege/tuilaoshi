package rpg

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// lostOnTheRoad is a wild encounter on the road to Chang'an whose last wrong
// answer has taken the pilgrim's last HP, on the enemy's attack.
func lostOnTheRoad(t *testing.T) Model {
	t.Helper()
	store := stageWiki(t, 0, 4)
	if err := store.SetPlace(wiki.Place{Region: "changan", X: 10, Y: 6}); err != nil {
		t.Fatal(err)
	}
	m, _ := enter(New(store, nil, nil).Encounter(journey.SoldiersAt(5)[0]))
	m, _ = wrong(m)
	playerDown(&m)
	if m.state != stateEnemyAttack {
		t.Fatalf("state %s, want the enemy's attack", stateNames[m.state])
	}
	return m
}

// woke checks the pilgrim woke in a town (or the region's start), half HP.
func woke(t *testing.T, m Model) {
	t.Helper()
	place, err := m.store.Place()
	if err != nil || place.Wounds != m.battle.Player.MaxHP/2 {
		t.Errorf("wounds %d of %d (%v), want half HP", place.Wounds, m.battle.Player.MaxHP, err)
	}
	rm := journey.BuildMap(journey.RegionByID("changan"))
	at := journey.Point{X: place.X, Y: place.Y}
	if _, town := rm.Towns[at]; !town && at != rm.Start {
		t.Errorf("at %v, want a town or the region's start", at)
	}
}

// Leaving a lost road battle, by esc or by quitting, carries the pilgrim to
// town as enter does, from the defeat screen or the blow that brought it.
func TestLeavingALostRoadBattleStillFalls(t *testing.T) {
	t.Run("from the last blow", func(t *testing.T) {
		woke(t, lostOnTheRoad(t).Leave())
	})
	t.Run("from the defeat screen", func(t *testing.T) {
		m, _ := enter(lostOnTheRoad(t))
		if m.state != stateDefeat {
			t.Fatalf("state %s, want defeat", stateNames[m.state])
		}
		woke(t, m) // already: a killed game can't dodge it either
		if v := m.View(); !strings.Contains(v, "wake in the last town") || strings.Contains(v, "try again") {
			t.Errorf("the help says:\n%s", v)
		}
		woke(t, m.Leave())
	})
}

// A fall happens once: after it the wounds are the road's to change.
func TestAFallHappensOnce(t *testing.T) {
	m, _ := enter(lostOnTheRoad(t))
	if err := m.store.SetWounds(3); err != nil {
		t.Fatal(err)
	}
	m, _ = enter(m)
	m = m.Leave()
	if place, err := m.store.Place(); err != nil || place.Wounds != 3 {
		t.Errorf("wounds %d (%v), want them left at 3", place.Wounds, err)
	}
}

// Fleeing a fight not yet lost keeps its wounds where the pilgrim stands,
// and losing a spar moves no one.
func TestOnlyALostRoadBattleFalls(t *testing.T) {
	m := lostOnTheRoad(t)
	m.battle.Player.HP = m.battle.Player.MaxHP - 7
	m = m.Leave()
	if p, err := m.store.Place(); err != nil || p.X != 10 || p.Y != 6 || p.Wounds != 7 {
		t.Errorf("fled to %+v (%v), want where the pilgrim stood with 7 wounds", p, err)
	}
	m = lostOnTheRoad(t)
	m.road = false
	m, _ = enter(m)
	m = m.Leave()
	if p, err := m.store.Place(); err != nil || p.X != 10 || p.Y != 6 || p.Wounds != 0 {
		t.Errorf("a lost spar left %+v (%v), want the pilgrim untouched", p, err)
	}
}
