package mobile

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

// The White Bone Demon's tribulation and the fights at camp, by the Mac's
// rules (internal/fight). StartStage on her stage starts her three
// disguises in place of a battle: BaiguChoose answers the one faced and
// BaiguNext goes on, to her next disguise, the same one told again after
// a wrong unmasking, or the win. The old man's round, which the Mac has
// Claude grade, is answered here by choosing a sentence, as on a Mac
// without a key. StartInnerDemon and StartNightmare start the camp fights
// CampFights reports.

// earlyLevel is the highest level still shown a passage's pinyin from the
// start; later learners ask for it.
const earlyLevel = 10

var baiguPhases = map[fight.BaiguPhase]string{
	fight.BaiguAsk: "ask", fight.BaiguGrading: "ask", fight.BaiguRight: "right", fight.BaiguWrong: "wrong", fight.BaiguWon: "won",
}

type baiguDisguise struct {
	Name    string `json:"name"`
	English string `json:"english"`
	Skill   string `json:"skill"` // reading, listening or writing
	Seen    bool   `json:"seen,omitempty"`
}

type baiguChoice struct {
	Chinese string `json:"chinese"`
	English string `json:"english"`
	Right   bool   `json:"right,omitempty"`  // once answered
	Picked  bool   `json:"picked,omitempty"` // once answered
}

type baiguView struct {
	Disguises       []baiguDisguise `json:"disguises"`
	Now             int             `json:"now"`   // the disguise faced, from 0
	Phase           string          `json:"phase"` // ask, right, wrong or won
	Skill           string          `json:"skill"`
	Text            string          `json:"text"`   // the passage, read or heard
	Tokens          []token         `json:"tokens"` // the passage in words, glossed
	English         string          `json:"english,omitempty"`
	Question        string          `json:"question"`
	QuestionEnglish string          `json:"questionEnglish"`
	Choices         []baiguChoice   `json:"choices"` // as shown
	Early           bool            `json:"early,omitempty"`
	Angry           string          `json:"angry,omitempty"` // the master, after a wrong unmasking
	AngryEnglish    string          `json:"angryEnglish,omitempty"`
	Morale          int             `json:"morale,omitempty"` // the party's morale lost for it
	Won             string          `json:"won,omitempty"`
	WonEnglish      string          `json:"wonEnglish,omitempty"`
	Misses          int             `json:"misses"`
}

// BaiguChoose answers the disguise faced with the choice shown at i (from 0).
func (c *Core) BaiguChoose(i int) (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.BaiguChoose(i) })
}

// BaiguNext goes on once a disguise is answered.
func (c *Core) BaiguNext() (string, error) {
	return c.onBattle(func(r *fight.Run) error { return r.BaiguNext() })
}

// toBaigu is the disguises as the phone shows them. Choices' English and
// the passage's show once answered, or from the start for early learners
// (the passage's English only once answered).
func (c *Core) toBaigu(bg *fight.Baigu) *baiguView {
	d, r := bg.Round()
	answered := bg.Phase == fight.BaiguRight || bg.Phase == fight.BaiguWrong || bg.Phase == fight.BaiguWon
	out := &baiguView{Now: bg.Disguise, Phase: baiguPhases[bg.Phase], Skill: d.Skill, Text: r.Text, Tokens: []token{{Text: r.Text}},
		Question: r.Question, QuestionEnglish: r.QuestionEnglish, Early: c.early(), Misses: bg.Misses}
	for i, x := range bg.Trial.Disguises {
		out.Disguises = append(out.Disguises, baiguDisguise{x.Name, x.English, x.Skill, bg.Seen(i)})
	}
	if g, err := c.glosser(journey.StoryGlossary(), nil); err == nil {
		out.Tokens = g.split(r.Text, "")
	}
	for _, j := range bg.Order {
		ch := baiguChoice{Chinese: r.Choices[j]}
		if answered || out.Early {
			ch.English = r.EnglishChoices[j]
		}
		if answered {
			ch.Right, ch.Picked = j == 0, j == bg.Picked
		}
		out.Choices = append(out.Choices, ch)
	}
	if answered {
		out.English = r.English
	}
	switch bg.Phase {
	case fight.BaiguWrong:
		out.Angry, out.AngryEnglish, out.Morale = bg.Trial.Angry, bg.Trial.AngryEnglish, journey.BaiguMorale
	case fight.BaiguWon:
		out.Won, out.WonEnglish = bg.Trial.Won, bg.Trial.WonEnglish
	}
	return out
}

