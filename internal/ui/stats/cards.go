package stats

import (
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// cardStat is what the progress panels count of one card: a character or
// grammar page, or one word of a vocabulary page's table.
type cardStat struct {
	typ      model.CardType
	level    string // its page's HSK level
	interval int    // days, as saved by the game; 0 for a card still new
}

// cardStats counts the cards one each: a vocabulary page's words are
// scheduled one by one ("path#word"), so its own interval says nothing of
// them. A card the game hasn't scheduled is new, as the game treats it.
func cardStats(pages []model.Page, cards []model.Card, scheduled map[string]bool) []cardStat {
	level := make(map[string]string, len(pages))
	for _, p := range pages {
		level[p.Path] = p.Level
	}
	out := make([]cardStat, 0, len(cards))
	for _, c := range cards {
		path, _, _ := strings.Cut(c.ID, "#")
		st := cardStat{typ: c.Type, level: level[path]}
		if scheduled[c.ID] {
			st.interval = c.ReviewInterval
		}
		out = append(out, st)
	}
	return out
}
