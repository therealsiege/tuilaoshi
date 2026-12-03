package mobile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
)

// The travel rescript at a kingdom's gate, the passport of its seals, and
// a town's stone.

type gateView struct {
	Officer         string   `json:"officer"`
	OfficerEnglish  string   `json:"officerEnglish"`
	Greeting        string   `json:"greeting"`
	GreetingEnglish string   `json:"greetingEnglish"`
	Answered        []string `json:"answered"` // the questions answered so far
	Number          int      `json:"number"`   // the question being asked, from 1
	Of              int      `json:"of"`
	Ask             string   `json:"ask,omitempty"`
	English         string   `json:"english,omitempty"` // after a miss
	Sample          string   `json:"sample,omitempty"`  // after a second miss
	Missed          bool     `json:"missed"`            // the last answer wasn't understood
	Stamped         bool     `json:"stamped"`
	Pay             int      `json:"pay,omitempty"`
}

func (v *visit) gateView(missed bool) gateView {
	g := v.gate
	out := gateView{Officer: g.Officer, OfficerEnglish: g.OfficerEnglish, Greeting: g.Greeting, GreetingEnglish: g.GreetingEnglish,
		Answered: []string{}, Number: v.gateQ + 1, Of: len(g.Questions), Missed: missed}
	for _, q := range g.Questions[:v.gateQ] {
		out.Answered = append(out.Answered, q.Ask)
	}
	if v.gateQ >= len(g.Questions) {
		out.Stamped, out.Number = true, len(g.Questions)
		return out
	}
	q := g.Questions[v.gateQ]
	out.Ask = q.Ask
	if v.misses > 0 {
		out.English = q.English
	}
	if v.misses > 1 {
		out.Sample = q.Sample()
	}
	return out
}

// OpenGate meets the officer at the town's gate when its kingdom hasn't
// stamped the rescript yet, as JSON: the greeting and the first of the
// four questions, each answered in Chinese.
func (c *Core) OpenGate(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	stamps, err := c.store.Stamps()
	if err != nil {
		return "", err
	}
	g, ok := town.GateOpen(t, stamps)
	if !ok {
		return "", fmt.Errorf("%s has no gate waiting for your papers", t.Name)
	}
	v.gate, v.gateQ, v.misses = &g, 0, 0
	return marshal(v.gateView(false))
}

// AnswerGate gives the officer an answer to the question asked, as JSON:
// the gate as it now stands. A miss shows the question's English, a
// second a sample answer; four answered stamps the rescript and pays.
func (c *Core) AnswerGate(id, answer string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.gate == nil || v.gateQ >= len(v.gate.Questions) {
		return "", fmt.Errorf("no officer is asking at %s's gate", t.Name)
	}
	if !v.gate.Questions[v.gateQ].Accepts(strings.TrimSpace(answer)) {
		v.misses++
		return marshal(v.gateView(true))
	}
	v.gateQ, v.misses = v.gateQ+1, 0
	out := v.gateView(false)
	if out.Stamped {
		if err := town.StampGate(c.store, *v.gate); err != nil {
			v.gateQ-- // the last answer can be given again
			return "", err
		}
		out.Pay = journey.StampPay
		v.gate = nil
	}
	return marshal(out)
}

type sealView struct {
	Town    string `json:"town"`
	Name    string `json:"name"`
	English string `json:"english"`
	Stage   int    `json:"stage"`
	Stamped bool   `json:"stamped"`
	Passed  bool   `json:"passed"`
}

// Passport is the travel rescript as JSON: every kingdom's seal in order
// along the road, stamped, passed without it, or ahead.
func (c *Core) Passport() (string, error) {
	stamps, err := c.store.Stamps()
	if err != nil {
		return "", err
	}
	cleared, err := c.store.ClearedStages()
	if err != nil {
		return "", err
	}
	out := []sealView{}
	for _, s := range town.Seals(stamps, len(cleared)) {
		out = append(out, sealView{s.Town.ID, s.Town.Name, s.Town.English, s.Town.Stage, s.Stamped, s.Passed})
	}
	return marshal(out)
}

type stoneView struct {
	Inscription string `json:"inscription"`
	Meaning     string `json:"meaning"`
	Clue        string `json:"clue"`
	Pinyin      string `json:"pinyin,omitempty"` // once asked for, or opened
	Hinted      bool   `json:"hinted"`
	Open        bool   `json:"open"`
	Idiom       string `json:"idiom,omitempty"` // once opened
	Reward      string `json:"reward,omitempty"`
}

// Stone is the town's stone as JSON: its inscription, the idiom's meaning
// and a clue, the pinyin when asked for (hint true asks; it then pays
// copper instead of an ingot), and the idiom once it stands open.
func (c *Core) Stone(id string, hint bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	v.hinted = v.hinted || hint
	out, err := c.stone(t, v)
	if err != nil {
		return "", err
	}
	return marshal(out)
}

// OpenStone tries the idiom typed on the town's stone, as JSON: the stone
// as it now stands, with the reward once opened.
func (c *Core) OpenStone(id, typed string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	out, err := c.stone(t, v)
	if err != nil {
		return "", err
	}
	if out.Open || !t.Stone.Opens(typed) {
		return marshal(out)
	}
	if err := town.OpenStone(c.store, t, v.hinted); err != nil {
		return "", err
	}
	out.Open, out.Idiom, out.Pinyin, out.Reward = true, t.Stone.Idiom, t.Stone.Pinyin, "a silver ingot (1 元宝)"
	if v.hinted {
		out.Reward = fmt.Sprintf("%d 铜钱", town.StoneHintPay)
	}
	return marshal(out)
}

// stone is the town's stone as it stands. The caller holds c.mu.
func (c *Core) stone(t journey.Town, v *visit) (stoneView, error) {
	if t.Stone == nil {
		return stoneView{}, fmt.Errorf("%s has no stone", t.Name)
	}
	stones, err := c.store.StonesOpened()
	if err != nil {
		return stoneView{}, err
	}
	s := t.Stone
	out := stoneView{Inscription: s.Inscription(), Meaning: s.Meaning, Clue: s.Clue, Hinted: v.hinted}
	if slices.Contains(stones, t.ID) {
		out.Open, out.Idiom = true, s.Idiom
	}
	if v.hinted || out.Open {
		out.Pinyin = s.Pinyin
	}
	return out, nil
}
