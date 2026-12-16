package road

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The day's events and the region's crossing: an event is met by one of
// its choices, which may pay or charge 铜钱 and moves the trail's supplies
// and the party's health (halved harm when forewarned). A crossing is an
// event too, made from the obstacle's condition today (see Move); once a
// way across is chosen (ChooseCrossing) the party is on the far side for
// good, saved with what it paid.

// pickEvent may bring an event at the end of a day (roll as for Walked).
func (w Walk) pickEvent(roll func() int) *journey.Event {
	if orRandom(roll)() >= journey.EventChance {
		return nil
	}
	if e, ok := journey.PickEvent(w.Region.Region.Terrain, w.Members, fresh()); ok {
		return &e
	}
	return nil
}

// ErrUnpaid is Choose's answer when the purse can't pay for a choice:
// nothing came of it. An event is still met; a crossing is not crossed, and
// is chosen again.
var ErrUnpaid = errors.New("not enough 铜钱 to pay")

// Choose meets event e by its choice i: it puts the outcome into the trail
// (halved and the warning spent when forewarned) and saves it together
// with the 铜钱 paid or taken. It returns what the choice changed, in
// short; when the purse can't pay, nothing comes of it: it says so, with
// ErrUnpaid. On any other error, the store's, nothing has changed and it
// can be chosen again.
func (w *Walk) Choose(e journey.Event, i int) (string, error) { return w.choose(e, i, false) }

// ChooseCrossing is Choose for the region's crossing: the way across saves
// the party as crossed, on the far side, in the same write as what it
// paid, so a restart before walking on doesn't charge it again. Cross then
// moves the walk there.
func (w *Walk) ChooseCrossing(e journey.Event, i int) (string, error) { return w.choose(e, i, true) }

func (w *Walk) choose(e journey.Event, i int, cross bool) (string, error) {
	if i < 0 || i >= len(e.Choices) {
		return "", fmt.Errorf("no choice %d of %d", i, len(e.Choices))
	}
	o := e.Choices[i].Outcome
	trail := w.Trail
	trail.Health, trail.Morale = maps.Clone(trail.Health), maps.Clone(trail.Morale)
	spared := false
	if trail.Forewarned {
		if o, spared = journey.Forewarn(o); spared {
			trail.Forewarned = false // the warning is spent on this danger
		}
	}
	trail.Apply(o, w.Members)
	save := func() error { return w.Store.SaveTrailPaying(trail, o.Coins) }
	if cross {
		if !slices.Contains(trail.Crossed, w.Region.Region.ID) {
			trail.Crossed = append(slices.Clone(trail.Crossed), w.Region.Region.ID)
		}
		at := w.Region.CrossAt
		save = func() error {
			return w.Store.SaveCrossing(trail, o.Coins, wiki.Place{Region: w.Region.Region.ID, X: at.X, Y: at.Y})
		}
	}
	switch err := save(); {
	case errors.Is(err, wiki.ErrCantAfford):
		return "Not enough 铜钱 to pay: nothing comes of it.", ErrUnpaid
	case err != nil:
		return "", err
	}
	w.Trail = trail
	effect := EffectText(o)
	if spared {
		effect += " (forewarned: harm halved)"
	}
	return effect, nil
}

// EffectText says what an outcome changed: "斋饭 +12 · health -4".
func EffectText(o journey.Outcome) string {
	var parts []string
	add := func(label string, v int) {
		if v != 0 {
			parts = append(parts, fmt.Sprintf("%s %+d", label, v))
		}
	}
	add("斋饭", o.Food)
	add("水", o.Water)
	add("铜钱", o.Coins)
	who := "party"
	if o.Who != "" {
		who = o.Who
	}
	add(who+" health", o.Health)
	add(who+" morale", o.Morale)
	if len(parts) == 0 {
		return "Nothing changes."
	}
	return strings.Join(parts, " · ")
}

// Cross puts the walk on the far side of the region's obstacle, as
// ChooseCrossing saved it.
func (w *Walk) Cross() {
	if !w.HasCrossed() {
		w.Trail.Crossed = append(w.Trail.Crossed, w.Region.Region.ID)
	}
	w.Pos = w.Region.CrossAt
}