// early reports whether the learner is early enough on the level curve to
// be shown pinyin from the start.
func (c *Core) early() bool {
	pages, err := c.store.ListPages()
	if err != nil {
		return true
	}
	return journey.LevelFor(journey.CountProgress(pages).LevelPoints()).N <= earlyLevel
}

type campFoe struct {
	Name     string `json:"name"`
	English  string `json:"english"`
	Portrait string `json:"portrait,omitempty"`
	Awake    bool   `json:"awake"`           // can be fought now
	Says     string `json:"says"`            // why, or why not
	First    bool   `json:"first,omitempty"` // a nightmare: its first win pays an ingot
}

// CampFights is what can be fought at camp, as JSON: the week's Inner
// Demon, awake once enough missed words gather, and the nightmare a beaten
// boss would come back in (null before any boss is beaten).
func (c *Core) CampFights() (string, error) {
	missed, err := fight.MissedThisWeek(c.store, time.Now())
	if err != nil {
		return "", err
	}
	in := journey.InnerDemon
	out := struct {
		Inner     campFoe  `json:"inner"`
		Nightmare *campFoe `json:"nightmare"`
	}{Inner: campFoe{Name: in.Name, English: in.English, Portrait: portrait(in.ImagePath), Awake: len(missed) >= journey.InnerDemonWakes}}
	if out.Inner.Awake {
		out.Inner.Says = fmt.Sprintf("Made of the %d words you missed this week.", len(missed))
	} else {
		out.Inner.Says = fmt.Sprintf("Sleeps: %d of %d missed words this week wake it.", len(missed), journey.InnerDemonWakes)
	}
	pages, pagesErr := c.store.ListPages()
	cleared, clearedErr := c.store.ClearedStages()
	if pagesErr == nil && clearedErr == nil {
		if b := fight.NightmareBoss(c.store, journey.CountProgress(pages), cleared); b != nil {
			e := journey.BossEntry(*b)
			col, err := c.store.Nightmares()
			out.Nightmare = &campFoe{Name: b.Name, English: b.English, Portrait: portrait(e.ImagePath), Awake: true, First: err == nil && !slices.Contains(col, b.Name),
				Says: "梦魇: " + b.Name + " returns, half as strong again, asking only your weakest words."}
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// StartInnerDemon starts the fight with the week's Inner Demon, at camp.
func (c *Core) StartInnerDemon() (string, error) {
	return c.start(func(setting string) (*fight.Run, error) { return fight.InnerDemon(c.store, setting, fightRand()) })
}

// StartNightmare starts the nightmare rematch CampFights names, at camp.
func (c *Core) StartNightmare() (string, error) {
	return c.start(func(setting string) (*fight.Run, error) { return fight.Nightmare(c.store, setting, fightRand()) })
}

// ReachStage records every stage before n cleared, and enough characters
// known to open it (wiki.Store.MarkKnown), so tribulation n is the open
// one, for the app's UI tests (-reach-stage).
func (c *Core) ReachStage(n int) error {
	t := journey.TribulationAt(n)
	if t == nil {
		return fmt.Errorf("no tribulation %d", n)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cards, err := c.store.DrillableCards()
	if err != nil {
		return err
	}
	var chars []model.Card
	for _, cd := range cards {
		if strings.HasPrefix(cd.ID, "characters/") && len(chars) < t.Unlock {
			chars = append(chars, cd)
		}
	}
	if _, err := c.store.MarkKnown(chars, time.Now()); err != nil {
		return err
	}
	for i := 1; i < n; i++ {
		if err := c.store.RecordStageCleared(i, time.Now()); err != nil {
			return err
		}
	}
	c.walk = nil
	return nil
}
