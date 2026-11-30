// Package milestone is when the game celebrates, shared by the Mac and the
// phone: a demon vanquished, a cultivation breakthrough (rank), a level and
// what it brought, and a streak milestone. Each check compares the journey
// with what was last seen and names at most one moment, the most dramatic.
package milestone

import (
	"fmt"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// Events celebrated.
const (
	BossDefeated = "boss_defeated"
	RankUp       = "rank_up"
	LevelUp      = "level_up"
	StreakMile   = "streak"
)

// Moment is one celebration's words.
type Moment struct {
	Event   string
	Title   string
	Chinese string
	Desc    string
	Lines   []string // what the moment brought, one per line
	Name    string   // the demon or rank, in Chinese, when there is one
	English string
	Days    int // a streak's length
}

// Seen is the journey as last checked.
type Seen struct {
	Rank      string
	Bosses    int // bosses defeated
	Level     int
	OpenStage int // the stage that was open to fight, or 0
	Streak    int
}

// Take is the journey now, as seen: what is reached already isn't
// celebrated (a journey loaded, an app opened).
func Take(st journey.State, streak int) Seen {
	return Seen{Rank: st.Rank.Name, Bosses: defeated(st), Level: st.Level.N, OpenStage: OpenStage(st), Streak: streak}
}

func defeated(st journey.State) int {
	n := 0
	for _, b := range st.Bosses {
		if b.Defeated {
			n++
		}
	}
	return n
}

// Check names the moment to celebrate since seen, or nil, and what is seen
// now. A boss beaten comes first, then a rank, then a level, then a streak;
// one held back by a bigger moment comes at the next check.
func Check(seen Seen, st journey.State, streak int) (*Moment, Seen) {
	bosses := defeated(st)
	if bosses > seen.Bosses {
		seen.Bosses, seen.Rank = bosses, st.Rank.Name
		for i := len(st.Bosses) - 1; i >= 0; i-- {
			if b := st.Bosses[i]; b.Defeated {
				m := Boss(b.Name, b.English)
				return &m, seen
			}
		}
		return nil, seen
	}
	if st.Rank.Name != seen.Rank {
		seen.Rank, seen.Bosses = st.Rank.Name, bosses
		m := Rank(st.Rank.Name, st.Rank.English)
		return &m, seen
	}
	now := Take(st, streak)
	streakDue := streak != seen.Streak && IsStreakMilestone(streak)
	if st.Level.N > seen.Level {
		m := Level(st.Level.N, LevelGains(st, seen.Level, seen.OpenStage))
		if streakDue {
			now.Streak = seen.Streak // its turn comes next
		}
		return &m, now
	}
	if streakDue {
		m := Streak(streak)
		return &m, now
	}
	return nil, now
}

// IsStreakMilestone reports whether a streak of days is celebrated: a
// week, a month, and every hundred days.
func IsStreakMilestone(days int) bool {
	return days == 7 || days == 30 || (days > 0 && days%100 == 0)
}

// OpenStage is the number of the stage ready to fight, or 0.
func OpenStage(st journey.State) int {
	if s := st.Stage; s != nil && s.Status == journey.StageOpen {
		return s.Number
	}
	return 0
}

// LevelGains lists what reaching the state's level brought since level
// from (openBefore: the stage open then). The Mac's key to fight is in
// brackets.
func LevelGains(st journey.State, from, openBefore int) []string {
	gains := []string{fmt.Sprintf("Max HP +%d (now %d)", journey.HPPerLevel*(st.Level.N-from), journey.LevelHP(st.Level.N))}
	if n := OpenStage(st); n != 0 && n != openBefore {
		gains = append(gains, fmt.Sprintf("Tribulation %d is open (f)", n))
	}
	return append(gains, fmt.Sprintf("Next level: master %d more", st.Level.Need-st.Level.Into))
}

// Level announces a new level and what it brought.
func Level(level int, brought []string) Moment {
	return Moment{Event: LevelUp, Title: "LEVEL UP", Chinese: fmt.Sprintf("第%d级", level), Desc: fmt.Sprintf("Level %d", level), Lines: brought}
}

// Rank announces a cultivation breakthrough.
func Rank(name, english string) Moment {
	return Moment{Event: RankUp, Title: "CULTIVATION BREAKTHROUGH", Chinese: name, Desc: name + " * " + english, Name: name, English: english}
}

// Boss announces a demon vanquished.
func Boss(name, english string) Moment {
	return Moment{Event: BossDefeated, Title: "DEMON VANQUISHED", Chinese: name, Desc: name + " * " + english, Name: name, English: english}
}

// Streak announces a streak of days.
func Streak(days int) Moment {
	chinese := fmt.Sprintf("连续%d天！", days)
	if days >= 100 {
		chinese += "百日苦修！"
	}
	return Moment{Event: StreakMile, Title: "STREAK MILESTONE", Chinese: chinese, Desc: fmt.Sprintf("%d-day streak!", days), Days: days}
}
