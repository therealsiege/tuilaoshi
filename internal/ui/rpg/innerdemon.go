package rpg

import (
	"time"

	"github.com/therealsiege/tuilaoshi/internal/fight"
)

// Fighting the Inner Demon: a boss battle at camp (full HP, a rematch after
// a loss) quizzing only the week's missed words, stronger the more there
// are (fight.InnerDemonBattle). The first win each week pays copper and an
// ingot.

// InnerDemon readies the fight with the week's Inner Demon.
func (m Model) InnerDemon() Model {
	m.road = false
	m = m.Refresh()
	missed, err := fight.MissedThisWeek(m.store, time.Now())
	if err != nil {
		m.loadErr = err
		return m
	}
	m.stage, m.gauntlet, m.foe, m.spirit, m.nightmare = nil, nil, 0, nil, nil
	m.inner, m.cards = true, missed
	m.battle = fight.InnerDemonBattle(missed, m.mastered)
	m.setQuestionKinds()
	m.applyAbilities(m.cleared)
	m.battle.Radicals = m.radicals
	m.state = stateIntro
	return m.startSession()
}
