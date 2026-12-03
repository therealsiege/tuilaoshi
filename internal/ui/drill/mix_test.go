package drill

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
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

// Through the screen's own Update: whatever mode Random Mix shows for a
// card, through typing and redraws, is the one the answer is graded in.
func TestRandomMixGradesInTheModeShown(t *testing.T) {
	asked := map[model.DrillMode]string{
		model.ModeRecognition: "recognize the meaning",
		model.ModeProduction:  "produce the Chinese",
		model.ModeListening:   "after hearing them spoken",
		model.ModeSentence:    "fill in the missing word",
	}
	seen := map[model.DrillMode]bool{}
	for i := range 40 {
		srv := claudetest.New(t, "CORRECT: true\nSCORE: 4\nFEEDBACK: 对")
		m := New(nil, claude.NewServer(srv.URL, "token", nil), nil, input.NewDict()).SetSize(80, 30)
		card := model.Card{ID: "characters/shu1.md", Chinese: "书", English: "book", Examples: []string{"- 我有一本书。"}}
		m.mode, m.salt, m.cards, m.state = model.DrillMode("random"), fmt.Sprint(i), []model.Card{card}, statePrompt
		m.input.Focus()
		shown := m.effectiveMode()
		for _, r := range "abc" {
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
			if !strings.Contains(m.View(), "· "+string(shown)) {
				t.Fatalf("salt %d: shown as %s, then redrawn as:\n%s", i, shown, m.View())
			}
		}
		m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if m.state != stateEval || cmd == nil {
			t.Fatalf("salt %d: state %v after answering", i, m.state)
		}
		cmd()
		reqs := srv.Requests()
		if len(reqs) != 1 || !strings.Contains(fmt.Sprint(reqs[0].Body["messages"]), asked[shown]) {
			t.Fatalf("salt %d: shown as %s, graded by %v", i, shown, reqs)
		}
		seen[shown] = true
	}
	if len(seen) != 4 {
		t.Errorf("one card over 40 drills was only asked as %v", seen)
	}
}

// Each drill mixes afresh: its cards load with a salt of their own.
func TestEachDrillHasItsOwnSalt(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"characters/shu1.md": uitest.OverdueCharacter})
	m := New(store, claude.New(), nil, input.NewDict())
	first, _ := m.Update(loadCardsMsg{})
	second, _ := m.Update(loadCardsMsg{})
	if first.salt == "" || first.salt == second.salt {
		t.Errorf("salts %q and %q", first.salt, second.salt)
	}
}

// A grammar card's Chinese is a pattern: the typed modes leave it out, and
// Random Mix asks it in recognition.
func TestGrammarCardsStayOutOfTheTypedModes(t *testing.T) {
	word := model.Card{ID: "characters/shu1.md", Chinese: "书", Type: model.CardCharacter}
	pattern := model.Card{ID: "grammar/ba3-construction.md", Chinese: "Subject + 把 + Object + Verb + Complement", Type: model.CardGrammar}
	deck := []model.Card{word, pattern}
	for _, mode := range []model.DrillMode{model.ModeProduction, model.ModeListening, model.ModeSentence} {
		if got := askable(deck, mode); len(got) != 1 || got[0].ID != word.ID {
			t.Errorf("%s asks %v", mode, got)
		}
	}
	for _, mode := range []model.DrillMode{model.ModeRecognition, model.DrillMode("random")} {
		if got := askable(deck, mode); len(got) != 2 {
			t.Errorf("%s asks %d cards, want both", mode, len(got))
		}
	}
	if len(deck) != 2 || deck[1].ID != pattern.ID {
		t.Error("askable changed the deck it was given")
	}
	for i := range 50 {
		p := pattern
		p.ID = fmt.Sprintf("grammar/g%d.md", i)
		if got := mixMode(p); got != model.ModeRecognition {
			t.Fatalf("%s mixed as %s", p.ID, got)
		}
	}
}

// With only grammar cards due, the typed modes practise the words being
// studied, as they do with nothing due.
func TestTypedModesPractiseWhenOnlyGrammarIsDue(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"characters/shu1.md":          uitest.OverdueCharacter,
		"grammar/ba3-construction.md": "---\ntype: grammar\nlevel: HSK3\n---\n\n# 把 Construction\n\n## Structure\n\nSubject + 把 + Object + Verb\n",
	})
	cards, err := store.StudyCards(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for i := range cards {
		if cards[i].Type != model.CardGrammar {
			if err := store.RecordReview(&cards[i], model.DiffGood, time.Now()); err != nil {
				t.Fatal(err)
			}
		}
	}
	due, err := wiki.DueItems(store, time.Now())
	if err != nil || len(due) != 1 || due[0].Type != model.CardGrammar {
		t.Fatalf("due %+v %v, want the grammar card alone", due, err)
	}
	for _, mode := range []model.DrillMode{model.ModeProduction, model.ModeListening, model.ModeSentence} {
		m := New(store, claude.New(), nil, input.NewDict())
		m.mode = mode
		m, _ = m.Update(loadCardsMsg{})
		if m.state != statePrompt || len(m.cards) != 1 || m.cards[0].Chinese != "书" {
			t.Errorf("%s: state %v, cards %+v", mode, m.state, m.cards)
		}
	}
}
