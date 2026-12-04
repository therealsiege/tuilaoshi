package drill

import (
	"hash/fnv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui"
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
	if c.Type == model.CardGrammar {
		return model.ModeRecognition // a pattern isn't a word to type or hear
	}
	modes := []model.DrillMode{model.ModeRecognition, model.ModeProduction, model.ModeListening}
	if _, ok := sentenceFor(c); ok {
		modes = append(modes, model.ModeSentence)
	}
	return modes[pick(c.ID, len(modes))]
}

// askable is the cards a mode can ask: production, listening and sentence
// want a word typed back, so a grammar card, whose Chinese is a pattern
// (Subject + 把 + Object + ...), is left out of them.
func askable(cards []model.Card, mode model.DrillMode) []model.Card {
	switch mode {
	case model.ModeProduction, model.ModeListening, model.ModeSentence:
	default:
		return cards
	}
	out := cards[:0:0]
	for _, c := range cards {
		if c.Type != model.CardGrammar {
			out = append(out, c)
		}
	}
	return out
}

// hushed reports whether the card's word is its answer, to be typed from its
// meaning or its sentence, so that saying it would give it away.
func (m *Model) hushed() bool {
	mode := m.effectiveMode()
	return mode == model.ModeProduction || mode == model.ModeSentence
}

// sayPrompt says the card's word as it is asked, unless it is the answer.
func (m *Model) sayPrompt() tea.Cmd {
	if m.hushed() {
		return nil
	}
	return ui.SpeakCmd(m.tts, m.cards[m.current].Chinese, "zh")
}
