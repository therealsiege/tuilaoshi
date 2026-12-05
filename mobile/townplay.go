package mobile

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
)

// The notice board, alms, lantern riddles, the gate and the stone.

// quest finds a request on a town's board.
func quest(t journey.Town, questID string) (journey.SideQuest, error) {
	for _, q := range t.Quests {
		if q.ID == questID {
			return q, nil
		}
	}
	return journey.SideQuest{}, fmt.Errorf("no request %q in %s", questID, t.Name)
}

type questView struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Giver        string   `json:"giver"`
	GiverEnglish string   `json:"giverEnglish"`
	Text         string   `json:"text"`
	English      string   `json:"english,omitempty"` // a reading request's only once answered
	Question     string   `json:"question,omitempty"`
	Choices      []string `json:"choices,omitempty"`
	Target       string   `json:"target,omitempty"`
	TargetEN     string   `json:"targetEnglish,omitempty"`
	Pay          int      `json:"pay"`
	Status       string   `json:"status"`
	Beaten       int      `json:"beaten,omitempty"`
	Count        int      `json:"count,omitempty"`
	Closed       string   `json:"closed,omitempty"` // why it can't be opened today
}

// OpenQuest opens a request on the board as JSON: its notice, and for a
// reading request the question and its choices shuffled; the English of a
// reading request only comes with the answer. A request done or closed
// for today says why in "closed".
func (c *Core) OpenQuest(id, questID string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, _, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	q, err := quest(t, questID)
	if err != nil {
		return "", err
	}
	states, err := c.store.Quests(time.Now())
	if err != nil {
		return "", err
	}
	hunts, err := c.store.Hunts()
	if err != nil {
		return "", err
	}
	b := toQuest(q, states[q.ID], hunts)
	out := questView{ID: q.ID, Kind: b.Kind, Title: q.Title, Giver: q.Giver, GiverEnglish: q.GiverEnglish, Text: strings.TrimSpace(q.Text),
		Pay: b.Pay, Status: b.Status, Beaten: b.Beaten, Count: b.Count, Closed: town.Closed(q, states[q.ID])}
	switch {
	case q.Hunting():
		out.English, out.Target = q.English, q.Target
		if e := journey.EnemyLookup(q.Target); e != nil {
			out.TargetEN = e.English
		}
	case q.Writing():
		out.English = q.English
	default:
		out.Question = q.Question
		out.Choices, _ = town.Shuffle(q, rng())
	}
	return marshal(out)
}

// AnswerQuest answers a reading request with a choice, as JSON: correct,
// the right answer, the notice's English and the pay. Right pays once;
// wrong closes the request until tomorrow. A hunt or a writing request
// isn't answered this way and is refused.
func (c *Core) AnswerQuest(id, questID, choice string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, _, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	q, err := quest(t, questID)
	if err != nil {
		return "", err
	}
	if q.Hunting() || q.Writing() || len(q.Choices) == 0 {
		return "", fmt.Errorf("request %q isn't answered with a choice", questID)
	}
	if err := c.questOpen(q); err != nil {
		return "", err
	}
	right := choice == q.Choices[0]
	if err := town.Answer(c.store, q, right, time.Now()); err != nil {
		return "", err
	}
	pay := 0
	if right {
		pay = q.Pay(1)
	}
	return marshal(map[string]any{"correct": right, "right": q.Choices[0], "english": strings.TrimSpace(q.English), "pay": pay})
}

// questOpen is an error when a request is done or closed for today.
func (c *Core) questOpen(q journey.SideQuest) error {
	states, err := c.store.Quests(time.Now())
	if err != nil {
		return err
	}
	if note := town.Closed(q, states[q.ID]); note != "" {
		return fmt.Errorf("%s", note)
	}
	return nil
}

// WriteQuest sends what was written for a writing request to Claude
// through the game's server, as on the Mac, and returns JSON (score 0-2,
// feedback, pay). A passing answer pays once; a 0 can be edited and sent
// again.
func (c *Core) WriteQuest(server, token, id, questID, text string) (string, error) {
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	t, _, err := c.openTown(id)
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	q, err := quest(t, questID)
	if err != nil || !q.Writing() {
		return "", fmt.Errorf("%q is not a writing request: %v", questID, err)
	}
	if err := c.questOpen(q); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	score, feedback, err := town.Grade(ctx, cl.GradeWriting, q, strings.TrimSpace(text))
	if err != nil {
		return "", err
	}
	pay := 0
	if score > 0 {
		c.mu.Lock()
		defer c.mu.Unlock()
		if err := c.questOpen(q); err != nil { // another send was paid while this one was read
			return "", err
		}
		if err := town.PayWriting(c.store, q, score); err != nil {
			return "", err
		}
		pay = q.Pay(score)
	}
	return marshal(map[string]any{"score": score, "feedback": feedback, "pay": pay})
}

