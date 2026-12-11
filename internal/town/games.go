package town

import (
	"math/rand"
	"slices"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Asking for alms (化缘): a townsperson and three things to say. Choosing
// the fitting, polite request (written first) brings 斋饭 and lifts the
// party's spirits; either way, the town gives once a day.

// OpenAlms meets a townsperson, with the order to show their choices in,
// unless alms were asked here today: then it says so.
func OpenAlms(s *wiki.Store, t journey.Town, now time.Time, rng *rand.Rand) (journey.Alms, []int, string, error) {
	asked, err := s.AlmsAsked(t.ID, now)
	if err != nil {
		return journey.Alms{}, nil, "", err
	}
	if asked {
		return journey.Alms{}, nil, "You've asked for alms here today: try again tomorrow.", nil
	}
	a := journey.PickAlms(rng)
	return a, rng.Perm(len(a.Choices)), "", nil
}

// AskAlms asks in town today, fittingly or not; asked well, the party
// gets 斋饭 and its spirits lift.
func AskAlms(s *wiki.Store, t journey.Town, now time.Time, fitting bool) error {
	if !fitting {
		_, err := s.AskAlms(t.ID, now)
		return err
	}
	cleared, err := s.ClearedStages()
	if err != nil {
		return err
	}
	tr, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return err
	}
	tr.Apply(journey.Outcome{Food: journey.AlmsFood, Morale: journey.AlmsMorale}, members)
	_, err = s.AskAlmsWithTrail(t.ID, now, tr) // asked and fed in one write
	return err
}

// Lantern riddles (灯谜): a town hangs one character riddle a day, three at
// the Lantern Festival (元宵节), when they pay double. After three wrong
// guesses the answer is shown and the riddle is done.

// Feast reports whether today is the Lantern Festival.
func Feast(now time.Time) bool {
	o, on, ok := journey.FestivalNow(now)
	return ok && on && o.Name == journey.LanternFeast
}

// RiddlesToday is how many riddles a town hangs today.
func RiddlesToday(now time.Time) int {
	if Feast(now) {
		return journey.RiddlesAtFeast
	}
	return journey.RiddlesADay
}

// RiddlePay is what a riddle guessed pays today.
func RiddlePay(now time.Time) int {
	if Feast(now) {
		return journey.RiddlePay * 2
	}
	return journey.RiddlePay
}

// NextRiddle is the town's next riddle today, or a note when today's are
// all read.
func NextRiddle(s *wiki.Store, t journey.Town, now time.Time) (journey.Riddle, string, error) {
	done, err := s.RiddlesDone(t.ID, now)
	if err != nil {
		return journey.Riddle{}, "", err
	}
	if done >= RiddlesToday(now) {
		return journey.Riddle{}, "Today's lanterns are all read. New riddles hang tomorrow.", nil
	}
	return journey.RiddleFor(t.ID, Day(now), done), "", nil
}

// FinishRiddle ends the town's riddle: solved, it pays, unless its tries
// were already used up (a right guess after the last miss, when ending it
// then couldn't be saved). It reports whether it ended solved.
func FinishRiddle(s *wiki.Store, t journey.Town, now time.Time, solved bool) (bool, error) {
	if solved {
		misses, err := s.RiddleMisses(t.ID, now)
		if err != nil {
			return false, err
		}
		solved = misses < journey.RiddleTries
	}
	pay := 0
	if solved {
		pay = RiddlePay(now)
	}
	return solved, s.FinishRiddle(t.ID, now, wiki.Wallet{Tongqian: pay})
}

// The travel rescript (通关文牒): at a kingdom's gate the officer asks four
// questions, each answered in Chinese. Four answered earns the kingdom's
// stamp and the court's gift.

// GateOpen is the town's gate when its kingdom hasn't stamped the
// rescript yet.
func GateOpen(t journey.Town, stamps []string) (journey.Gate, bool) {
	g, ok := journey.GateFor(t.ID)
	return g, ok && !slices.Contains(stamps, t.ID)
}

// StampGate stamps the rescript at a gate passed, with the court's gift.
func StampGate(s *wiki.Store, g journey.Gate) error {
	return s.Stamp(g.Town, wiki.Wallet{Tongqian: journey.StampPay})
}

// Seal is a kingdom's place in the rescript.
type Seal struct {
	Town    journey.Town
	Stamped bool
	Passed  bool // reached (its stage is behind or being worked on), stamped or not
}

// Seals are every kingdom's seals in order along the road, with cleared
// the tribulations cleared.
func Seals(stamps []string, cleared int) []Seal {
	var out []Seal
	for _, g := range journey.Gates() {
		t, _ := ByID(g.Town)
		out = append(out, Seal{Town: t, Stamped: slices.Contains(stamps, g.Town), Passed: t.Stage <= cleared+1})
	}
	return out
}

// A town's stone is a secret: its inscription gives a 成语's meaning, a clue
// and the first character, and typing the whole idiom from memory opens it.
// Opened unaided it pays a silver ingot; after asking for the pinyin, copper.

// StoneHintPay is the copper a stone pays once the pinyin hint was used.
const StoneHintPay = 30

// OpenStone opens the town's stone, paying by whether the pinyin was shown.
func OpenStone(s *wiki.Store, t journey.Town, hinted bool) error {
	pay := wiki.Wallet{Yuanbao: 1}
	if hinted {
		pay = wiki.Wallet{Tongqian: StoneHintPay}
	}
	return s.OpenStone(t.ID, pay)
}
