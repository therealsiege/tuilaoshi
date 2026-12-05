// Package town is a town on the road west without a screen: the rules of
// its inn, store, temple, notice board, alms, lantern riddles, gate,
// stone, haggling, errands and Fiery Eyes, kept in the wiki's progress.
// The Mac's town screen (internal/ui/world) and the phone (mobile) both
// play by them.
//
// A rule that changes progress returns the note to show the learner and
// any error reading or writing the progress; a note can come back with an
// error, as when a sack was bought but the gazette couldn't record it.
package town

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// ByID finds a town.
func ByID(id string) (journey.Town, bool) {
	for _, t := range journey.Towns() {
		if t.ID == id {
			return t, true
		}
	}
	return journey.Town{}, false
}

// Day is the date a town's once-a-day things are kept under.
func Day(now time.Time) string { return now.Format("2006-01-02") }

// WithTrail loads the party's trail, changes it and saves it.
func WithTrail(s *wiki.Store, change func(*journey.Trail, []string)) error {
	cleared, err := s.ClearedStages()
	if err != nil {
		return err
	}
	t, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return err
	}
	change(&t, members)
	return s.SaveTrail(t)
}

// buy changes the party's trail for what the price pays for, and saves
// the trail and takes the price from the purse in one write, so neither is
// saved without the other. ok is false when the purse is short.
func buy(s *wiki.Store, price int, change func(*journey.Trail, []string)) (ok bool, err error) {
	cleared, err := s.ClearedStages()
	if err != nil {
		return false, err
	}
	t, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return false, err
	}
	change(&t, members)
	switch err := s.SaveTrailPaying(t, -price); {
	case errors.Is(err, wiki.ErrCantAfford):
		return false, nil
	case err != nil:
		return false, err
	}
	return true, nil
}

// Members is how many walk in the party.
func Members(s *wiki.Store) (int, error) {
	n := 0
	err := WithTrail(s, func(_ *journey.Trail, ms []string) { n = len(ms) })
	return n, err
}

// Rest spends a night at the town's inn: the pilgrim's wounds heal, and
// the party's health, spirits and water are restored.
func Rest(s *wiki.Store, t journey.Town) (string, error) {
	price := t.Price(journey.InnPrice)
	cleared, err := s.ClearedStages()
	if err != nil {
		return "", err
	}
	tr, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return "", err
	}
	tr.Restore(members)
	// The coins, the wounds and the party are saved together, so a failed
	// save changes nothing.
	ok, err := s.RestAtInn(price, tr)
	switch {
	case err != nil:
		return "", err
	case !ok:
		return fmt.Sprintf("A room here is %d 铜钱; it heals you and the whole party.", price), nil
	}
	return fmt.Sprintf("The party sleeps at the inn and wakes restored. (-%d 铜钱)", price), nil
}

// Buy buys a bundle of 斋饭 for the road. The price rises by markup
// percent (a wrong measure word, see Purchase). sold is false, with a note
// saying why, when the purse is short.
func Buy(s *wiki.Store, t journey.Town, markup int) (note string, sold bool, err error) {
	price := t.Price(journey.FoodPrice) * (100 + markup) / 100
	food := 0
	ok, err := buy(s, price, func(tr *journey.Trail, _ []string) {
		tr.Food += journey.FoodBundle
		food = tr.Food
	})
	switch {
	case err != nil:
		return "", false, err
	case !ok:
		return fmt.Sprintf("%d 斋饭 cost %d 铜钱 here: not enough in the purse.", journey.FoodBundle, price), false, nil
	}
	return fmt.Sprintf("Bought %d 斋饭 (-%d 铜钱): %d now.", journey.FoodBundle, price, food), true, nil
}

// BuySandals puts new straw sandals on the whole party. The price rises
// by markup percent (a wrong measure word, see Purchase). sold is false,
// with a note saying why, when the purse is short.
func BuySandals(s *wiki.Store, t journey.Town, markup int) (note string, sold bool, err error) {
	members, err := Members(s)
	if err != nil {
		return "", false, err
	}
	price := t.Price(journey.SandalPrice) * members * (100 + markup) / 100
	ok, err := buy(s, price, func(tr *journey.Trail, _ []string) { tr.NewSandals() })
	switch {
	case err != nil:
		return "", false, err
	case !ok:
		return fmt.Sprintf("草鞋 for the party cost %d 铜钱 here: not enough in the purse.", price), false, nil
	}
	return fmt.Sprintf("New straw sandals for everyone (-%d 铜钱): good for %d days of walking.", price, journey.SandalLife), true, nil
}

// Offer makes a temple offering, once a day in each town: the party's
// spirits lift.
func Offer(s *wiki.Store, t journey.Town, now time.Time) (string, error) {
	price := t.Price(journey.OfferingPrice)
	done, err := s.Offered(t.ID, now)
	switch {
	case err != nil:
		return "", err
	case done:
		return "The incense you lit today still burns. Come back tomorrow.", nil
	}
	cleared, err := s.ClearedStages()
	if err != nil {
		return "", err
	}
	tr, members, err := journey.LoadTrail(s, cleared)
	if err != nil {
		return "", err
	}
	tr.Apply(journey.Outcome{Morale: journey.OfferingMorale}, members)
	switch err := s.SaveOffering(tr, t.ID, now, price); {
	case errors.Is(err, wiki.ErrCantAfford):
		return fmt.Sprintf("An offering here is %d 铜钱: not enough in the purse.", price), nil
	case err != nil:
		return "", err
	}
	return fmt.Sprintf("You light incense at the temple (-%d 铜钱). The party's spirits lift.", price), nil
}

// Trade swaps one of the material held most for 斋饭 at the store.
func Trade(s *wiki.Store) (string, error) {
	held, err := s.Materials()
	if err != nil {
		return "", err
	}
	ids := make([]string, 0, len(held))
	for id, n := range held {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return "The storekeeper trades 斋饭 for materials, and your pack is empty: beaten demons drop them.", nil
	}
	slices.SortFunc(ids, func(a, b string) int {
		if held[a] != held[b] {
			return held[b] - held[a]
		}
		return strings.Compare(a, b)
	})
	id := ids[0]
	if err := s.TakeMaterial(id); err != nil {
		return "", err
	}
	food := 0
	err = WithTrail(s, func(tr *journey.Trail, _ []string) {
		tr.Food += journey.Barter
		food = tr.Food
	})
	if err != nil {
		return "", errors.Join(err, s.AddMaterials([]string{id}))
	}
	name := id
	if mat := journey.MaterialByID(id); mat != nil {
		name = mat.Name + " " + mat.English
	}
	return fmt.Sprintf("Traded a %s for %d 斋饭: %d now.", name, journey.Barter, food), nil
}
