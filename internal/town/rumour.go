package town

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// 火眼金睛 Fiery Eyes: a strange rumour in town. Three villagers are
// questioned in Chinese, each played by Claude from a hidden story, and
// one is a demon in disguise whose story can't be true. Accusing the demon
// unmasks it: a bounty, then a fight with one of the region's strongest
// soldiers (or, where none serve, a demon core it drops as it flees).
// Accusing an innocent lets it slip away and dampens the party's spirits.
// Either way the town's rumour is settled for the day.

// EyesTurns is how many past messages per villager are sent with a question.
const EyesTurns = 8

// Exchange is one question put to a villager and the answer.
type Exchange struct {
	Question, Answer, English string
}

// Rumour is a town's Fiery Eyes mystery.
type Rumour struct {
	Town      string // the town the mystery is in, empty when none is open
	Stage     int    // the town's stage, for the soldier an unmasked demon becomes
	Mystery   journey.Mystery
	Demon     int
	Talks     [][]Exchange // per villager
	Asked     int          // questions used
	Accused   int          // -1 until someone is accused
	Foe       *journey.Soldier
	Materials bool // the unmasked demon fled and dropped a core
}

// ErrNoQuestions is a question with every question used.
var ErrNoQuestions = errors.New("no questions left: time to accuse someone")

// OpenRumour starts a mystery in the town, unless today's is settled:
// then it says so.
func OpenRumour(s *wiki.Store, t journey.Town, now time.Time, rng *rand.Rand) (*Rumour, string, error) {
	settled, err := s.MysterySettled(t.ID, now)
	if err != nil {
		return nil, "", err
	}
	if settled {
		return nil, "The rumour here is settled for today: come back tomorrow.", nil
	}
	r := &Rumour{Town: t.ID, Stage: t.Stage, Accused: -1}
	r.Mystery, r.Demon = journey.PickMystery(rng)
	r.Talks = make([][]Exchange, len(r.Mystery.Villagers))
	return r, "", nil
}

// Ask puts a question to villager who, spending one, and returns their
// system prompt and the latest of the talk with them, for the Talker; the
// reply goes to Hear, or a failed call to Unask.
func (r *Rumour) Ask(who int, q string) (string, []claude.ChatMessage, error) {
	if who < 0 || who >= len(r.Talks) {
		return "", nil, fmt.Errorf("no villager %d", who+1)
	}
	if r.Asked >= journey.MysteryQuestions {
		return "", nil, ErrNoQuestions
	}
	r.Asked++
	r.Talks[who] = append(r.Talks[who], Exchange{Question: q})
	var history []claude.ChatMessage
	for _, x := range r.Talks[who] {
		if x.Answer != "" {
			history = append(history, claude.ChatMessage{Role: "user", Content: x.Question}, claude.ChatMessage{Role: "assistant", Content: x.Answer + "\nEN: " + x.English})
		}
	}
	return r.Mystery.VillagerPrompt(who, r.Demon), history[max(len(history)-EyesTurns, 0):], nil
}

// Hear records villager who's answer; one with no Chinese in it gives the
// question back (claude.ErrNoReply).
func (r *Rumour) Hear(who int, reply string) error {
	zh, en := journey.SplitReply(reply)
	if zh == "" {
		r.Unask(who)
		return claude.ErrNoReply
	}
	if talks := r.Talks[who]; len(talks) > 0 {
		last := &talks[len(talks)-1]
		last.Answer, last.English = zh, en
	}
	return nil
}

// Unask gives back a question whose call failed.
func (r *Rumour) Unask(who int) {
	if talks := r.Talks[who]; len(talks) > 0 {
		r.Talks[who] = talks[:len(talks)-1]
		r.Asked--
	}
}

// Talk asks villager who a question and hears the answer through talk.
func (r *Rumour) Talk(ctx context.Context, talk Talker, who int, q string) error {
	system, history, err := r.Ask(who, q)
	if err != nil {
		return err
	}
	reply, err := talk(ctx, system, history, q)
	if err != nil {
		r.Unask(who)
		return err
	}
	return r.Hear(who, reply)
}

// Accuse names villager n the demon and settles the town's rumour today.
// Right, it pays the bounty and the demon becomes the strongest soldier
// serving here (Foe), or flees dropping a core; wrong, the party's spirits
// sink.
func (r *Rumour) Accuse(s *wiki.Store, n int, now time.Time) error {
	if n < 0 || n >= len(r.Mystery.Villagers) {
		return fmt.Errorf("no villager %d", n+1)
	}
	// Settled with all it brings in one write: a settlement that can't be
	// saved leaves nothing written, and the accusation to make again.
	var st wiki.Settlement
	var foe *journey.Soldier
	if n == r.Demon {
		st.Pay.Tongqian = journey.MysteryBounty
		st.Deed = &wiki.Deed{Date: Day(now), Kind: wiki.DeedUnmask, Town: r.Town, What: r.Mystery.Villagers[n].Name}
		if at := journey.SoldiersAt(r.Stage); len(at) > 0 {
			foe = &at[len(at)-1] // the strongest serving here
		} else {
			st.Loot = []string{"core"}
		}
	} else {
		cleared, err := s.ClearedStages()
		if err != nil {
			return err
		}
		tr, members, err := journey.LoadTrail(s, cleared)
		if err != nil {
			return err
		}
		for _, who := range members {
			tr.Morale[who] = max(tr.Morale[who]-journey.MysteryMorale, 0)
		}
		st.Trail = tr
	}
	if err := s.SettleMysteryWith(r.Town, now, st); err != nil {
		return err
	}
	r.Accused, r.Foe, r.Materials = n, foe, len(st.Loot) > 0
	return nil
}

// LastWords is villager who's latest answer, or the rumour itself, to
// read aloud.
func (r *Rumour) LastWords(who int) string {
	if who >= 0 && who < len(r.Talks) {
		if talks := r.Talks[who]; len(talks) > 0 && talks[len(talks)-1].Answer != "" {
			return talks[len(talks)-1].Answer
		}
	}
	return r.Mystery.Situation
}
