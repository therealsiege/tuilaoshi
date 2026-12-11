package camp

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// An idiom-chain duel (成语接龙) with a companion, shared by the Mac's party
// screen and the phone's sparring: they open with an idiom, and the learner
// answers with one starting where theirs ended (a homophone counts); Claude
// referees and plays the companion (claude.Client.IdiomMove). Three misses
// end the duel; six links, or stumping the companion, win it. Each idiom
// recalled pays once a day like any word (through a study session) and
// raises the bond, and every idiom met joins the reviews.

const (
	DuelLives  = 3
	DuelLinks  = 6  // links by the learner that win the duel
	DuelWinPay = 20 // copper for winning
)

// Duel is how far a duel has gone. It travels as JSON between the phone's
// calls, so its fields are exported.
type Duel struct {
	With  string        `json:"with"`  // the companion
	Chain []string      `json:"chain"` // every idiom played, in order
	Last  claude.Idiom  `json:"last"`  // the idiom to chain from
	Lives int           `json:"lives"`
	Links int           `json:"links"`
	Hint  *claude.Idiom `json:"hint,omitempty"` // shown hint, if asked; the next answer earns no bond
	Won   bool          `json:"won"`
	Over  bool          `json:"over"`
	Paid  bool          `json:"paid,omitempty"` // a win's reward is in the purse
	Note  string        `json:"note"`

	Session model.Session `json:"session"`
	Met     []wiki.Word   `json:"met"` // idioms met, not yet saved
}

// CanDuel says why a companion can't duel yet, or nil. The Monkey King
// duels before joining, as he talks over his episodes.
func CanDuel(name string, joined bool) error {
	if !joined && name != episode.Talker {
		return errors.New(name + " hasn't joined the pilgrimage yet; " + episode.Talker + " will duel any time.")
	}
	return nil
}

// NewDuel starts a duel with a companion; its opening is the companion's
// first move (IdiomMove with an empty chain).
func NewDuel(with string, now time.Time) *Duel {
	return &Duel{With: with, Lives: DuelLives, Session: model.Session{StartedAt: now, Type: "duel"}}
}

// DuelFourNote is what a typed idiom of the wrong length is told.
const DuelFourNote = "A 成语 here has four characters."

// ErrNotFour is DuelFourNote as an error.
var ErrNotFour = errors.New("a 成语 here has four characters")

// DuelAttempt is the idiom the learner typed, its Chinese only, and whether
// it has the four characters to be played (see DuelFourNote).
func DuelAttempt(s string) (string, bool) {
	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			b.WriteRune(r)
		}
	}
	return b.String(), len([]rune(b.String())) == 4
}

// Opening reports whether the duel waits for the companion's first idiom.
func (d *Duel) Opening() bool { return len(d.Chain) == 0 }

// Failed notes that the referee couldn't be reached; nothing changes.
func (d *Duel) Failed(err error) { d.Note = "Couldn't reach Claude: " + err.Error() }

// Apply takes the referee's answer to attempt (or to a hint, or to the
// opening): a miss costs a life; a link raises the bond (not after a hint)
// and the companion answers, or is stumped. A duel that ends is saved
// (see Finish). Errors from the store are returned once the duel has moved.
func (d *Duel) Apply(store *wiki.Store, turn claude.IdiomTurn, attempt string, hint bool, now time.Time) error {
	var errs []error
	switch {
	case hint:
		if turn.Reply.Text != "" {
			d.Hint = &turn.Reply
		}
	case d.Opening():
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
		d.record(played.Text, true)
		d.meet(played)
		d.Chain = append(d.Chain, played.Text)
		if d.Hint == nil {
			if _, err := store.AddTalkBond(d.With, 1, now); err != nil {
				errs = append(errs, err)
			}
		}
		d.Hint, d.Note = nil, turn.Note
		if turn.Reply.Text == "" {
			d.Won, d.Over = true, true
			d.Note = d.With + " is stumped!"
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
	}
	return errors.Join(errs...)
}

func (d *Duel) record(idiom string, right bool) {
	d.Session.Items = append(d.Session.Items, model.SessionItem{CardID: "idiom:" + idiom, UserAnswer: idiom, Correct: right})
	d.Session.CardsTotal++
	if right {
		d.Session.CardsCorrect++
	}
}

func (d *Duel) meet(i claude.Idiom) {
	if i.Text != "" {
		d.Met = append(d.Met, wiki.Word{Chinese: i.Text, Pinyin: i.Pinyin, Meaning: i.Meaning})
	}
}

// Finish saves the duel: the answers as a study session (each idiom pays
// once a day), the idioms met as review words, and a win's reward. Apply
// calls it when the duel ends; call it once more only for a duel left
// before it was over. What can't be saved is kept, so calling it again
// saves only that.
func (d *Duel) Finish(store *wiki.Store, now time.Time) error {
	var errs []error
	if len(d.Session.Items) > 0 {
		if d.Session.EndedAt.IsZero() {
			d.Session.EndedAt = now.Add(time.Second)
		}
		if err := store.WriteSession(d.Session); err != nil {
			errs = append(errs, err)
		} else {
			d.Session.Items = nil
		}
	}
	if len(d.Met) > 0 {
		if _, err := store.AddIdioms(d.Met, now); err != nil {
			errs = append(errs, err)
		} else {
			d.Met = nil
		}
	}
	if d.Won && !d.Paid {
		if err := store.Earn(wiki.Wallet{Tongqian: DuelWinPay}); err != nil {
			errs = append(errs, err)
		} else {
			d.Paid = true
		}
	}
	return errors.Join(errs...)
}

// Saved says Finish has nothing left to save.
func (d *Duel) Saved() bool {
	return len(d.Session.Items) == 0 && len(d.Met) == 0 && (!d.Won || d.Paid)
}
