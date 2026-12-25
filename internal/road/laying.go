package road

import (
	"math/rand"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// Laying is a sentence being laid from its word tiles.
type Laying struct {
	Tiles  []int // the sentence's words in the order shown
	Picked []int // the shown tiles laid so far, in order
	Misses int   // wrong orders of this sentence
}

// Laid is what laying a tile came to.
type Laid int

const (
	LaidNot   Laid = iota // no such tile, or laid already
	LaidMore              // laid, with more to lay
	LaidRight             // the sentence is laid in order
	LaidWrong             // all laid but out of order: shuffled again
)

// shuffle lays s's tiles out afresh, never in the right order.
func (l *Laying) shuffle(s journey.TileSentence, rng *rand.Rand) {
	l.Picked = nil
	for {
		l.Tiles = rng.Perm(len(s.Words))
		if len(s.Words) < 2 || !s.Fits(l.shown(s)) {
			return
		}
	}
}

// shown is s's words in the order their tiles show.
func (l *Laying) shown(s journey.TileSentence) []string {
	words := make([]string, len(l.Tiles))
	for p, w := range l.Tiles {
		words[p] = s.Words[w]
	}
	return words
}

// words is s's words on the shown tiles at positions, in that order.
func (l *Laying) words(s journey.TileSentence, positions []int) []string {
	words := make([]string, len(positions))
	for i, p := range positions {
		words[i] = s.Words[l.Tiles[p]]
	}
	return words
}

// lay lays the shown tile p next. When every tile is laid the sentence is
// checked, and the note says how it went; out of order, the tiles are
// shuffled again, and after three misses the note gives the sentence.
func (l *Laying) lay(s journey.TileSentence, p int, rng *rand.Rand) (Laid, string) {
	if p < 0 || p >= len(l.Tiles) || slices.Contains(l.Picked, p) {
		return LaidNot, ""
	}
	l.Picked = append(l.Picked, p)
	if len(l.Picked) < len(l.Tiles) {
		return LaidMore, ""
	}
	if words := l.words(s, l.Picked); s.Fits(words) {
		return LaidRight, "对！" + strings.Join(words, "") + " " + s.English
	}
	l.Misses++
	note := "不对. The tiles are shuffled again: try once more."
	if l.Misses >= 3 {
		note += " It reads: " + s.Text()
	}
	l.shuffle(s, rng)
	return LaidWrong, note
}

// Undo takes back the last tile laid.
func (l *Laying) Undo() {
	if len(l.Picked) > 0 {
		l.Picked = l.Picked[:len(l.Picked)-1]
	}
}

// Line is a chapter's line of the scribe's record being written: one
// sentence, laid from tiles once the chapter is won.
type Line struct {
	Laying
	Chapter *journey.Chapter
	Note    string // what came of the last try
	Written bool   // laid in order; the caller saves it (wiki.Store.WriteRecord)
	rng     *rand.Rand
}

// OpenLine starts the line of ch.
func OpenLine(ch *journey.Chapter, rng *rand.Rand) *Line {
	l := &Line{Chapter: ch, rng: rng}
	l.shuffle(ch.Record, rng)
	return l
}

// Words is the words of the shown tiles.
func (l *Line) Words() []string { return l.shown(l.Chapter.Record) }

// Built is the line as laid so far.
func (l *Line) Built() string { return strings.Join(l.words(l.Chapter.Record, l.Picked), "") }

// Lay lays the shown tile p next (see Laying.lay).
func (l *Line) Lay(p int) Laid {
	if l.Written {
		return LaidNot
	}
	laid, note := l.lay(l.Chapter.Record, p, l.rng)
	if note != "" {
		l.Note = note
	}
	l.Written = laid == LaidRight
	return laid
}
