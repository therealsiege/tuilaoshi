// Package fight holds the rules of a battle beyond a single answer,
// shared by the Mac's battle screen (internal/ui/rpg) and the phone
// (mobile): the words a battle asks and the abilities in play (setup.go),
// a stage's soldiers before its demon, wounds carried on the road
// (wounds.go), a boss's two phases (phases.go), and what a battle's end
// records and pays (here). internal/rpg holds the battle itself: its
// fighters, questions and answers. Run (run.go) plays a whole battle as
// the phone does.
package fight

import (
	"errors"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// For is what a battle is fought for, which sets what its end records
// and pays.
type For struct {
	Stage     *journey.Stage // the stage it can clear; nil for practice or a wild encounter
	LastFoe   bool           // the stage's demon, or any battle outside a stage
	Road      bool           // on the road: wounds carry, loot drops, hunts count
	Spirit    bool           // a hidden spirit
	Inner     bool           // the week's Inner Demon
	Nightmare string         // the beaten boss brought back, by name
	Cleared   map[int]string // stages won, whose companions have joined
}

// Paid is what a battle's end paid: the coins (Earned) and the purse
// after them (Wallet), the companions whose bond rose, and the loot.
type Paid struct {
	Earned, Wallet wiki.Wallet
	Bonded         []string
	Loot           []string // material IDs
}

// InnerDemonPay is the copper the week's first win over the Inner Demon pays.
const InnerDemonPay = 40

// Reviewed holds the cards a battle has rescheduled, each as its review
// saved it and whether that review was a miss.
type Reviewed map[string]reviewedCard

type reviewedCard struct {
	card   model.Card
	missed bool
}

// Record logs an answer in session and reschedules its card: a miss makes
// it due again tomorrow, and a hit is a "Hard" review. A word is
// rescheduled once a battle (reviewed): by its first answer, or by a miss
// after a hit, logged from where the hit left the card. A review that
// fails to save isn't counted, so the next answer saves it. A nil store
// only logs it.
func Record(store *wiki.Store, session *model.Session, reviewed Reviewed, q *rpg.CombatQuestion, answer string, correct bool) error {
	diff := model.DiffAgain
	if correct {
		diff = model.DiffHard
	}
	session.Items = append(session.Items, model.SessionItem{
		CardID:     q.Card.ID,
		UserAnswer: answer,
		Correct:    correct,
		Difficulty: diff,
	})
	if store == nil {
		return nil
	}
	card := q.Card
	if prev, ok := reviewed[q.Card.ID]; ok {
		if correct || prev.missed {
			return nil
		}
		card = prev.card
	}
	if err := store.RecordReview(&card, diff, time.Now()); err != nil {
		return err // not reviewed yet: the next answer saves it
	}
	reviewed[q.Card.ID] = reviewedCard{card: card, missed: !correct}
	return nil
}

// Save writes the battle to the wiki's session log, so it counts toward
// stats, streaks and lifetime XP, pays what it earned (Pay), and records
// a win: the enemy in the collection and, for a stage's last foe, the
// stage cleared. saved is false when it must be tried again.
func Save(store *wiki.Store, b *rpg.Battle, f For, session *model.Session) (saved bool, paid Paid, err error) {
	session.EndedAt = time.Now()
	session.CardsTotal = b.Answered
	session.CardsCorrect = b.CorrectHits
	session.XP = b.XPEarned
	// The win first: both records keep what an earlier try saved, so a
	// failure here is tried again without the session or its pay twice.
	if b.PlayerWon() {
		if err := store.RecordDefeat(b.Enemy.Chinese); err != nil {
			return false, Paid{}, err
		}
	}
	if f.Stage != nil && f.LastFoe && b.PlayerWon() {
		if err := store.RecordStageCleared(f.Stage.Number, time.Now()); err != nil {
			return false, Paid{}, err
		}
	}
	before, err := store.Wallet()
	if err != nil {
		return false, Paid{}, err
	}
	fresh, err := store.FreshAnswers(*session) // before saving pays for them
	if err != nil {
		return false, Paid{}, err
	}
	if err := store.WriteSession(*session); err != nil {
		return false, Paid{}, err
	}
	paid, payErr := Pay(store, b, f, before, fresh > 0)
	return true, paid, payErr
}

// Pay pays the copper a win earns, and a silver ingot for a boss's stage,
// a spirit, the week's Inner Demon or a nightmare's first win, then works
// out what this fight paid in all since before: the right answers (paid
// when the session was saved), any daily bonus, and the win. A road win
// counts toward hunts and may drop loot; a paying win raises the bond of
// the companions who helped.
//
// A practice win pays only when the fight recalled a word not yet paid
// for today (fresh), so replaying easy battles earns nothing. before is
// the purse before the session was saved, for what was earned in all.
func Pay(store *wiki.Store, b *rpg.Battle, f For, before wiki.Wallet, fresh bool) (Paid, error) {
	var paid Paid
	won := b.PlayerWon()
	pay := wiki.Wallet{Tongqian: b.WinCoins()}
	if f.Stage == nil && !fresh {
		pay.Tongqian = 0
	}
	if f.Stage != nil && f.Stage.Boss != nil && f.LastFoe && won {
		pay.Yuanbao = 1
	}
	if f.Spirit && won {
		pay.Yuanbao = 1 // a spirit appears only until it is first beaten
	}
	// A first win's record and the pay are saved in one write, so a failed
	// save can't mark the reward taken without paying it. owed is the pay
	// not yet saved.
	owed := pay
	if f.Inner && won {
		bonus := wiki.Wallet{Tongqian: InnerDemonPay, Yuanbao: 1}
		first, err := store.Claim("innerdemon:"+journey.WeekID(time.Now()), plus(owed, bonus))
		if err != nil {
			return paid, err
		}
		if first {
			pay, owed = plus(pay, bonus), wiki.Wallet{}
		}
	}
	if f.Nightmare != "" && won {
		var bonus wiki.Wallet
		if pay.Yuanbao == 0 {
			bonus.Yuanbao = 1
		}
		first, err := store.RecordNightmare(f.Nightmare, plus(owed, bonus))
		if err != nil {
			return paid, err
		}
		if first {
			pay, owed = plus(pay, bonus), wiki.Wallet{}
		}
	}
	if err := store.Earn(owed); err != nil {
		return paid, err
	}
	var errs error
	if f.Road && won {
		errs = creditHunts(store, b)
	}
	var lootErr error
	paid.Loot, lootErr = Loot(store, b, f.Road)
	errs = last(errs, lootErr)
	if pay.Tongqian > 0 {
		if err := store.Tally("battle_won", 1, time.Now()); err != nil {
			return paid, err
		}
		var bondErr error
		paid.Bonded, bondErr = creditBonds(store, b, f.Cleared)
		errs = last(errs, bondErr)
	}
	after, err := store.Wallet()
	if err != nil {
		return paid, err
	}
	paid.Earned = wiki.Wallet{Tongqian: after.Tongqian - before.Tongqian, Yuanbao: after.Yuanbao - before.Yuanbao}
	paid.Wallet = after
	return paid, errs
}

// plus adds two amounts of coins.
func plus(a, b wiki.Wallet) wiki.Wallet {
	return wiki.Wallet{Tongqian: a.Tongqian + b.Tongqian, Yuanbao: a.Yuanbao + b.Yuanbao}
}

// last is the later of two errors, as a screen showing one shows the last.
func last(a, b error) error {
	if b != nil {
		return b
	}
	return a
}

// creditBonds gives a bond point to each companion whose assist helped
// win this fight, and returns their names.
func creditBonds(store *wiki.Store, b *rpg.Battle, cleared map[int]string) ([]string, error) {
	var names []string
	for _, c := range journey.Party(cleared) {
		if !c.Unlocked || c.Effect == "" || !b.Assisted[c.Effect] || journey.BondFor(c.Name) == nil {
			continue
		}
		if err := store.AddBond(c.Name, 1); err != nil {
			return names, err
		}
		names = append(names, c.Name)
	}
	return names, nil
}

// creditHunts counts a soldier beaten on the road toward any hunt quest
// after it.
func creditHunts(store *wiki.Store, b *rpg.Battle) error {
	hunts, err := store.Hunts()
	if err != nil {
		return err
	}
	var errs []error
	for id := range hunts {
		if q, _ := journey.QuestByID(id); q != nil && q.Target == b.Enemy.Chinese {
			errs = append(errs, store.AddKill(id, q.Count))
		}
	}
	return errors.Join(errs...)
}

// Loot gives the materials a won road battle earns: one when a shaky or
// new word was recalled, and a demon core from a captain, demon or boss
// when two were. Sparring and easy repeats earn nothing.
func Loot(store *wiki.Store, b *rpg.Battle, onRoad bool) ([]string, error) {
	if !onRoad || !b.PlayerWon() || b.HardHits == 0 {
		return nil, nil
	}
	terrain := ""
	if place, err := store.Place(); err == nil {
		if i := journey.RegionByID(place.Region); i >= 0 {
			terrain = journey.Regions()[i].Terrain
		}
	}
	first, core := journey.Drop(Enemy(b), b.Rank, terrain)
	loot := []string{first}
	if core && b.HardHits >= 2 {
		loot = append(loot, "core")
	}
	return loot, store.AddMaterials(loot)
}

// Enemy is the battle's enemy as the journey knows it, with its abilities.
func Enemy(b *rpg.Battle) journey.BestiaryEntry {
	if e := journey.EnemyLookup(b.Enemy.Chinese); e != nil {
		return *e
	}
	return journey.BestiaryEntry{Name: b.Enemy.Chinese}
}
