package fight

import (
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Battles on the road (a tribulation, or a clan met on wild ground) carry
// the pilgrim's wounds in and out, and losing one means waking at the last
// town passed with half HP. Sparring at camp is practice: full HP, a
// rematch after a loss, and no tribulation cleared.

// ApplyWounds starts a road battle at the HP the pilgrim has left.
func ApplyWounds(store *wiki.Store, b *rpg.Battle) error {
	place, err := store.Place()
	if err != nil {
		return err
	}
	b.Player.HP = max(b.Player.MaxHP-place.Wounds, 1)
	return nil
}

// KeepWounds saves the HP lost when a road battle ends or is fled.
func KeepWounds(store *wiki.Store, b *rpg.Battle) error {
	return store.SetWounds(b.Player.MaxHP - b.Player.HP)
}

// Fall ends a lost road battle: the companions carry the pilgrim back to
// the last town passed in the region (or its start) to wake with half HP.
func Fall(store *wiki.Store, b *rpg.Battle) error {
	place, err := store.Place()
	if err == nil {
		if i := journey.RegionByID(place.Region); i >= 0 {
			rm := journey.BuildMap(i)
			wake := rm.Start
			for p := range rm.Towns {
				if p.X >= place.X && (wake == rm.Start || p.X < wake.X) {
					wake = p // the nearest town back east
				}
			}
			err = store.SetPlace(wiki.Place{Region: place.Region, X: wake.X, Y: wake.Y})
		}
	}
	if err == nil {
		err = store.SetWounds(b.Player.MaxHP / 2)
	}
	return err
}
