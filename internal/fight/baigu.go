package fight

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// 三打白骨精: on the road, the White Bone Demon's tribulation is not fought
// as a battle. She comes three times, as a village girl, an old woman and an
// old man (journey's baigu.yaml), and Wukong must see through each in turn:
// by reading what the girl says of her basket, by listening to the old
// woman's story, and by saying in Chinese what gives the old man away
// (graded by Claude where there is a key, else chosen from three
// sentences). A wrong unmasking angers the master (AngerMaster), the
// party's morale drops, and that disguise comes again in another telling.
// Seeing through all three clears the tribulation as a won boss battle
// does (WinBaigu).

// BaiguPhase is where the disguise faced now stands.
type BaiguPhase int

const (
	BaiguAsk     BaiguPhase = iota // read, heard or written, not yet answered
	BaiguGrading                   // a written answer is being graded
	BaiguRight                     // this disguise is seen through
	BaiguWrong                     // the wrong thing was unmasked
	BaiguWon                       // all three seen through
)

// BaiguPay is the copper paid for seeing through all three, as for a boss.
const BaiguPay = 50

// Baigu is how far the three disguises have gone.
type Baigu struct {
	Trial    journey.Baigu
	Rng      *rand.Rand
	Disguise int        // the disguise faced now, 0-2
	Variant  []int      // the round told for each disguise
	Order    []int      // the round's choices as shown, by index into Choices
	Phase    BaiguPhase // where the current disguise stands
	Picked   int        // the choice made, by index into Choices; -1 for none or a written answer
	Misses   int        // wrong unmaskings so far
}

// BaiguFight reports whether stage s's tribulation is the White Bone
// Demon's, fought as her three disguises.
func BaiguFight(s *journey.Stage) bool {
	return s != nil && s.Boss != nil && s.Boss.Name == journey.BaiguDemon && len(journey.BaiguTrial().Disguises) > 0
}

// NewBaigu readies the three disguises, each told in a round of rng's
// choosing. Ask readies the first.
func NewBaigu(rng *rand.Rand) Baigu {
	trial := journey.BaiguTrial()
	variant := make([]int, len(trial.Disguises))
	for i, d := range trial.Disguises {
		variant[i] = rng.Intn(len(d.Rounds))
	}
	return Baigu{Trial: trial, Rng: rng, Variant: variant, Picked: -1}
}

// Round is the disguise faced now and the round it is told in.
func (b *Baigu) Round() (journey.Disguise, journey.BaiguRound) {
	d := b.Trial.Disguises[b.Disguise]
	return d, d.Rounds[b.Variant[b.Disguise]%len(d.Rounds)]
}

// Last reports whether the disguise faced now is the last.
func (b *Baigu) Last() bool { return b.Disguise == len(b.Trial.Disguises)-1 }

// Seen reports whether disguise i has been seen through.
func (b *Baigu) Seen(i int) bool {
	return i < b.Disguise || (i == b.Disguise && (b.Phase == BaiguRight || b.Phase == BaiguWon))
}

// Ask starts the current disguise's round, its choices shuffled.
func (b *Baigu) Ask() {
	_, r := b.Round()
	b.Order = b.Rng.Perm(len(r.Choices))
	b.Phase, b.Picked = BaiguAsk, -1
}

// Choose answers the round with the choice shown at position i, and
// reports whether it saw through the disguise.
func (b *Baigu) Choose(i int) (bool, error) {
	if b.Phase != BaiguAsk {
		return false, errors.New("this disguise is already answered")
	}
	if i < 0 || i >= len(b.Order) {
		return false, fmt.Errorf("no choice %d", i)
	}
	b.Picked = b.Order[i]
	right := b.Picked == 0 // in every round the first choice is right
	b.Judge(right)
	return right, nil
}

// Judge settles the current disguise: seen through, or the wrong thing
// unmasked.
func (b *Baigu) Judge(right bool) {
	if right {
		b.Phase = BaiguRight
		return
	}
	b.Phase = BaiguWrong
	b.Misses++
}

