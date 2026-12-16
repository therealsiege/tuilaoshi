package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/assess"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The level check (测) on the phone, by the Mac's rules (assess.Check):
// each skill climbs from HSK3 a meaning question at a time, and the
// results replace the assessment table in overview.md. The mock test is in
// mock.go.

// checks are the level check and mock test being taken.
type checks struct {
	check    *assess.Check
	marked   int // known words marked after the check; -1 before
	saveErr  error
	sitting  *assess.Sitting
	finished bool // the sitting has been totalled

	unsaved []wiki.MockSitting // finished sittings not saved yet
}

var errNoCheck = errors.New("no level check is being taken")

type checkSkill struct {
	Name   string `json:"name"`
	Levels string `json:"levels,omitempty"` // HSK3–5; empty when there are too few cards
}

type checkResult struct {
	Skill string `json:"skill"`
	Label string `json:"label"`
	Right int    `json:"right"`
	Asked int    `json:"asked"`
}

type checkOut struct {
	Skills   []checkSkill `json:"skills"`
	PassMark int          `json:"passMark"`
	PerLevel int          `json:"perLevel"`
	Early    bool         `json:"early,omitempty"` // shown pinyin from the start

	// While asking.
	Skill    int      `json:"skill"`
	Level    int      `json:"level,omitempty"`
	Chinese  string   `json:"chinese,omitempty"`
	Pinyin   string   `json:"pinyin,omitempty"`
	Prompt   string   `json:"prompt,omitempty"`
	Choices  []string `json:"choices,omitempty"`
	Last     string   `json:"last,omitempty"`
	Finished bool     `json:"finished,omitempty"`

	// Once done.
	Results   []checkResult `json:"results,omitempty"`
	SaveError string        `json:"saveError,omitempty"`
	Known     int           `json:"known,omitempty"` // words that may be marked known
	Marked    int           `json:"marked"`          // marked known; -1 before
	Estimate  int           `json:"estimate,omitempty"`
}

// LevelCheck is the level check as JSON: the skills it measures and, once
// started, the question being asked or the results.
func (c *Core) LevelCheck() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.checkJSON()
}

// StartCheck begins a fresh level check and returns its first question.
// A finished check whose save failed is saved first; while it still can't
// be, its results stay and the error says why.
func (c *Core) StartCheck() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ch := c.tests.check; ch != nil && ch.Done() && c.tests.saveErr != nil {
		if c.saveCheck(); c.tests.saveErr != nil {
			return "", fmt.Errorf("the last check's results aren't saved yet: %w", c.tests.saveErr)
		}
	}
	skills, err := assess.LoadSkills(c.store)
	if err != nil {
		return "", err
	}
	c.tests.check, c.tests.marked, c.tests.saveErr = assess.NewCheck(skills, nil), -1, nil
	c.saveCheck()
	return c.checkJSON()
}

// CheckAnswer answers the question with choice i and returns the next, or
// the results, saved to overview.md, after the last.
func (c *Core) CheckAnswer(i int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tests.check == nil || c.tests.check.Done() {
		return "", errNoCheck
	}
	if i < 0 || i >= len(c.tests.check.Question.Choices) {
		return "", fmt.Errorf("no choice %d", i)
	}
	c.tests.check.Answer(i)
	c.saveCheck()
	return c.checkJSON()
}

// SaveCheckAgain saves a finished check whose save failed and returns the
// results again, with why when it still can't be saved.
func (c *Core) SaveCheckAgain() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ch := c.tests.check; ch == nil || !ch.Done() {
		return "", errNoCheck
	}
	if c.tests.saveErr != nil {
		c.saveCheck()
	}
	return c.checkJSON()
}

// MarkKnown marks the characters and words at or below the levels found
// as known: they leave today's reviews and come back over two months.
func (c *Core) MarkKnown() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := c.tests.check
	if ch == nil || !ch.Done() || c.tests.marked >= 0 {
		return "", errNoCheck
	}
	n, err := c.store.MarkKnown(ch.Known(), time.Now())
	if err != nil {
		return "", err
	}
	c.tests.marked = n
	return c.checkJSON()
}

// LeaveCheck ends the level check; one stopped before the end saves nothing.
func (c *Core) LeaveCheck() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tests.check = nil
}

// saveCheck saves a check the moment it is done.
func (c *Core) saveCheck() {
	if ch := c.tests.check; ch != nil && ch.Done() {
		c.tests.saveErr = ch.Save(c.store, time.Now())
	}
}

func (c *Core) checkJSON() (string, error) {
	out := checkOut{PassMark: assess.PassMark, PerLevel: assess.PerLevel, Early: c.early(), Marked: c.tests.marked}
	ch := c.tests.check
	var skills []assess.Skill
	if ch != nil {
		skills = ch.Skills
	} else {
		var err error
		if skills, err = assess.LoadSkills(c.store); err != nil {
			return "", err
		}
		out.Marked = -1
	}
	for _, s := range skills {
		cs := checkSkill{Name: s.Name}
		if l := s.Levels(); len(l) > 0 {
			cs.Levels = fmt.Sprintf("HSK%d–%d", l[0], l[len(l)-1])
		}
		out.Skills = append(out.Skills, cs)
	}
	switch {
	case ch == nil:
	case !ch.Done():
		q := ch.Question
		out.Skill, out.Level, out.Chinese, out.Pinyin, out.Prompt, out.Choices, out.Last =
			ch.Skill, ch.Stairs[ch.Skill].Level(), q.Chinese, q.Pinyin, q.Prompt, q.Choices, ch.Last
	default:
		out.Finished, out.Last, out.Known, out.Estimate = true, ch.Last, len(ch.Known()), assess.Estimate(ch.Results)
		for _, r := range ch.Results {
			out.Results = append(out.Results, checkResult{r.Skill, r.Label(), r.Right, r.Asked})
		}
		if c.tests.saveErr != nil {
			out.SaveError = c.tests.saveErr.Error()
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}
