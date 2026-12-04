package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/assess"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/remote"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The mock test (模拟考) on the phone, by the Mac's rules (assess.Sitting):
// a timed HSK4 or HSK5 paper made from the wiki. The app speaks listening
// items with the phone's voice, and listening is left out when voices are
// off. The written sentence is set only when the app can reach Claude
// through the game's server; if Claude can't be reached when it is sent,
// it is left out of the marks rather than held against the learner.

// mockRand seeds a paper; tests fix it.
var mockRand = func() *rand.Rand { return rand.New(rand.NewSource(time.Now().UnixNano())) }

// gradeTimeout bounds how long the server may take over the sentence.
const gradeTimeout = 45 * time.Second

// pastShown is how many past sittings are listed.
const pastShown = 5

var errNoMock = errors.New("no mock test is being sat")

var kindNames = map[assess.ItemKind]string{assess.HeardWord: "heardWord", assess.HeardMeaning: "heardMeaning",
	assess.Gap: "gap", assess.Passage: "passage", assess.Tiles: "tiles", assess.Compose: "compose"}

type mockItem struct {
	Kind     string   `json:"kind"`
	Audio    string   `json:"audio,omitempty"` // to speak; shown only once answered
	Text     string   `json:"text,omitempty"`
	Tokens   []token  `json:"tokens,omitempty"` // Text in glossed words
	Prompt   string   `json:"prompt"`
	Choices  []string `json:"choices,omitempty"`
	Pinyin   []string `json:"choicePinyin,omitempty"` // a Chinese choice's pinyin
	Tiles    []string `json:"tiles,omitempty"`
	TilesPy  []string `json:"tilePinyin,omitempty"`
	Placed   []int    `json:"placed"`
	Sentence string   `json:"sentence,omitempty"` // the tiles placed so far
}

type mockSection struct {
	Name    string `json:"name"`
	Score   int    `json:"score"`
	Skipped bool   `json:"skipped,omitempty"`
	Why     string `json:"why,omitempty"`
}

type pastSitting struct {
	Date     string        `json:"date"`
	Level    int           `json:"level"`
	Total    int           `json:"total"`
	Max      int           `json:"max"`
	Passed   bool          `json:"passed"`
	Sections []mockSection `json:"sections"`
}

type mockOut struct {
	Sitting  bool          `json:"sitting"` // a paper is being sat
	Level    int           `json:"level,omitempty"`
	Section  string        `json:"section,omitempty"`
	Number   int           `json:"number,omitempty"` // the item, from 1
	Of       int           `json:"of,omitempty"`
	Seconds  int           `json:"secondsLeft,omitempty"`
	Item     *mockItem     `json:"item,omitempty"`
	Last     string        `json:"last,omitempty"`
	Early    bool          `json:"early,omitempty"`
	Done     bool          `json:"done,omitempty"`
	Sections []mockSection `json:"sections,omitempty"`
	Total    int           `json:"total,omitempty"`
	Most     int           `json:"most,omitempty"`
	PassAt   int           `json:"passMark,omitempty"`
	Passed   bool          `json:"passed,omitempty"`
	Verdict  string        `json:"verdict,omitempty"`
	Past     []pastSitting `json:"past"`
	SaveErr  string        `json:"saveError,omitempty"`
}

// MockTest is the mock test as JSON: the past sittings and, while one is
// sat, the item being answered and the section's time left, or the marks.
func (c *Core) MockTest() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.mockJSON(c.saveMocks())
}

// StartMock builds an HSK4 or HSK5 paper and starts its first section.
// audible says the app can speak the listening items; graded that it can
// reach Claude through the game's server for the written sentence.
func (c *Core) StartMock(level int, audible, graded bool) (string, error) {
	if level != 4 && level != 5 {
		return "", fmt.Errorf("a mock test is HSK4 or HSK5, not %d", level)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	pages, err := c.store.ListPages()
	if err != nil {
		return "", err
	}
	cards, err := c.store.DrillableCards()
	if err != nil {
		return "", err
	}
	c.tests.finished = false
	c.tests.sitting = assess.NewSitting(assess.BuildMock(level, pages, cards, mockRand()), graded, audible, time.Now())
	return c.mockAfter()
}

// MockChoose answers a multiple-choice item with choice i.
func (c *Core) MockChoose(i int) (string, error) {
	return c.mockDo(func(s *assess.Sitting, now time.Time) {
		if i >= 0 && i < len(s.Current().Choices) {
			s.Choose(i, now)
		}
	}, assess.HeardWord, assess.HeardMeaning, assess.Gap, assess.Passage)
}

// MockPlace puts tile i next in the sentence; the last tile judges it.
func (c *Core) MockPlace(i int) (string, error) {
	return c.mockDo(func(s *assess.Sitting, now time.Time) { s.Place(i, now) }, assess.Tiles)
}

// MockUndo takes the last tile placed back.
func (c *Core) MockUndo() (string, error) {
	return c.mockDo(func(s *assess.Sitting, _ time.Time) { s.Undo() }, assess.Tiles)
}

// MockTick ends the section once its time is up; the app calls it as the
// clock runs.
func (c *Core) MockTick() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.tests.sitting
	if s == nil || s.Done {
		return c.mockJSON(nil)
	}
	s.Tick(time.Now())
	return c.mockAfter()
}

// LeaveMock stops the paper; one stopped before the end saves nothing.
func (c *Core) LeaveMock() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tests.sitting = nil
}

