package fight

import (
	"errors"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/road"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
)

// A boss falls in two phases. First vocabulary: its words are written
// (rpg.ModeFor), until its HP is down to GrammarAt percent; it can't fall
// to them. Then grammar: the finishing blow is a sentence laid in order
// from its word tiles, with the grammar pattern guarding the boss's
// region (its grammar gate's). A sentence laid wrong lets the boss
// strike, and the tiles are shuffled again. A boss whose region has no
// gate falls to vocabulary alone.
const (
	PhaseVocabulary = "vocabulary"
	PhaseGrammar    = "grammar"
	// GrammarAt is the boss's HP, in percent of its most, at which the
	// grammar phase begins.
	GrammarAt = 30
)

// Phases are a boss's phases in order.
var Phases = []string{PhaseVocabulary, PhaseGrammar}

// regionOf is the ID of the region holding stage s, whose gate's
// pattern is a boss's finishing blow.
func regionOf(s *journey.Stage) string { return journey.Regions()[journey.RegionOf(s.Number)].ID }

// phased reports whether this fight is a boss's, in two phases.
func (r *Run) phased() bool {
	if !r.Boss() || r.For.Stage == nil {
		return false
	}
	_, ok := journey.GrammarGateFor(regionOf(r.For.Stage))
	return ok
}

// toGrammar begins the grammar phase once a boss is low enough, keeping
// it standing for the finishing blow.
func (r *Run) toGrammar() {
	b := r.Battle
	if r.Phase != PhaseVocabulary || b.Enemy.HP*100 > b.Enemy.MaxHP*GrammarAt {
		return
	}
	g, ok := road.OpenGate(regionOf(r.For.Stage), false, r.rng)
	if !ok {
		return
	}
	b.Enemy.HP = max(b.Enemy.HP, 1)
	r.Phase, r.Gate = PhaseGrammar, &g
}

// grammarQuestion is the grammar phase's sentence to lay, its tiles as
// shown.
func (r *Run) grammarQuestion() *rpg.CombatQuestion {
	g := r.Gate
	s := g.Sentence()
	q := &rpg.CombatQuestion{
		Prompt:   "The finishing blow: lay the sentence with " + g.Pattern + " (" + g.Pinyin + "): " + s.English,
		Category: "grammar",
		Chinese:  s.Text(),
		English:  s.English,
	}
	for _, w := range g.Tiles {
		q.Pieces = append(q.Pieces, s.Words[w])
	}
	return q
}

// Lay lays the shown tile at position p next in the grammar phase. Once
// every tile is laid the sentence is judged: in order, the finishing
// blow; out of order, the boss strikes.
func (r *Run) Lay(p int) error {
	if _, err := r.question(rpg.ModeTiles); err != nil {
		return err
	}
	switch r.Gate.Lay(p) {
	case road.LaidNot:
		return errors.New("no such tile to lay")
	case road.LaidRight:
		return r.grammarTurn(true)
	case road.LaidWrong:
		return r.grammarTurn(false)
	}
	return nil
}

// Undo takes back the last tile laid.
func (r *Run) Undo() error {
	if _, err := r.question(rpg.ModeTiles); err != nil {
		return err
	}
	r.Gate.Undo()
	return nil
}

// grammarTurn settles a sentence laid, or time running out on one.
func (r *Run) grammarTurn(right bool) error {
	q := r.Battle.Question
	correct, dmg := r.Battle.Finish(right)
	r.Last = &Turn{Correct: correct, Damage: dmg, Right: q.Chinese, Event: r.Gate.Note, Chinese: q.Chinese, English: q.English}
	r.next()
	return nil
}
