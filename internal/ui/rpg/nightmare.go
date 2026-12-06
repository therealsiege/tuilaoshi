package rpg

import (
	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// A nightmare rematch brings back a beaten boss, half as strong again,
// asking only the learner's weakest words (fight.NightmareBattle).
// Pressing n on a practice battle's intro starts one; the first nightmare
// win against each boss pays a silver ingot.

// nightmareBoss is the boss a nightmare would bring back (fight.NightmareBoss),
// nil unless this is practice at camp: not the road (whose wounds it would
// leave behind), nor the Inner Demon (whose weekly pay it would claim).
func (m Model) nightmareBoss() *journey.Boss {
	if m.store == nil || m.stage != nil || m.spirit != nil || m.road || m.inner {
		return nil
	}
	return fight.NightmareBoss(m.store, m.counts, m.cleared)
}

// startNightmare replaces the practice battle with a nightmare rematch.
func (m Model) startNightmare() Model {
	boss := m.nightmareBoss()
	if boss == nil {
		return m
	}
	cards, err := m.store.StudyPool(m.clock(), journey.MinStageWords)
	if err != nil {
		m.loadErr = err
		return m
	}
	m.nightmare = boss
	m.battle, m.cards = fight.NightmareBattle(cards, *boss, m.mastered)
	m.setQuestionKinds()
	m.applyAbilities(m.cleared)
	m.battle.Radicals = m.radicals
	return m.startSession()
}
