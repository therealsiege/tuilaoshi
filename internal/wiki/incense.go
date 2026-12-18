package wiki

import (
	"errors"
	"slices"
	"time"
)

// A rest day: once a week the learner may burn incense (烧香) and rest, and
// the day counts toward the streak as a studied one does. It is taken on
// the day itself; a day already missed is a streak shield's to cover.

// Why incense can't be burnt today.
var (
	ErrRestedThisWeek = errors.New("this week's rest day is taken; incense can be burnt again from Monday")
	ErrStudiedToday   = errors.New("you studied today; the streak is safe without incense")
)

// RestDay is this week's rest day as the learner sees it.
type RestDay struct {
	Today bool   // today is the rest day
	Taken string // the day this week's was taken, YYYY-MM-DD; "" while it is free
}

// weekOf is the Monday of t's week, in t's zone.
func weekOf(t time.Time) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

// RestThisWeek says whether now's week's rest day is taken, and when.
func (s *Store) RestThisWeek(now time.Time) (RestDay, error) {
	rec, err := s.readStudy()
	if err != nil {
		return RestDay{}, err
	}
	monday := weekOf(now)
	for _, d := range rec.Rested {
		t, err := time.ParseInLocation(dateFmt, d, now.Location())
		if err == nil && weekOf(t).Equal(monday) {
			return RestDay{Today: d == now.Format(dateFmt), Taken: d}, nil
		}
	}
	return RestDay{}, nil
}

// BurnIncense makes today, by now, the week's rest day. It is refused when
// this week's is taken, or when today was already studied.
func (s *Store) BurnIncense(now time.Time) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rest, err := s.RestThisWeek(now)
	if err != nil {
		return err
	}
	if rest.Taken != "" {
		if rest.Today {
			return nil // already burning
		}
		return ErrRestedThisWeek
	}
	if s.TodayStats(now).CardsReviewed > 0 {
		return ErrStudiedToday
	}
	rec, err := s.readStudy()
	if err != nil {
		return err
	}
	if today := now.Format(dateFmt); !slices.Contains(rec.Rested, today) {
		rec.Rested = append(rec.Rested, today)
	}
	return s.writeStudy(rec)
}
