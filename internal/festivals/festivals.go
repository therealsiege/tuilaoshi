// Package festivals is the rules of the festivals quiz (节日), shared by
// the Mac's festivals screen and the phone: the Chinese festival on now, or
// the next one. While one is on its words join the reviews and its two
// reading questions can be answered: each right answer pays once a year, a
// miss locks the question until tomorrow, and both answered pays the
// festival's reward.
package festivals

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Rewards: copper per question, and the festival's reward for both.
const (
	QuestionPay    = 20
	FestivalPay    = 30
	FestivalIngots = 1
)

// The notes a question that can't be opened is given.
const (
	AnsweredNote = "Answered already."
	LockedNote   = "Not today: read the story again and try tomorrow."
)

// Visit is the festival as found on a visit: on now, or the next one.
type Visit struct {
	Occ     journey.Occasion
	On, OK  bool // on now; any festival ahead at all
	States  map[string]wiki.QuestState
	Claimed bool // the festival's reward for both questions is paid
	Added   int  // festival words added to the reviews by this visit
}

// Open finds the festival on now (or next), and while one is on adds its
// words to the reviews. What could be read is returned with the errors.
func Open(store *wiki.Store, now time.Time) (Visit, error) {
	var v Visit
	v.Occ, v.On, v.OK = journey.FestivalNow(now)
	states, questErr := store.Quests(now)
	col, colErr := store.Collection()
	err := errors.Join(questErr, colErr)
	v.States = states
	for _, id := range col.Claimed {
		if id == v.rewardID() {
			v.Claimed = true
		}
	}
	if v.On {
		var words []wiki.Word
		for _, w := range v.Occ.Words {
			words = append(words, wiki.Word{Chinese: w.Chinese, Pinyin: w.Pinyin, Meaning: w.Meaning})
		}
		n, addErr := store.AddFestivalWords(words, now)
		v.Added = n
		err = errors.Join(err, addErr)
	}
	return v, err
}

// QuestID names question i of this year's festival.
func (v Visit) QuestID(i int) string { return fmt.Sprintf("festival:%s:q%d", v.Occ.Year(), i) }

func (v Visit) rewardID() string { return "festival:" + v.Occ.Year() }

// State is where question i stands.
func (v Visit) State(i int) wiki.QuestState { return v.States[v.QuestID(i)] }

// Refusal says why question i can't be opened, or "" when it can: only
// while the festival is on, not once answered, and not after a miss today.
func (v Visit) Refusal(i int) string {
	switch {
	case !v.On || i < 0 || i >= len(v.Occ.Questions):
		return "No such question today."
	case v.State(i) == wiki.QuestDone:
		return AnsweredNote
	case v.State(i) == wiki.QuestLocked:
		return LockedNote
	}
	return ""
}

// Shuffle is question i's choices in an order from seed, and where the
// right one (first in the content) went.
func (v Visit) Shuffle(i int, seed int64) (choices []string, right int) {
	q := v.Occ.Questions[i]
	order := rand.New(rand.NewSource(seed)).Perm(len(q.Choices))
	choices = make([]string, len(q.Choices))
	for j, o := range order {
		choices[j] = q.Choices[o]
		if o == 0 {
			right = j
		}
	}
	return choices, right
}

// Answer records an answer to question i: a miss locks it for today; a
// right answer pays, and the second pays the festival's reward, whose
// note is returned ("" otherwise).
func (v *Visit) Answer(store *wiki.Store, i int, right bool, now time.Time) (string, error) {
	id := v.QuestID(i)
	if !right {
		if err := store.FailQuest(id, now); err != nil {
			return "", err
		}
		v.States[id] = wiki.QuestLocked
		return "", nil
	}
	if err := store.FinishQuest(id, wiki.Wallet{Tongqian: QuestionPay}); err != nil {
		return "", err
	}
	v.States[id] = wiki.QuestDone
	for q := range v.Occ.Questions {
		if v.State(q) != wiki.QuestDone {
			return "", nil
		}
	}
	paid, err := store.Claim(v.rewardID(), wiki.Wallet{Tongqian: FestivalPay, Yuanbao: FestivalIngots})
	if err != nil || !paid {
		return "", err
	}
	v.Claimed = true
	return fmt.Sprintf("%s快乐! The festival's reward: +%d 铜钱 +%d 元宝", v.Occ.Name, FestivalPay, FestivalIngots), nil
}
