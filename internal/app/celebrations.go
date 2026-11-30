package app

import (
	"github.com/therealsiege/tuilaoshi/internal/audio"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/milestone"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/celebrate"
)

// checkCelebrations compares the journey with what was last seen and shows
// the moment it reached, if any (internal/milestone): a boss defeated, a
// rank, a level, or a streak milestone.
func (m *Model) checkCelebrations() {
	state, err := journey.Calculate(m.store)
	if err != nil {
		return // the screens report read errors; a celebration can wait for the next check
	}
	moment, seen := milestone.Check(m.seen, state, m.store.Streak())
	m.seen = seen
	if moment != nil {
		c := celebrate.From(*moment)
		m.celebration = &c
		ui.Cue(audio.LevelUp)
		m.celebrationTTL = 3
	}
}
