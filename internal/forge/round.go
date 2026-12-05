package forge

import (
	"errors"
	"math/rand"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Batch is how many characters a round of the forge works on.
const Batch = 12

// Round is a round of the forge, as the Mac's screen and the phone play
// it: up to Batch characters still being learned, each shown by its sound
// and meaning while the learner picks its parts from a tray. Each
// character forged pays like other recall (once a day, through a study
// session) and, when fresh, yields a material by its radical's element.
type Round struct {
	Comps    map[string][]string // the cached decompositions
	Radicals map[string]string   // character -> radical, from the wiki
	Queue    []model.Card        // characters to forge; after Start, those with usable parts
	Missing  []string            // characters picked whose parts aren't cached yet
	Cur      int
	Tray     []string
	Picked   []int // tray indices, in the order picked
	Struck   bool  // the current character has been forged (right or not)
	Right    bool
	Paid     map[string]bool // cards already paying fresh this round
	Loot     []string        // materials earned this round

	session model.Session
	rng     *rand.Rand
}

// NewRound picks a round's characters from the learner's cards (those keep
// allows; nil keeps all) and notes which need their parts asked for.
func NewRound(store *wiki.Store, rng *rand.Rand, now time.Time, keep func(model.Card) bool) (Round, error) {
	cards, cardsErr := store.DrillableCards()
	pages, pagesErr := store.ListPages()
	comps, compErr := store.Components()
	if comps == nil {
		comps = map[string][]string{}
	}
	r := Round{Comps: comps, Radicals: journey.RadicalIndex(pages), Paid: map[string]bool{},
		session: model.Session{StartedAt: now, Type: "forge"}, rng: rng}
	if keep != nil {
		var kept []model.Card
		for _, c := range cards {
			if keep(c) {
				kept = append(kept, c)
			}
		}
		cards = kept
	}
	r.Queue = Targets(cards, Batch, rng)
	for _, c := range r.Queue {
		if _, ok := comps[c.Chinese]; !ok {
			r.Missing = append(r.Missing, c.Chinese)
		}
	}
	return r, errors.Join(cardsErr, pagesErr, compErr)
}

// AddParts caches decompositions fetched for the missing characters.
func (r *Round) AddParts(store *wiki.Store, parts map[string][]string) error {
	if err := store.SaveComponents(parts); err != nil {
		return err
	}
	for ch, p := range parts {
		r.Comps[ch] = p
	}
	r.Missing = nil
	return nil
}

// Start keeps the characters with usable parts and lays out the first;
// false when there is nothing to forge.
func (r *Round) Start() bool {
	var ready []model.Card
	for _, c := range r.Queue {
		if Forgeable(c.Chinese, r.Comps[c.Chinese]) {
			ready = append(ready, c)
		}
	}
	r.Queue, r.Cur = ready, 0
	if len(ready) == 0 {
		return false
	}
	r.lay()
	return true
}

func (r *Round) lay() {
	r.Tray = Tray(r.Parts(), Pool(r.Comps), r.rng)
	r.Picked, r.Struck, r.Right = nil, false, false
}

// Card is the character being forged.
func (r *Round) Card() model.Card { return r.Queue[r.Cur] }

// Parts are the current character's parts.
func (r *Round) Parts() []string { return r.Comps[r.Card().Chinese] }

// Pick adds the tray's part at i to the parts picked.
func (r *Round) Pick(i int) {
	if !r.Struck && i >= 0 && i < len(r.Tray) {
		r.Picked = append(r.Picked, i)
	}
}

// Undo takes the last part picked back.
func (r *Round) Undo() {
	if !r.Struck && len(r.Picked) > 0 {
		r.Picked = r.Picked[:len(r.Picked)-1]
	}
}

// PickedParts are the parts picked, in order.
func (r *Round) PickedParts() []string {
	var out []string
	for _, i := range r.Picked {
		out = append(out, r.Tray[i])
	}
	return out
}

// Strike forges the parts picked and records the answer; a fresh right
// answer earns the character's material. Nothing picked, nothing struck.
func (r *Round) Strike(store *wiki.Store, now time.Time) {
	if r.Struck || len(r.Picked) == 0 {
		return
	}
	c := r.Card()
	picked := r.PickedParts()
	r.Right, r.Struck = Forged(r.Parts(), picked), true
	r.session.Items = append(r.session.Items, model.SessionItem{CardID: c.ID, UserAnswer: strings.Join(picked, "+"), Correct: r.Right})
	r.session.CardsTotal++
	if !r.Right {
		return
	}
	r.session.CardsCorrect++
	if paid, err := store.PaidToday(c.ID, now); err == nil && !paid && !r.Paid[c.ID] {
		r.Paid[c.ID] = true
		r.Loot = append(r.Loot, Material(r.Radicals[c.Chinese]))
	}
}

// Earned is the material the character just forged yielded, or "".
func (r *Round) Earned() string {
	if n := len(r.Loot); r.Struck && r.Right && n > 0 && r.Paid[r.Card().ID] {
		return r.Loot[n-1]
	}
	return ""
}

// Next goes on to the next character; false when the round is done.
func (r *Round) Next() bool {
	if r.Cur+1 >= len(r.Queue) {
		return false
	}
	r.Cur++
	r.lay()
	return true
}

// End saves the round's answers as a study session (paying for fresh
// recall) and the materials earned. Each is saved once: a second End saves
// only what the first couldn't.
func (r *Round) End(store *wiki.Store, now time.Time) error {
	if len(r.session.Items) > 0 {
		r.session.EndedAt = now.Add(time.Second)
		if err := store.WriteSession(r.session); err != nil {
			return err
		}
		r.session.Items = nil
	}
	if err := store.AddMaterials(r.Loot); err != nil {
		return err
	}
	r.Loot = nil
	return nil
}
