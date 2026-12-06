package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/road"
)

// The grammar gate (语法关) before a region's lair, by the Mac's rules
// (internal/road): five rounds of laying a sentence's word tiles in
// order. Signed in (SetGrading), the last round is a sentence of the
// learner's own, as on the Mac with Claude: GateWrite holds it to the
// pattern's simple rules and has Claude grade it through the game's
// server. When Claude can't be reached, GateTilesInstead makes that round
// one more of tiles. CheckSentence is the rules' half alone.

// gateRand seeds a gate's choice of sentences and its shuffles; tests fix it.
var gateRand = func() *rand.Rand { return rand.New(rand.NewSource(rand.Int63())) }

type gateExample struct {
	Chinese string `json:"chinese"`
	English string `json:"english"`
}

type gateTile struct {
	Word string `json:"word"`
	Laid bool   `json:"laid,omitempty"`
}

type roadGate struct {
	Region   string        `json:"region"`
	Pattern  string        `json:"pattern"`
	Pinyin   string        `json:"pinyin"`
	Explain  string        `json:"explain"`
	Examples []gateExample `json:"examples"`
	Round    int           `json:"round"`  // the round under way, from 0; rounds once passed
	Rounds   int           `json:"rounds"` // how many pass the gate
	Passed   bool          `json:"passed,omitempty"`
	Typed    bool          `json:"typed,omitempty"`    // this round is a sentence of the learner's own, graded by Claude
	Feedback string        `json:"feedback,omitempty"` // Claude's word on the typed sentence
	English  string        `json:"english,omitempty"`  // the tile round's sentence, in English
	Tiles    []gateTile    `json:"tiles"`              // in the order shown; lay them by position
	Built    string        `json:"built"`              // the tiles laid so far, in order
	Note     string        `json:"note,omitempty"`     // what came of the last try
	Laid     string        `json:"laid,omitempty"`     // the last tile laid: more, right or wrong
}

var laidWords = map[road.Laid]string{road.LaidMore: "more", road.LaidRight: "right", road.LaidWrong: "wrong"}

func (c *Core) toGate(laid road.Laid) *roadGate {
	g := c.gate
	if g == nil {
		return nil
	}
	out := &roadGate{Region: g.Region, Pattern: g.Pattern, Pinyin: g.Pinyin, Explain: g.Explain, Round: g.Round, Rounds: road.GateRounds,
		Passed: g.Passed(), Typed: g.Typed(), Note: g.Note, Feedback: g.Feedback, Laid: laidWords[laid], Examples: []gateExample{}, Tiles: []gateTile{}}
	for _, e := range g.Examples {
		out.Examples = append(out.Examples, gateExample{e.Chinese, e.English})
	}
	if out.Passed || out.Typed {
		return out
	}
	s := g.Sentence()
	out.English, out.Built = s.English, strings.Join(g.Chosen(g.Picked), "")
	for p, w := range g.Tiles {
		out.Tiles = append(out.Tiles, gateTile{s.Words[w], slices.Contains(g.Picked, p)})
	}
	return out
}

// SetGrading says whether Claude can grade: signed in, gates opened from
// now on end with the typed round. The app sets it before each step.
func (c *Core) SetGrading(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.graded = on
}

// openGate starts the region's gate, with the typed round when signed in.
// The caller holds c.mu.
func (c *Core) openGate() *roadGate {
	g, ok := road.OpenGate(c.walk.Region.Region.ID, c.graded, gateRand())
	if !ok {
		return nil
	}
	c.gate = &g
	return c.toGate(road.LaidNot)
}

// Gate is the grammar gate open, as JSON: its pattern, what it means and
// model sentences, the round under way with its tiles as shown, and what
// came of the last try.
func (c *Core) Gate() (string, error) {
	return c.onGate(func(*road.Gate) (road.Laid, error) { return road.LaidNot, nil })
}

// LayTile lays the shown tile at position p (from 0) next and returns the
// gate. When every tile is laid the sentence is checked: in order, the
// next round; out of order, the tiles are shuffled again. The fifth
// sentence laid passes the gate, for good. A pass that can't be saved is
// an error, and the next call on the gate (or walking on) tries again.
func (c *Core) LayTile(p int) (string, error) {
	return c.onGate(func(g *road.Gate) (road.Laid, error) {
		laid := g.Lay(p)
		if laid == road.LaidRight && g.Passed() {
			return laid, c.walk.PassGate(g)
		}
		return laid, nil
	})
}

