package drill

import (
	"fmt"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Random Mix gives each card one mode, the same at every redraw and when
// graded; all four come up; a sentence only for a card with one to fill.
func TestRandomMixKeepsACardsMode(t *testing.T) {
	seen := map[model.DrillMode]bool{}
	for i := range 200 {
		c := model.Card{ID: fmt.Sprintf("characters/c%d.md", i), Chinese: "书", Examples: []string{"- 我有一本书。"}}
		m := Model{mode: model.DrillMode("random"), cards: []model.Card{c}}
		first := m.effectiveMode()
		for range 5 {
			if got := m.effectiveMode(); got != first {
				t.Fatalf("%s: %s then %s", c.ID, first, got)
			}
		}
		seen[first] = true
	}
	if len(seen) != 4 {
		t.Errorf("modes that came up: %v", seen)
	}
	for i := range 200 {
		c := model.Card{ID: fmt.Sprintf("characters/c%d.md", i), Chinese: "书", Examples: []string{"- 他走了。"}} // no 书 to blank out
		if mixMode(c) == model.ModeSentence {
			t.Fatalf("%s: a sentence without the word", c.ID)
		}
	}
}

// A sentence card shows the same sentence at every redraw.
func TestASentenceCardKeepsItsSentence(t *testing.T) {
	c := model.Card{ID: "characters/shu1.md", Chinese: "书", Examples: []string{"- 我有一本书。", "- 这本书很好。", "- 他不看书。"}}
	first, ok := sentenceFor(c)
	if !ok {
		t.Fatal("no sentence")
	}
	for range 10 {
		if got, _ := sentenceFor(c); got != first {
			t.Fatalf("%q then %q", first, got)
		}
	}
	m := Model{mode: model.ModeSentence, cards: []model.Card{c}}
	if a, b := m.renderCard(c), m.renderCard(c); a != b {
		t.Error("the card changed between two redraws")
	}
}

// A sentence card with no sentence holding its word is asked its meaning,
// and graded as what it asks: recognition, shown and graded alike.
func TestASentenceCardWithoutASentenceIsAskedAndGradedAsRecognition(t *testing.T) {
	bare := model.Card{ID: "characters/shu1.md", Chinese: "书", English: "book", Examples: []string{"- 他走了。"}}
	m := Model{mode: model.ModeSentence, cards: []model.Card{bare}}
	if got := m.effectiveMode(); got != model.ModeRecognition {
		t.Errorf("graded as %s", got)
	}
	if view := m.renderCard(bare); !strings.Contains(view, "What does this mean?") || !strings.Contains(view, string(model.ModeRecognition)) {
		t.Errorf("shown as:\n%s", view)
	}
	with := bare
	with.Examples = []string{"- 我有一本书。"}
	m.cards = []model.Card{with}
	if got := m.effectiveMode(); got != model.ModeSentence {
		t.Errorf("a card with a sentence graded as %s", got)
	}
}
