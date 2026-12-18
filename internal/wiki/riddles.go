package wiki

import (
	"strings"
	"time"
)

// RiddlesDone is how many of a town's lantern riddles were finished today
// (solved, or the answer shown).
func (s *Store) RiddlesDone(town string, now time.Time) (int, error) {
	rec, err := s.readJourney()
	return rec.Riddles[town+"@"+now.Format(dateFmt)], err
}

// RiddleMisses is how many wrong guesses the riddle open in a town today
// has had, so leaving it and coming back gives no fresh tries.
func (s *Store) RiddleMisses(town string, now time.Time) (int, error) {
	rec, err := s.readJourney()
	return rec.RiddleMisses[town+"@"+now.Format(dateFmt)], err
}

// MissRiddle counts a wrong guess at the riddle open in a town today and
// returns how many it has had.
func (s *Store) MissRiddle(town string, now time.Time) (int, error) {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return 0, err
	}
	today := "@" + now.Format(dateFmt)
	rec.RiddleMisses = onlyToday(rec.RiddleMisses, today)
	rec.RiddleMisses[town+today]++
	return rec.RiddleMisses[town+today], s.writeJourney(rec)
}

// FinishRiddle counts one of a town's riddles finished today and pays for
// it; its misses are cleared for the next riddle, and earlier days' counts
// are dropped.
func (s *Store) FinishRiddle(town string, now time.Time, pay Wallet) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	today := "@" + now.Format(dateFmt)
	rec.Riddles = onlyToday(rec.Riddles, today)
	rec.Riddles[town+today]++
	if rec.RiddleMisses != nil {
		delete(rec.RiddleMisses, town+today)
		if len(rec.RiddleMisses) == 0 {
			rec.RiddleMisses = nil
		}
	}
	rec.Coins.Tongqian += pay.Tongqian
	rec.Coins.Yuanbao += pay.Yuanbao
	return s.writeJourney(rec)
}

// onlyToday drops the counts of earlier days (keys ending in another
// "@day"), making the map if there is none.
func onlyToday(counts map[string]int, today string) map[string]int {
	for k := range counts {
		if !strings.HasSuffix(k, today) {
			delete(counts, k)
		}
	}
	if counts == nil {
		counts = map[string]int{}
	}
	return counts
}
