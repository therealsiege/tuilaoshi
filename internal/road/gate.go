package road

import (
	"fmt"
	"math/rand"
	"slices"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// Grammar gates (语法关): before a region's demon's lair can be fought,
// the learner passes the grammar pattern guarding it by building
// GateRounds sentences with it. The first rounds lay word tiles in order;
// with a grader the last is a sentence of their own, typed, which passes
// when it keeps the pattern's simple rules (Unused) and the grader judges
// it right (Task and Criteria). Without one the rounds are all tiles.

// GateRounds is how many sentences pass a gate.
const GateRounds = 5

// Gate is a grammar gate being taken.
type Gate struct {
	journey.GrammarGate
	Rng    *rand.Rand // chooses the sentences and shuffles their tiles
	Rounds []int      // the tile rounds' sentences, by index into Sentences
	Round  int        // the round under way, from 0; GateRounds once passed
	Laying            // this round's tiles
	Note   string     // what came of the last try
	// Feedback is the grader's word on the typed sentence.
	Feedback string
}

// OpenGate starts the grammar gate of region from its first round: all
// tiles, or with typed the last round a sentence of the learner's own.
// ok is false when the region has no gate.
func OpenGate(region string, typed bool, rng *rand.Rand) (Gate, bool) {
	g, ok := journey.GrammarGateFor(region)
	if !ok {
		return Gate{}, false
	}
	tiles := GateRounds
	if typed {
		tiles-- // the last round is typed
	}
	run := Gate{GrammarGate: g, Rng: rng, Rounds: rng.Perm(len(g.Sentences))[:min(tiles, len(g.Sentences))]}
	run.Shuffle()
	return run, true
}

// Passed reports whether every round is done.
func (g *Gate) Passed() bool { return g.Round >= GateRounds }

// Typed reports whether this round is the sentence of the learner's own.
func (g *Gate) Typed() bool { return !g.Passed() && g.Round >= len(g.Rounds) }

// Sentence is the tile round's sentence.
func (g *Gate) Sentence() journey.TileSentence { return g.Sentences[g.Rounds[g.Round]] }

// Shuffle lays the round's tiles out afresh, never in the right order.
func (g *Gate) Shuffle() {
	g.shuffle(g.Sentence(), g.Rng)
}

// Chosen is the words of the shown tiles at positions, in that order.
func (g *Gate) Chosen(positions []int) []string {
	return g.words(g.Sentence(), positions)
}

// Lay lays the shown tile p next. When every tile is laid the sentence is
// checked: in order, the gate moves on a round (see Advance); out of
// order, the tiles are shuffled again, and after three misses the note
// gives the sentence.
func (g *Gate) Lay(p int) Laid {
	if g.Passed() || g.Typed() {
		return LaidNot
	}
	laid, note := g.lay(g.Sentence(), p, g.Rng)
	if note != "" {
		g.Note = note
	}
	if laid == LaidRight {
		g.Advance()
	}
	return laid
}

// Advance moves on a round: the next tiles laid out, or the typed round,
// or through the gate (Passed; the caller records it with PassGate).
func (g *Gate) Advance() {
	g.Round++
	g.Misses = 0
	if !g.Passed() && !g.Typed() {
		g.Shuffle()
	}
}

// TilesInstead turns the typed round into one more tile round, for when
// the grader can't be reached: a sentence not laid yet in this run, or
// any when every one has been.
func (g *Gate) TilesInstead() {
	if !g.Typed() {
		return
	}
	next := g.Rng.Intn(len(g.Sentences))
	for _, i := range g.Rng.Perm(len(g.Sentences)) {
		if !slices.Contains(g.Rounds, i) {
			next = i
			break
		}
	}
	g.Rounds = append(g.Rounds, next)
	g.Shuffle()
}

// Unused is what to say when a typed sentence doesn't use the gate's
// pattern by its simple rules; "" when it does, and may go to the grader.
func (g *Gate) Unused(sentence string) string {
	if g.Uses(sentence) {
		return ""
	}
	return fmt.Sprintf("That doesn't use %s yet. %s", g.Pattern, g.Explain)
}

// Task is the typed round's task, for the grader.
func (g *Gate) Task() string {
	return fmt.Sprintf("Write one Chinese sentence of your own using the grammar pattern %s (%s): %s", g.Pattern, g.Pinyin, g.Explain)
}

// Criteria is what the grader holds the typed sentence to.
func (g *Gate) Criteria() string {
	return fmt.Sprintf("A complete, grammatical sentence that uses %s correctly and naturally, at about HSK3-4; any topic. Score 0 if %s is missing or misused.", g.Pattern, g.Pattern)
}

// PassGate records this region's gate passed for the journey, and the gate
// run g (if any) as through. The lair opens (GatePassed) only once the
// pass is saved; when the save fails, g stays through and PassGate can be
// called again (Unsaved).
func (w *Walk) PassGate(g *Gate) error {
	id := w.Region.Region.ID
	if g != nil {
		g.Round = GateRounds
	}
	if err := w.Store.PassGrammarGate(id); err != nil {
		return err
	}
	if !slices.Contains(w.Gates, id) {
		w.Gates = append(w.Gates, id)
	}
	return nil
}

// Unsaved reports whether gate run g is through but its pass isn't saved
// for the journey yet: PassGate failed, and should be tried again.
func (w Walk) Unsaved(g *Gate) bool { return g != nil && g.Passed() && !w.GatePassed() }
