package assess

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The level check's results go to this section of this page.
const (
	OverviewPage    = "overview.md"
	OverviewSection = "Current Level Assessment"
	// questionTries limits how many cards are tried to build one question.
	questionTries = 20
)

// Check is a level check in progress, shared by the Mac's Assess screen
// and the phone's: each skill climbs its staircase one meaning question at
// a time, and the results are saved after the last.
type Check struct {
	Skills   []Skill
	Stairs   []*Staircase
	Skill    int // index of the skill being assessed
	Question *rpg.CombatQuestion
	Last     string // "✓" or "✗ …" for the previous answer
	Results  []Result
	rng      *rand.Rand
	asked    map[string]bool // words asked in this check, of any skill
}

// LoadSkills reads the skills to assess from the wiki.
func LoadSkills(store *wiki.Store) ([]Skill, error) {
	pages, pagesErr := store.ListPages()
	cards, cardsErr := store.DrillableCards()
	return Skills(pages, cards, wiki.ReadingVocab), errors.Join(pagesErr, cardsErr)
}

// NewCheck starts a level check over skills and asks its first question;
// rng nil draws from the global source.
func NewCheck(skills []Skill, rng *rand.Rand) *Check {
	c := &Check{Skills: skills, Stairs: make([]*Staircase, len(skills)), rng: rng}
	for i, s := range skills {
		c.Stairs[i] = NewStaircase(s.Levels())
	}
	c.advance()
	return c
}

// Done reports whether every skill has been placed.
func (c *Check) Done() bool { return c.Question == nil }

// advance asks the next question, moving through skills as each finishes,
// and summarizes the results after the last.
func (c *Check) advance() {
	for c.Skill < len(c.Skills) {
		st := c.Stairs[c.Skill]
		if !st.Done() {
			if q := c.ask(c.Skills[c.Skill], st.Level()); q != nil {
				c.Question = q
				return
			}
			st.Record(false) // a level with no askable question can't be passed
			continue
		}
		c.Skill++
	}
	c.Question, c.Results = nil, nil
	for i, s := range c.Skills {
		c.Results = append(c.Results, FromStaircase(s, c.Stairs[i]))
	}
}

func (c *Check) intn(n int) int {
	if c.rng != nil {
		return c.rng.Intn(n)
	}
	return rand.Intn(n)
}

// ask builds a meaning question from a random card at level, of a word not
// asked yet while there is one: a wrong answer has just been shown.
func (c *Check) ask(skill Skill, level int) *rpg.CombatQuestion {
	cards, pool := skill.ByLevel[level], skill.Pool()
	fresh := make([]model.Card, 0, len(cards))
	for _, card := range cards {
		if !c.asked[card.Chinese] {
			fresh = append(fresh, card)
		}
	}
	if q := c.askOf(fresh, pool); q != nil {
		return q
	}
	return c.askOf(cards, pool) // nothing new can be asked: ask again
}

// askOf asks one of cards at random, and notes its word as asked.
func (c *Check) askOf(cards, pool []model.Card) *rpg.CombatQuestion {
	for i := 0; i < questionTries && len(cards) > 0; i++ {
		card := cards[c.intn(len(cards))]
		if q := rpg.MeaningQuestion(card, pool); q != nil && len(q.Choices) > 1 {
			if c.asked == nil {
				c.asked = map[string]bool{}
			}
			c.asked[card.Chinese] = true
			return q
		}
	}
	return nil
}

// Answer scores choice i of the question and asks the next; it reports
// whether the answer was right.
func (c *Check) Answer(i int) bool {
	q := c.Question
	if q == nil {
		return false
	}
	correct := i == q.Correct
	c.Stairs[c.Skill].Record(correct)
	c.Last = "✓"
	if !correct {
		c.Last = fmt.Sprintf("✗ %s means %s", q.Chinese, q.CorrectAnswer())
	}
	c.advance()
	return correct
}

// Save writes a finished check's results to the assessment table in
// overview.md and then records that the check was taken: results that
// couldn't be written leave it untaken, so it's still suggested.
func (c *Check) Save(store *wiki.Store, now time.Time) error {
	date := now.Format("2006-01-02")
	if err := store.UpdateSection(OverviewPage, OverviewSection, func(old string) string {
		return UpdateSection(old, c.Results, date)
	}); err != nil {
		return err
	}
	return store.MarkAssessed(now)
}

// Known are the character and vocabulary cards at or below the level each
// of those two skills was found at, which the learner may mark known.
func (c *Check) Known() []model.Card {
	var known []model.Card
	for i, s := range c.Skills {
		if i >= len(c.Results) || (s.Name != "Character recognition" && s.Name != "Vocabulary (passive)") {
			continue
		}
		for level, cards := range s.ByLevel {
			if level <= c.Results[i].Level {
				known = append(known, cards...)
			}
		}
	}
	return known
}

// SavedEstimate is the level check's estimate as saved in overview.md, for
// a mock test sat on a later day; NoEstimate with none.
func SavedEstimate(store *wiki.Store) int {
	p, err := store.ReadPage(OverviewPage)
	if err != nil {
		return NoEstimate
	}
	return EstimateFromSection(PageSection(p.Body, OverviewSection))
}