// UndoTile takes back the last tile laid and returns the gate.
func (c *Core) UndoTile() (string, error) {
	return c.onGate(func(g *road.Gate) (road.Laid, error) {
		g.Undo()
		return road.LaidNot, nil
	})
}

func (c *Core) onGate(do func(*road.Gate) (road.Laid, error)) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gate == nil {
		return "", errors.New("no grammar gate is open")
	}
	if c.walk.Unsaved(c.gate) {
		// Through, but the pass wasn't saved: try again before anything else.
		if err := c.walk.PassGate(c.gate); err != nil {
			return "", err
		}
	}
	laid, err := do(c.gate)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(c.toGate(laid))
	return string(data), err
}

type sentenceCheck struct {
	Uses     bool   `json:"uses"`
	Note     string `json:"note,omitempty"` // why it doesn't use the pattern yet
	Task     string `json:"task"`           // for the grader
	Criteria string `json:"criteria"`
}

// CheckSentence holds a typed sentence to the open gate's pattern by its
// simple rules, as the Mac does before Claude grades it, and returns the
// task and criteria a grader would judge it by. It passes nothing; see
// GateWrite.
func (c *Core) CheckSentence(text string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gate == nil {
		return "", errors.New("no grammar gate is open")
	}
	note := c.gate.Unused(strings.TrimSpace(text))
	data, err := json.Marshal(sentenceCheck{note == "", note, c.gate.Task(), c.gate.Criteria()})
	return string(data), err
}

// GateWrite offers the typed round's sentence and returns the gate. One
// that doesn't use the pattern is refused before Claude is asked; Claude
// then grades it through the game's server with the Mac's task and
// criteria, and a passing sentence goes through the gate. When Claude
// can't be reached the note says why, and GateTilesInstead is the way on.
func (c *Core) GateWrite(server, token, text string) (string, error) {
	text = strings.TrimSpace(text)
	c.mu.Lock()
	g := c.gate
	switch {
	case g == nil:
		c.mu.Unlock()
		return "", errors.New("no grammar gate is open")
	case !g.Typed() || text == "":
		c.mu.Unlock()
		return c.Gate()
	}
	if note := g.Unused(text); note != "" {
		g.Note, g.Feedback = note, ""
		c.mu.Unlock()
		return c.Gate()
	}
	task, criteria := g.Task(), g.Criteria()
	c.mu.Unlock()

	score, feedback, err := 0, "", error(nil)
	cl, err := viaServer(server, token)
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		score, feedback, err = cl.GradeWriting(ctx, task, criteria, text)
		cancel()
	}
	return c.onGate(func(now *road.Gate) (road.Laid, error) {
		if now != g || !g.Typed() {
			return road.LaidNot, nil // this gate was left, or its round moved on, while Claude read
		}
		switch {
		case err != nil:
			g.Note, g.Feedback = "Claude can't read it now: "+plainly(err)+" Lay tiles instead to go on.", ""
		case score == 0:
			g.Note, g.Feedback = "Not yet: mend it and send it again.", feedback
		default:
			g.Note, g.Feedback = "对！好句子。 The guardian bows.", feedback // 对 shows it in jade
			g.Advance()
			return road.LaidRight, c.walk.PassGate(g)
		}
		return road.LaidNot, nil
	})
}

// GateTilesInstead makes the typed round one more of tiles, for when
// Claude can't grade it, and returns the gate.
func (c *Core) GateTilesInstead() (string, error) {
	return c.onGate(func(g *road.Gate) (road.Laid, error) {
		g.TilesInstead()
		g.Note, g.Feedback = "", ""
		return road.LaidNot, nil
	})
}

// StandAtLair stands a new pilgrim one step east of the first region's
// lair, its tribulations before it won and enough words known to fight
// it, with the gate unpassed: for the app's UI tests (-at-lair).
func (c *Core) StandAtLair() error {
	w, err := road.Load(c.store)
	if err != nil {
		return err
	}
	if err := c.ReachStage(w.Region.Region.To); err != nil {
		return err
	}
	if w, err = road.Load(c.store); err != nil {
		return err
	}
	lair := w.Region.Lair()
	w.Pos = journey.Point{X: lair.X + 1, Y: lair.Y}
	if w.Region.At(w.Pos) == journey.TileBlock {
		return fmt.Errorf("no road east of the lair at %v", lair)
	}
	defer c.forgetRoad()
	return w.Save()
}
