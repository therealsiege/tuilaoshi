package drill

import (
	"hash/fnv"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// pick is a choice among n made by the card, the same each time it is
// asked, so a card doesn't change while it's on screen.
func pick(id string, n int) int {
	h := fnv.New32a()
	h.Write([]byte(id)) //nolint:errcheck // hash writes never fail
	return int(h.Sum32() % uint32(n))
}

// salted is the card as this drill's picks see it: the same throughout the
// drill, different in the next.
func (m Model) salted(c model.Card) model.Card {
	c.ID += m.salt
	return c
}

// sentenceFor is an example sentence holding the card's word, to blank it
// out, picked by the card; ok is false when it has none.
func sentenceFor(c model.Card) (string, bool) {
	var usable []string
	for _, ex := range c.Examples {
		if ex = strings.TrimPrefix(ex, "- "); c.Chinese != "" && strings.Contains(ex, c.Chinese) {
			usable = append(usable, ex)
		}
	}
	if len(usable) == 0 {
		return "", false
	}
	return usable[pick(c.ID+"#sentence", len(usable))], true
}

// mixMode is a card's mode in Random Mix: recognition, production,
// listening, or a sentence to fill when it has one, picked by the card.
func mixMode(c model.Card) model.DrillMode {
	modes := []model.DrillMode{model.ModeRecognition, model.ModeProduction, model.ModeListening}
	if _, ok := sentenceFor(c); ok {
		modes = append(modes, model.ModeSentence)
	}
	return modes[pick(c.ID, len(modes))]
}
