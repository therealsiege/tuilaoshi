package rpg

import "fmt"

// Difficulty tunes battles to recent accuracy, keeping recall effortful
// but winnable: shaky players get recognition questions and an extra
// reveal, strong ones more writing, listening and sentence building.
type Difficulty int

const (
	Easier Difficulty = iota - 1
	Normal
	Harder
)

const (
	// RecentAnswers is how many recent answers set the difficulty.
	RecentAnswers = 60
	// minAnswers is the fewest recent answers worth adapting to.
	minAnswers  = 20
	easierBelow = 70 // percent right
	harderAbove = 90
)

// DifficultyFor picks the difficulty for right answers out of the recent
// answered, on the counts themselves: 29 of 32 is over 90%.
func DifficultyFor(right, answered int) Difficulty {
	switch {
	case answered < minAnswers:
		return Normal
	case right*100 < easierBelow*answered:
		return Easier
	case right*100 > harderAbove*answered:
		return Harder
	}
	return Normal
}

// Adapts reports whether that many recent answers are enough to set the
// difficulty by.
func Adapts(answered int) bool { return answered >= minAnswers }

// Percent is right out of answered in whole percent, rounded down, or 0
// when nothing was answered.
func Percent(right, answered int) int {
	if answered == 0 {
		return 0
	}
	return right * 100 / answered
}

// Says describes the difficulty for the battle intro, or "" when normal.
// pct is the recent percent right it was adapted to, or below 0 when the
// learner's setting chose it.
func (d Difficulty) Says(pct int) string {
	why := fmt.Sprintf("Recent answers %d%% right", pct)
	if pct < 0 {
		why = map[Difficulty]string{Easier: "Gentler battles, as set", Harder: "Sterner battles, as set"}[d]
	}
	switch d {
	case Easier:
		return why + ": recognition questions and an extra reveal (w)"
	case Harder:
		return why + ": more writing, listening and sentences, and a stronger gauntlet"
	}
	return ""
}

// production question kinds make the player produce or decode rather than recognise.
var production = map[string]bool{"write": true, "listening": true, "order": true}

// tune adjusts the question kinds on offer for the difficulty: easier drops
// the production kinds when others remain; harder offers them twice as often.
func (d Difficulty) tune(categories []string) []string {
	var out []string
	for _, c := range categories {
		switch {
		case d == Easier && production[c]:
			continue
		case d == Harder && production[c]:
			out = append(out, c, c)
		default:
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return categories
	}
	return out
}