// Next goes on once a disguise is answered: after seeing through one, to
// her next disguise or, after the last, the win; after a wrong unmasking,
// the same disguise in its next telling. Ask then starts the round.
func (b *Baigu) Next() error {
	switch b.Phase {
	case BaiguRight:
		if b.Last() {
			b.Phase = BaiguWon
			return nil
		}
		b.Disguise++
	case BaiguWrong:
		d := b.Trial.Disguises[b.Disguise]
		b.Variant[b.Disguise] = (b.Variant[b.Disguise] + 1) % len(d.Rounds)
	default:
		return errors.New("answer this disguise first")
	}
	return nil
}

// AngerMaster lowers the party's morale for a wrong unmasking.
func AngerMaster(store *wiki.Store) error {
	cleared, err := store.ClearedStages()
	if err != nil {
		return err
	}
	t, members, err := journey.LoadTrail(store, cleared)
	if err != nil {
		return err
	}
	t.Apply(journey.Outcome{Morale: -journey.BaiguMorale}, members)
	return store.SaveTrail(t)
}

// WinBaigu clears stage s's tribulation as a won boss battle does: the
// boss's copper and ingot, her card in the collection, and the stage
// recorded, all in one save, so a win that can't be saved pays nothing
// and her stage stays open to win again. It returns what it paid.
func WinBaigu(store *wiki.Store, s journey.Stage) (Paid, error) {
	before, err := store.Wallet()
	if err != nil {
		return Paid{}, err
	}
	cleared, err := store.ClearStageWon(s.Number, time.Now(), journey.BaiguDemon, wiki.Wallet{Tongqian: BaiguPay, Yuanbao: 1})
	if err != nil {
		return Paid{}, err
	}
	var tallyErr error
	if cleared {
		tallyErr = store.Tally("battle_won", 1, time.Now()) // the win is saved; a bounty not counted is said
	}
	after, err := store.Wallet()
	if err != nil {
		return Paid{}, errors.Join(tallyErr, err)
	}
	return Paid{Earned: wiki.Wallet{Tongqian: after.Tongqian - before.Tongqian, Yuanbao: after.Yuanbao - before.Yuanbao}, Wallet: after}, tallyErr
}

// beginBaigu readies the White Bone Demon's disguises in place of the
// stage's gauntlet. The boss battle stays loaded for her portrait and the
// pilgrim's wounds; no question is asked of it.
func (r *Run) beginBaigu() error {
	r.Gauntlet, r.For.LastFoe = nil, true
	r.Battle = StageBattle(r.cards, *r.For.Stage, nil, 0, r.mastered)
	r.Battle.Difficulty, r.Battle.Question = r.difficulty, nil
	bg := NewBaigu(r.rng)
	bg.Ask()
	r.Baigu = &bg
	r.session = model.Session{StartedAt: time.Now(), Type: "battle"}
	r.reviewed = Reviewed{}
	return ApplyWounds(r.Store, r.Battle)
}

// baigu is the disguises being faced, while the trial is under way.
func (r *Run) baigu() (*Baigu, error) {
	switch {
	case r.Baigu == nil:
		return nil, errors.New("the White Bone Demon is not being faced")
	case r.Result != nil:
		return nil, errOver
	}
	return r.Baigu, nil
}

// BaiguChoose answers the disguise faced with the choice shown at i; a
// wrong unmasking angers the master.
func (r *Run) BaiguChoose(i int) error {
	bg, err := r.baigu()
	if err != nil {
		return err
	}
	right, err := bg.Choose(i)
	if err == nil && !right {
		r.err = last(r.err, AngerMaster(r.Store))
	}
	return err
}

// BaiguNext goes on once a disguise is answered: to her next disguise, the
// same one told again, or, after the last is seen through, the win.
func (r *Run) BaiguNext() error {
	bg, err := r.baigu()
	if err != nil {
		return err
	}
	if err := bg.Next(); err != nil {
		return err
	}
	if bg.Phase != BaiguWon {
		bg.Ask()
		return nil
	}
	paid, err := WinBaigu(r.Store, *r.For.Stage)
	n := r.For.Stage.Number
	r.Result = &Result{Won: true, Paid: paid, Cleared: n, Joined: joinAt(n), Err: last(r.err, err)}
	r.saved = true
	return nil
}
