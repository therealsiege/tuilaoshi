package rpg

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/road"
	rpgengine "github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Battles on the road (a tribulation, or a clan met on wild ground) carry
// the pilgrim's wounds in and out, and losing one means waking at the last
// town passed with half HP. Sparring at camp is practice: full HP, a
// rematch after a loss, and no tribulation cleared.

// RoadFight readies the battle for the open tribulation the pilgrim faces.
func (m Model) RoadFight() Model {
	m.road = true
	m = m.Refresh()
	m.applyWounds()
	return m
}

// Encounter readies a fight with a soldier met on wild ground, quizzing the
// coming stage's words.
func (m Model) Encounter(s journey.Soldier) Model {
	m.road = true
	m = m.Refresh()
	m.stage, m.gauntlet, m.foe, m.spirit, m.nightmare = nil, nil, 0, nil, nil
	m.battle = rpgengine.NewSoldierBattle(m.cards, s, m.mastered)
	m.setQuestionKinds()
	m.applyAbilities(m.cleared)
	m.battle.Radicals = m.radicals
	m.applyWounds()
	m.state = stateIntro // no story scene for a wild encounter
	return m.startSession()
}

// Spar readies a practice battle at camp.
func (m Model) Spar() Model {
	m.road = false
	return m.Refresh()
}

// applyWounds starts a road battle at the HP the pilgrim has left.
func (m *Model) applyWounds() {
	if !m.road || m.battle == nil || m.store == nil {
		return
	}
	if err := fight.ApplyWounds(m.store, m.battle); err != nil {
		m.loadErr = err
	}
}

// keepWounds saves the HP lost when a road battle ends or is fled.
func (m *Model) keepWounds() {
	if !m.road || m.battle == nil || m.store == nil {
		return
	}
	if err := fight.KeepWounds(m.store, m.battle); err != nil {
		m.saveErr = err
	}
}

// carry ends a lost road battle, once: the companions carry the pilgrim back
// to the last town passed in the region (or its start) to wake with half HP.
func (m *Model) carry() {
	if !m.road || m.fell {
		return
	}
	if err := fight.Fall(m.store, m.battle); err != nil {
		m.saveErr = err
		return
	}
	m.fell = true
}

// fall leaves a lost road battle for the map, where the pilgrim wakes; if
// the fall couldn't be saved, it tries again and stays until it is.
func (m Model) fall() (Model, tea.Cmd) {
	if m.carry(); !m.fell {
		return m, nil
	}
	return m, ui.SwitchTo(ui.ViewMap)
}

// PilgrimHP is the pilgrim's HP on the road and its most: level, gear and
// companions' bond upgrades raise the most, wounds lower the HP (the
// road package's rule, shared with the phone).
func PilgrimHP(store *wiki.Store) (hp, most int, err error) { return road.PilgrimHP(store) }
