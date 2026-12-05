package rpg

import (
	"time"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/model"
	rpgengine "github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// A battle's results are recorded as it is fought: each answer reschedules
// its card, and the whole fight is saved as a session when it ends.

// startSession begins recording results for a new battle.
func (m Model) startSession() Model {
	m.session = model.Session{StartedAt: time.Now(), Type: "battle"}
	m.reviewed = fight.Reviewed{}
	m.saved, m.fell, m.saving = false, false, fight.Saving{}
	m.saveErr = nil
	m.earned, m.bonded, m.loot = wiki.Wallet{}, nil, nil
	return m
}

// recordAnswer logs an answer and reschedules its card: a miss makes it due
// again tomorrow, and a hit counts once per battle as a "Hard" review.
func (m *Model) recordAnswer(q *rpgengine.CombatQuestion, answer string, correct bool) {
	if err := fight.Record(m.store, &m.session, m.reviewed, q, answer, correct); err != nil {
		m.saveErr = err
	}
}

// saveSession writes the battle to the wiki's session log once, so it counts
// toward stats, streaks, and lifetime XP, and pays what it earned.
func (m *Model) saveSession() {
	if m.saved || m.store == nil || m.battle == nil || len(m.session.Items) == 0 {
		return
	}
	saved, paid, err := fight.Save(m.store, m.battle, m.fightFor(), &m.session, &m.saving)
	m.earned, m.wallet, m.bonded, m.loot = paid.Earned, paid.Wallet, paid.Bonded, paid.Loot
	if err != nil {
		m.saveErr = err
	}
	if saved {
		m.saved = true
		m.totalXP = m.store.TotalXP()
	}
}

// SaveErr is the first save that failed this battle, nil when all were kept.
func (m Model) SaveErr() error { return m.saveErr }

// fightFor is what this battle is fought for, which sets what it pays.
func (m Model) fightFor() fight.For {
	f := fight.For{Stage: m.stage, LastFoe: m.lastFoe(), Road: m.road, Spirit: m.spirit != nil, Inner: m.inner, Cleared: m.cleared}
	if m.nightmare != nil {
		f.Nightmare = m.nightmare.Name
	}
	return f
}
