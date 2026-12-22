package wiki

import (
	"errors"
	"fmt"
	"time"
)

// AskAlms records asking for alms in a town today; it reports false when
// alms were already asked there today (a town gives once a day).
func (s *Store) AskAlms(town string, now time.Time) (bool, error) {
	return s.AskAlmsWithTrail(town, now, nil)
}

// AskAlmsWithTrail is AskAlms that also stores the trail (the food the
// alms gave) in the same write, so neither is saved without the other.
// A nil trail leaves it as it is.
func (s *Store) AskAlmsWithTrail(town string, now time.Time, trail any) (bool, error) {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return false, err
	}
	day := now.Format(dateFmt)
	if rec.Alms[town] == day {
		return false, nil
	}
	if rec.Alms == nil {
		rec.Alms = map[string]string{}
	}
	rec.Alms[town] = day
	if trail != nil {
		if err := rec.Trail.Encode(trail); err != nil {
			return false, fmt.Errorf("encode trail: %w", err)
		}
	}
	return true, s.writeJourney(rec)
}

// AlmsAsked reports whether alms were asked in a town today.
func (s *Store) AlmsAsked(town string, now time.Time) (bool, error) {
	rec, err := s.readJourney()
	return rec.Alms[town] == now.Format(dateFmt), err
}

// TakeMaterial removes one of a material from the pack, for trading.
func (s *Store) TakeMaterial(id string) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	if rec.Materials[id] < 1 {
		return ErrMissingMaterials
	}
	rec.Materials[id]--
	if rec.Materials[id] == 0 {
		delete(rec.Materials, id)
	}
	return s.writeJourney(rec)
}

// DiaryEntry is a day's entry in the travel diary, written in Chinese at
// camp and graded 0-2.
type DiaryEntry struct {
	Date     string `yaml:"date"`
	Day      int    `yaml:"day"` // the day on the trail
	Text     string `yaml:"text"`
	Score    int    `yaml:"score"`
	Feedback string `yaml:"feedback,omitempty"`
}

// Diary returns the journey's travel diary, oldest first.
func (s *Store) Diary() ([]DiaryEntry, error) {
	rec, err := s.readJourney()
	return rec.Diary, err
}

// DiaryWritten reports whether now's entry is in the diary. An entry dated
// a little ahead counts too: it was written where it was already tomorrow
// (before flying west, or by an iPhone that kept UTC days), and a second
// one now would put the diary out of order and leave two of one date. A
// date further ahead is a clock that was wrong, and closes nothing.
func DiaryWritten(entries []DiaryEntry, now time.Time) bool {
	if len(entries) == 0 {
		return false
	}
	last := entries[len(entries)-1].Date
	return last >= now.Format(dateFmt) && last <= now.AddDate(0, 0, 2).Format(dateFmt)
}

// WriteDiary adds an entry to the travel diary.
func (s *Store) WriteDiary(e DiaryEntry) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	rec.Diary = append(rec.Diary, e)
	return s.writeJourney(rec)
}

// ErrDiaryWritten is returned when the entry's day is already in the diary.
var ErrDiaryWritten = errors.New("today's diary entry is written; write the next one tomorrow")

// WriteDiaryWithTrail adds an entry to the travel diary and stores the
// journey's trail state in one write, so neither is kept without the other.
// An entry whose day is already in the diary (kept by another send while
// this one was graded) is refused with ErrDiaryWritten, and nothing is saved.
func (s *Store) WriteDiaryWithTrail(e DiaryEntry, trail any) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	day, err := time.ParseInLocation(dateFmt, e.Date, time.Local)
	if err != nil {
		return fmt.Errorf("diary entry date %q: %w", e.Date, err)
	}
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	if DiaryWritten(rec.Diary, day) {
		return ErrDiaryWritten
	}
	rec.Diary = append(rec.Diary, e)
	if err := rec.Trail.Encode(trail); err != nil {
		return fmt.Errorf("encode trail: %w", err)
	}
	return s.writeJourney(rec)
}

// Offered reports whether an offering was made at a town's temple today.
func (s *Store) Offered(town string, now time.Time) (bool, error) {
	rec, err := s.readJourney()
	return rec.Offered[town] == now.Format(dateFmt), err
}

// SaveOffering records today's offering at a town's temple with the trail
// it lifts and its price taken from the purse, in one write, so none is
// saved without the rest; or returns ErrCantAfford.
func (s *Store) SaveOffering(trail any, town string, now time.Time, price int) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	if rec.Coins.Tongqian < price {
		return ErrCantAfford
	}
	rec.Coins.Tongqian -= price
	if err := rec.Trail.Encode(trail); err != nil {
		return fmt.Errorf("encode trail: %w", err)
	}
	if rec.Offered == nil {
		rec.Offered = map[string]string{}
	}
	rec.Offered[town] = now.Format(dateFmt)
	return s.writeJourney(rec)
}
