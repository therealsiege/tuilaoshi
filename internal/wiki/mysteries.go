package wiki

import (
	"fmt"
	"time"
)

// MysterySettled reports whether a town's Fiery Eyes mystery was settled
// (a villager accused) today.
func (s *Store) MysterySettled(town string, now time.Time) (bool, error) {
	rec, err := s.readJourney()
	return rec.Mysteries[town] == now.Format(dateFmt), err
}

// SettleMystery records today's accusation in a town and pays the bounty
// (nothing when the demon slipped away).
func (s *Store) SettleMystery(town string, now time.Time, pay Wallet) error {
	return s.SettleMysteryWith(town, now, Settlement{Pay: pay})
}

// Settlement is what an accusation brings, saved with it.
type Settlement struct {
	Pay   Wallet
	Deed  *Deed    // kept for the gazette, when not nil
	Loot  []string // materials put in the pack
	Trail any      // the journey's trail state to store, when not nil
}

// SettleMysteryWith records today's accusation in a town and what it
// brings in one write: a settled mystery can't be accused again, so
// nothing it brings is saved without it, or lost after it.
func (s *Store) SettleMysteryWith(town string, now time.Time, st Settlement) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	if rec.Mysteries == nil {
		rec.Mysteries = map[string]string{}
	}
	rec.Mysteries[town] = now.Format(dateFmt)
	rec.Coins.Tongqian += st.Pay.Tongqian
	rec.Coins.Yuanbao += st.Pay.Yuanbao
	if st.Deed != nil {
		rec.Deeds = append(rec.Deeds, *st.Deed)
	}
	if len(st.Loot) > 0 && rec.Materials == nil {
		rec.Materials = map[string]int{}
	}
	for _, id := range st.Loot {
		rec.Materials[id]++
	}
	if st.Trail != nil {
		if err := rec.Trail.Encode(st.Trail); err != nil {
			return fmt.Errorf("encode trail: %w", err)
		}
	}
	return s.writeJourney(rec)
}