// HuntQuest accepts a hunt, or collects its pay once its soldiers are
// beaten on the road, and returns JSON (note).
func (c *Core) HuntQuest(id, questID string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, _, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	q, err := quest(t, questID)
	if err != nil || !q.Hunting() {
		return "", fmt.Errorf("%q is not a hunt: %v", questID, err)
	}
	if err := c.questOpen(q); err != nil {
		return "", err
	}
	note, err := town.Hunt(c.store, q)
	if err != nil {
		return "", err
	}
	return marshal(map[string]string{"note": note})
}

// OpenAlms meets a townsperson to ask for alms, as JSON (text, choices in
// the order to show them), or a note when alms were asked here today.
func (c *Core) OpenAlms(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	a, order, note, err := town.OpenAlms(c.store, t, time.Now(), rng())
	if err != nil {
		return "", err
	}
	if note != "" {
		return marshal(map[string]string{"note": note})
	}
	v.alms, v.almsOrder = &a, order
	choices := []string{}
	for _, j := range order {
		choices = append(choices, a.Choices[j])
	}
	return marshal(map[string]any{"text": a.Text, "choices": choices})
}

// AskAlms says the choice shown at n to the townsperson, as JSON: fitting,
// the fitting one's place, the English of the scene and of each choice in
// order, and their thanks when asked well.
func (c *Core) AskAlms(id string, n int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.alms == nil || n < 0 || n >= len(v.almsOrder) {
		return "", fmt.Errorf("no one is being asked for alms in %s", t.Name)
	}
	a, order := *v.alms, v.almsOrder
	fitting := order[n] == 0
	if err := town.AskAlms(c.store, t, time.Now(), fitting); err != nil {
		return "", err
	}
	v.alms = nil
	out := map[string]any{"fitting": fitting, "english": a.English}
	en := []string{}
	for i, j := range order {
		en = append(en, a.EnglishChoices[j])
		if j == 0 {
			out["right"] = i
		}
	}
	out["choicesEnglish"] = en
	if fitting {
		out["thanks"], out["thanksEnglish"], out["food"] = a.Thanks, a.ThanksEnglish, journey.AlmsFood
	}
	return marshal(out)
}

type riddleView struct {
	Note      string `json:"note,omitempty"` // today's are all read
	Riddle    string `json:"riddle,omitempty"`
	Feast     bool   `json:"feast"`
	TriesLeft int    `json:"triesLeft"`
	Pay       int    `json:"pay"`
	Over      bool   `json:"over"`
	Solved    bool   `json:"solved"`
	Answer    string `json:"answer,omitempty"` // once over
	Pinyin    string `json:"pinyin,omitempty"`
	English   string `json:"english,omitempty"`
	Explain   string `json:"explain,omitempty"`
}

// OpenRiddle hangs the town's next lantern riddle today, as JSON, or a
// note when today's are all read.
func (c *Core) OpenRiddle(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	now := time.Now()
	r, note, err := town.NextRiddle(c.store, t, now)
	if err != nil {
		return "", err
	}
	if note != "" {
		return marshal(riddleView{Note: note})
	}
	misses, err := c.store.RiddleMisses(t.ID, now)
	if err != nil {
		return "", err
	}
	v.riddle, v.tries = &r, misses
	if misses >= journey.RiddleTries { // its last miss was saved, its end wasn't
		return c.endRiddle(t, v, now, false)
	}
	return marshal(riddleView{Riddle: r.Riddle, Feast: town.Feast(now), TriesLeft: journey.RiddleTries - misses, Pay: town.RiddlePay(now)})
}

// GuessRiddle guesses the open riddle's character, as JSON: solved and
// paid, or tries left, and the answer explained once it is over.
func (c *Core) GuessRiddle(id, guess string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.riddle == nil {
		return "", fmt.Errorf("no lantern riddle is open in %s", t.Name)
	}
	now, r := time.Now(), *v.riddle
	if r.Solves(guess) {
		return c.endRiddle(t, v, now, true)
	}
	misses, err := c.store.MissRiddle(t.ID, now)
	if err != nil {
		return "", err
	}
	v.tries = misses
	if misses >= journey.RiddleTries {
		return c.endRiddle(t, v, now, false)
	}
	return marshal(riddleView{Riddle: r.Riddle, Feast: town.Feast(now), Pay: town.RiddlePay(now), TriesLeft: journey.RiddleTries - misses})
}

// endRiddle finishes the open riddle, solved and paid or given up, and
// shows its answer explained.
func (c *Core) endRiddle(t journey.Town, v *visit, now time.Time, solved bool) (string, error) {
	solved, err := town.FinishRiddle(c.store, t, now, solved)
	if err != nil {
		return "", err
	}
	r := *v.riddle
	v.riddle = nil
	return marshal(riddleView{
		Riddle: r.Riddle, Feast: town.Feast(now), Pay: town.RiddlePay(now), TriesLeft: max(journey.RiddleTries-v.tries, 0),
		Over: true, Solved: solved, Answer: r.Answer, Pinyin: r.Pinyin, English: r.English, Explain: r.Explain,
	})
}
