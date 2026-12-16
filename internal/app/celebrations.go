package app

import (
	"fmt"

	"github.com/therealsiege/tuilaoshi/internal/audio"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/celebrate"
)

// toCamp shows the dashboard, refreshed, with any milestone reached since
// the last look celebrated.
func (m Model) toCamp() Model {
	m.currentView = ui.ViewDashboard
	m.dashboard = m.dashboard.Refresh()
	m.checkCelebrations()
	return m
}

// checkCelebrations compares current journey state against previous snapshots
// and triggers a celebration when a rank-up or boss defeat is detected.
func (m *Model) checkCelebrations() {
	state, err := journey.Calculate(m.store)
	if err != nil {
		return // the screens report read errors; a celebration can wait for the next check
	}

	// Count currently defeated bosses.
	bossCount := 0
	for _, b := range state.Bosses {
		if b.Defeated {
			bossCount++
		}
	}

	// Boss defeat takes priority (more dramatic), then rank, then level.
	fired := false
	if bossCount > m.prevBossCount {
		// Find the most recently defeated boss (highest-index defeated one).
		for i := len(state.Bosses) - 1; i >= 0; i-- {
			if state.Bosses[i].Defeated {
				c := celebrate.BossDefeatCelebration(state.Bosses[i].Name, state.Bosses[i].English)
				m.celebration = &c
				ui.Cue(audio.LevelUp)
				m.celebrationTTL = 3
				fired = true
				break
			}
		}
	}

	// Rank gained; one lost (a mastered word failed) is no breakthrough.
	if !fired && state.Rank.Level > m.prevRank {
		c := celebrate.RankUpCelebration(state.Rank.Name, state.Rank.English)
		m.celebration = &c
		ui.Cue(audio.LevelUp)
		m.celebrationTTL = 3
		fired = true
	}

	// Level-up, saying what it brought.
	if !fired && state.Level.N > m.prevLevel {
		c := celebrate.LevelUpCelebration(state.Level.N, levelGains(state, m.prevLevel, m.prevOpenStage))
		m.celebration = &c
		ui.Cue(audio.LevelUp)
		m.celebrationTTL = 3
	}

	// Keep every snapshot current whichever celebration fires, so a level
	// gained with a rank or a boss isn't celebrated a visit late (#658).
	m.prevRank = state.Rank.Level
	m.prevBossCount = bossCount
	m.prevLevel = state.Level.N
	m.prevOpenStage = openStage(state)
}

// openStage is the number of the stage ready to fight, or 0.
func openStage(st journey.State) int {
	if s := st.Stage; s != nil && s.Status == journey.StageOpen {
		return s.Number
	}
	return 0
}

// levelGains lists what reaching the state's level brought since level from.
func levelGains(st journey.State, from, openBefore int) []string {
	gains := []string{fmt.Sprintf("Max HP +%d (now %d)", journey.HPPerLevel*(st.Level.N-from), journey.LevelHP(st.Level.N))}
	if n := openStage(st); n != 0 && n != openBefore {
		gains = append(gains, fmt.Sprintf("Tribulation %d is open (f)", n))
	}
	return append(gains, fmt.Sprintf("Next level: master %d more", st.Level.Need-st.Level.Into))
}