// GradeMock sends the written sentence to Claude through the game's
// server and scores its grade. When the server or Claude can't be reached
// the sentence is left out of the marks, and last says so plainly.
func (c *Core) GradeMock(server, token, answer string) (string, error) {
	c.mu.Lock()
	s := c.tests.sitting
	if s == nil || s.Done || s.Current().Kind != assess.Compose {
		c.mu.Unlock()
		return "", errNoMock
	}
	it, section, item := s.Current(), s.Section, s.Item
	c.mu.Unlock()

	score, feedback, err := 0, "", error(nil)
	if server == "" || token == "" {
		err = errors.New("the phone isn't signed in to the game's server, so Claude can't grade it; it isn't counted")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), gradeTimeout)
		system, prompt := claude.WritingPrompt(it.Prompt, assess.ComposeCriteria(it), answer)
		var reply string
		reply, err = remote.Client{Base: server, Token: token}.Ask(ctx, system, prompt, claude.WritingMaxTokens)
		cancel()
		if err == nil {
			score, feedback, err = claude.ParseWritingGrade(reply)
		}
		if err != nil {
			err = fmt.Errorf("no grade came from Claude through the game's server, so it isn't counted (%v)", err)
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tests.sitting != s || s.Done || s.Section != section || s.Item != item {
		return c.mockJSON(nil) // time ran out while it was graded
	}
	s.Graded(score, feedback, err, time.Now())
	return c.mockAfter()
}

// mockDo applies an answer to an item of one of kinds.
func (c *Core) mockDo(do func(*assess.Sitting, time.Time), kinds ...assess.ItemKind) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.tests.sitting
	if s == nil || s.Done {
		return "", errNoMock
	}
	kind := s.Current().Kind
	for _, k := range kinds {
		if k == kind {
			do(s, time.Now())
			return c.mockAfter()
		}
	}
	return "", fmt.Errorf("the item is a %s question", kindNames[kind])
}

// mockAfter saves a sitting the moment it ends, then reports it.
func (c *Core) mockAfter() (string, error) {
	s := c.tests.sitting
	if s.Done && !c.tests.finished {
		c.tests.finished = true
		estimate := 0
		if ch := c.tests.check; ch != nil && ch.Done() {
			estimate = assess.Estimate(ch.Results)
		}
		if estimate == assess.NoEstimate {
			estimate = assess.SavedEstimate(c.store)
		}
		if rec, ok := s.Finish(estimate, time.Now()); ok {
			c.tests.unsaved = append(c.tests.unsaved, rec)
		}
	}
	return c.mockJSON(c.saveMocks())
}

// saveMocks saves the finished sittings not saved yet; one that can't be
// is kept, for MockTest to try again.
func (c *Core) saveMocks() error {
	for len(c.tests.unsaved) > 0 {
		if err := saveMock(c.store, c.tests.unsaved[0]); err != nil {
			return err
		}
		c.tests.unsaved = c.tests.unsaved[1:]
	}
	return nil
}

// saveMock is a variable so that a test can make it fail.
var saveMock = (*wiki.Store).SaveMockSitting

func (c *Core) mockJSON(saveErr error) (string, error) {
	past, err := c.store.MockSittings()
	if err != nil {
		return "", err
	}
	out := mockOut{Past: []pastSitting{}, Early: c.early()}
	for i := len(past) - 1; i >= 0 && i >= len(past)-pastShown; i-- {
		out.Past = append(out.Past, toPast(past[i]))
	}
	if saveErr != nil {
		out.SaveErr = saveErr.Error()
	}
	s := c.tests.sitting
	if s == nil {
		data, err := json.Marshal(out)
		return string(data), err
	}
	out.Sitting, out.Level, out.Last = true, s.Test.Level, s.Last
	if s.Done {
		out.Done, out.Total, out.Most, out.Passed = true, s.Total, s.Most, s.Passed
		out.PassAt = (s.Most*assess.MockPassPercent + 99) / 100
		if s.Most > 0 {
			out.Verdict = assess.Verdict(s.Test.Level, s.Passed, s.Estimate)
		}
		for sec, sc := range s.Scores {
			out.Sections = append(out.Sections, mockSection{assess.SectionNames[sec], sc.Score(), sc.Skipped, s.Why[sec]})
		}
	} else {
		it := s.Current()
		out.Section, out.Number, out.Of = assess.SectionNames[s.Section], s.Item+1, len(s.Items[s.Section])
		out.Seconds = max(int((time.Until(s.Deadline)+time.Second-1)/time.Second), 0)
		mi, err := c.mockItem(it, s.Placed)
		if err != nil {
			return "", err
		}
		out.Item = mi
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func (c *Core) mockItem(it assess.Item, placed []int) (*mockItem, error) {
	g, err := c.glosser(nil, pinyin.NewDict())
	if err != nil {
		return nil, err
	}
	mi := &mockItem{Kind: kindNames[it.Kind], Audio: it.Audio, Text: it.Text, Prompt: it.Prompt, Choices: it.Choices,
		Tiles: it.Tiles, Placed: append([]int{}, placed...)}
	if it.Text != "" {
		mi.Tokens = g(it.Text, "")
	}
	if it.Kind == assess.HeardWord || it.Kind == assess.Gap {
		for _, ch := range it.Choices {
			mi.Pinyin = append(mi.Pinyin, pinyinOf(g, ch))
		}
	}
	for _, t := range it.Tiles {
		mi.TilesPy = append(mi.TilesPy, pinyinOf(g, t))
	}
	for _, p := range placed {
		mi.Sentence += it.Tiles[p]
	}
	return mi, nil
}

func toPast(s wiki.MockSitting) pastSitting {
	p := pastSitting{Date: s.Date, Level: s.Level, Total: s.Total, Max: s.Max, Passed: s.Passed, Sections: []mockSection{}}
	for _, sec := range s.Sections {
		p.Sections = append(p.Sections, mockSection{Name: sec.Name, Score: sec.Score, Skipped: sec.Skipped})
	}
	return p
}
