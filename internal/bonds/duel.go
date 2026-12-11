package bonds

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// An idiom-chain duel (成语接龙) with a companion: they open with an idiom,
// and the learner answers with one starting where theirs ended (a homophone
// counts); Claude referees and plays the companion. Three misses end the
// duel; six links, or stumping the companion, win it. Each idiom recalled
// pays once a day like any word (through a study session) and raises the
// bond, and every idiom met joins the reviews.

const (
	DuelLives  = 3
	DuelLinks  = 6  // links by the learner that win the duel
	DuelWinPay = 20 // copper for winning
)

// Duel is an idiom-chain duel being played.
type Duel struct {
	With  Member
	Chain []string     // every idiom played, in order
	Last  claude.Idiom // the idiom to chain from
	Lives int
	Links int
	Hint  *claude.Idiom // shown hint, if asked; the next answer earns no bond and no copper
	Won   bool
	Over  bool
	Note  string

	session model.Session
	met     []wiki.Word
	paid    bool // the win's copper
	bond    int  // bond points earned but not yet saved
}

// NewDuel opens a duel with a member; its first move is the companion's
// opening (Apply of the turn asked with an empty chain).
func NewDuel(with Member, now time.Time) *Duel {
	return &Duel{With: with, Lives: DuelLives, session: model.Session{StartedAt: now, Type: "duel"}}
}

// Attempt reads an idiom from what the learner typed: its Han characters,
// which must be four, else why not.
func Attempt(typed string) (string, string) {
	var b strings.Builder
	for _, r := range typed {
		if unicode.Is(unicode.Han, r) {
			b.WriteRune(r)
		}
	}
	if len([]rune(b.String())) != 4 {
		return "", "A 成语 here has four characters."
	}
	return b.String(), ""
}

// Apply plays the referee's answer to a move: the opening, a hint, a miss,
// or a link and the companion's reply. A duel that ends is saved.
func (d *Duel) Apply(store *wiki.Store, turn claude.IdiomTurn, attempt string, hint bool, now time.Time) error {
	var errs []error
	switch {
	case hint:
		if turn.Reply.Text != "" {
			d.Hint = &turn.Reply
		}
	case len(d.Chain) == 0: // the opening
		d.Chain, d.Last = []string{turn.Reply.Text}, turn.Reply
		d.meet(turn.Reply)
	case !turn.Valid:
		d.Lives--
		d.Note = turn.Note
		d.record(attempt, false)
		d.Over = d.Lives == 0
	default:
		played := turn.Played
		if played.Text == "" {
			played.Text = attempt
		}
		d.Links++
		d.record(played.Text, d.Hint == nil) // after a hint: an answer, not a right one (no copper)
		d.meet(played)
		d.Chain = append(d.Chain, played.Text)
		if d.Hint == nil {
			d.bond++
		}
		d.Hint, d.Note = nil, turn.Note
		if turn.Reply.Text == "" {
			d.Won, d.Over = true, true
			d.Note = d.With.Name + " is stumped!"
		} else {
			d.Chain, d.Last = append(d.Chain, turn.Reply.Text), turn.Reply
			d.meet(turn.Reply)
			if d.Links >= DuelLinks {
				d.Won, d.Over = true, true
			}
		}
	}
	if d.Over {
		errs = append(errs, d.Finish(store, now))
	} else {
		errs = append(errs, d.saveBond(store, now))
	}
	return errors.Join(errs...)
}

// saveBond saves the bond points earned and not yet saved; on a failure
// they're kept for the next try.
func (d *Duel) saveBond(store *wiki.Store, now time.Time) error {
	if d.bond == 0 {
		return nil
	}
	if _, err := store.AddTalkBond(d.With.Name, d.bond, now); err != nil {
		return err
	}
	d.bond = 0
	return nil
}

func (d *Duel) record(idiom string, right bool) {
	d.session.Items = append(d.session.Items, model.SessionItem{CardID: "idiom:" + idiom, UserAnswer: idiom, Correct: right})
	d.session.CardsTotal++
	if right {
		d.session.CardsCorrect++
	}
}

func (d *Duel) meet(i claude.Idiom) {
	if i.Text != "" {
		d.met = append(d.met, wiki.Word{Chinese: i.Text, Pinyin: i.Pinyin, Meaning: i.Meaning})
	}
}

// Finish saves the duel: the answers as a study session (each idiom pays
// once a day), the idioms met as review words, the bond earned, and a
// win's reward. It may
// be called again: what was saved isn't saved twice, and what failed is
// kept for the next try.
func (d *Duel) Finish(store *wiki.Store, now time.Time) error {
	var errs []error
	if len(d.session.Items) > 0 {
		if d.session.EndedAt.IsZero() {
			d.session.EndedAt = now.Add(time.Second)
		}
		if err := store.WriteSession(d.session); err != nil {
			errs = append(errs, err)
		} else {
			d.session.Items = nil
		}
	}
	if len(d.met) > 0 {
		if _, err := store.AddIdioms(d.met, now); err != nil {
			errs = append(errs, err)
		} else {
			d.met = nil
		}
	}
	if err := d.saveBond(store, now); err != nil {
		errs = append(errs, err)
	}
	if d.Won && !d.paid {
		if err := store.Earn(wiki.Wallet{Tongqian: DuelWinPay}); err != nil {
			errs = append(errs, err)
		} else {
			d.paid = true
		}
	}
	return errors.Join(errs...)
}
