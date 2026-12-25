package wiki

import "github.com/therealsiege/tuilaoshi/internal/model"

// CourseChapter is the words a chapter of the journey teaches, by card ID,
// in the order they are taught (see journey.Course).
type CourseChapter struct {
	Number int
	Cards  []string
}

// lastRank puts a card behind every other new one.
const lastRank = 10_000

// courseOrder places the new cards the journey's chapters move. The words
// of the chapter being played come first, in order: a chapter teaches until
// the one after it is won, so the learner who wins it early still gets the
// rest of its words. A second card of a word already studied (the wiki has
// two pages for many characters) goes last, so a word just learned doesn't
// come back as new.
func (s *Store) courseOrder(studied, waiting []model.Card) (map[string]int, error) {
	if len(s.Course) == 0 {
		return nil, nil
	}
	cleared, err := s.ClearedStages()
	if err != nil {
		return nil, err
	}
	taught, first := map[string]bool{}, map[string]int{}
	n := 0
	for _, ch := range s.Course {
		_, past := cleared[ch.Number+1]
		for _, id := range ch.Cards {
			taught[id] = true
			if !past {
				first[id] = n - lastRank // before every other card
				n++
			}
		}
	}
	words, known := map[string]bool{}, map[string]bool{} // the chapters' words; those studied
	for _, cards := range [][]model.Card{studied, waiting} {
		for _, c := range cards {
			if taught[c.ID] {
				words[c.Chinese] = true
			}
		}
	}
	for _, c := range studied {
		known[c.Chinese] = true
	}
	order := map[string]int{}
	for _, c := range waiting {
		if words[c.Chinese] && known[c.Chinese] {
			order[c.ID] = lastRank
		} else if at, ok := first[c.ID]; ok {
			order[c.ID] = at
		}
	}
	return order, nil
}

// Record is the scribe's record of this journey: the line written for each
// chapter won.
func (s *Store) Record() (map[int]string, error) {
	rec, err := s.readJourney()
	return rec.Record, err
}

// WriteRecord writes a chapter's line in the record, once.
func (s *Store) WriteRecord(chapter int, line string) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil || rec.Record[chapter] != "" {
		return err
	}
	if rec.Record == nil {
		rec.Record = map[int]string{}
	}
	rec.Record[chapter] = line
	return s.writeJourney(rec)
}
