package wiki

import (
	"fmt"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// What the review history tells: the words that keep slipping, what is
// coming due, how much is remembered, and when to hold back new words.

// HardWordLapses is how many misses make a word a hard word (a leech).
const HardWordLapses = 6

// Backlog limits: new frequency words wait while more than PauseDue
// studied words are due, or while the last few days' new words are still
// unseen (PauseUnseenDays of them).
const (
	PauseDue        = 100
	PauseUnseenDays = 3
)

// HardWord is a card missed HardWordLapses times or more.
type HardWord struct {
	CardID string
	Lapses int
}

// HardWords returns the hard words, most missed first, of the cards the
// wiki still has.
func (s *Store) HardWords() ([]HardWord, error) {
	ids, err := s.cardIDs()
	if err != nil {
		return nil, err
	}
	db, err := s.progress()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT card_id, lapses FROM schedules WHERE lapses >= ? ORDER BY lapses DESC, card_id`, HardWordLapses)
	if err != nil {
		return nil, fmt.Errorf("hard words: %w", err)
	}
	defer rows.Close() //nolint:errcheck // read-only
	var words []HardWord
	for rows.Next() {
		var w HardWord
		if err := rows.Scan(&w.CardID, &w.Lapses); err != nil {
			return nil, err
		}
		if ids[w.CardID] {
			words = append(words, w)
		}
	}
	return words, rows.Err()
}

// DueForecast counts the studied words (reviewed in the game at least
// once, and still in the wiki) due on each of the next days: [0] is today
// with anything overdue, and any with no date, which the reviews count as
// due (Card.IsDue).
func (s *Store) DueForecast(now time.Time, days int) ([]int, error) {
	if days <= 0 {
		return nil, nil
	}
	ids, err := s.cardIDs()
	if err != nil {
		return nil, err
	}
	db, err := s.progress()
	if err != nil {
		return nil, err
	}
	out := make([]int, days)
	rows, err := db.Query(`SELECT card_id, next_review FROM schedules`)
	if err != nil {
		return nil, fmt.Errorf("forecast: %w", err)
	}
	defer rows.Close() //nolint:errcheck // read-only
	today := now.Format(dateFmt)
	for rows.Next() {
		var id, next string
		if err := rows.Scan(&id, &next); err != nil {
			return nil, err
		}
		if !ids[id] {
			continue
		}
		if next <= today { // "" too: no date is due
			out[0]++
			continue
		}
		for d := 1; d < days; d++ {
			if next == now.AddDate(0, 0, d).Format(dateFmt) {
				out[d]++
				break
			}
		}
	}
	return out, rows.Err()
}

// Retention is how many reviews in the last days were remembered.
func (s *Store) Retention(now time.Time, days int) (right, total int, err error) {
	db, err := s.progress()
	if err != nil {
		return 0, 0, err
	}
	since := now.AddDate(0, 0, -days).Format(time.RFC3339)
	err = db.QueryRow(`SELECT count(*), coalesce(sum(rating > 0), 0) FROM reviews WHERE julianday(at) >= julianday(?)`, since).Scan(&total, &right)
	return right, total, err
}

// Scheduled is the set of cards with a schedule the game saved; the rest
// are new, whatever their page's frontmatter says.
func (s *Store) Scheduled() (map[string]bool, error) {
	schedules, err := s.readSchedules()
	ids := make(map[string]bool, len(schedules))
	for id := range schedules {
		ids[id] = true
	}
	return ids, err
}

// reviewed reports which cards have a saved schedule.
func (s *Store) reviewed() (map[string]bool, error) {
	schedules, err := s.readSchedules()
	seen := make(map[string]bool, len(schedules))
	for id, sch := range schedules {
		seen[id] = sch.LastReviewed != ""
	}
	return seen, err
}

// NewWordsPaused says why new frequency words are waiting, or "" when
// they aren't: too many studied words due, or too many new words unseen.
func (s *Store) NewWordsPaused(perDay int, now time.Time) (string, error) {
	due, err := s.DueForecast(now, 1)
	if err != nil {
		return "", err
	}
	if due[0] > PauseDue {
		return fmt.Sprintf("%d studied words are due", due[0]), nil
	}
	cards, err := s.DrillableCards()
	if err != nil {
		return "", err
	}
	seen, err := s.reviewed()
	if err != nil {
		return "", err
	}
	unseen := 0
	for _, c := range cards {
		if FrequencyPage(c.ID) && !seen[c.ID] {
			unseen++
		}
	}
	if perDay > 0 && unseen > PauseUnseenDays*perDay {
		return fmt.Sprintf("%d new words are still unseen", unseen), nil
	}
	return "", nil
}

// ReviewsBetween is how many reviews from one time up to another were
// remembered, of how many.
func (s *Store) ReviewsBetween(from, to time.Time) (right, total int, err error) {
	db, err := s.progress()
	if err != nil {
		return 0, 0, err
	}
	err = db.QueryRow(`SELECT count(*), coalesce(sum(rating > 0), 0) FROM reviews WHERE julianday(at) >= julianday(?) AND julianday(at) < julianday(?)`,
		from.Format(time.RFC3339), to.Format(time.RFC3339)).Scan(&total, &right)
	return right, total, err
}

// ReviewCount is how many answers have been given in the game, every one
// recorded in the progress file.
func (s *Store) ReviewCount() (int, error) {
	db, err := s.progress()
	if err != nil {
		return 0, err
	}
	var n int
	err = db.QueryRow(`SELECT count(*) FROM reviews`).Scan(&n)
	return n, err
}

// LapsedCards is every card answered "again" at least once.
func (s *Store) LapsedCards() (map[string]bool, error) {
	db, err := s.progress()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT card_id FROM schedules WHERE lapses > 0`)
	if err != nil {
		return nil, fmt.Errorf("lapsed cards: %w", err)
	}
	defer rows.Close() //nolint:errcheck // read-only
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// Habits are what the review log says about when and how the learner
// studies, read in the learner's zone.
type Habits struct {
	PerfectDay     bool // a day of PerfectMin or more reviews, none answered "again"
	NightOwl       bool // a review from midnight to 04:00
	EarlyBird      bool // a review from 04:00 to 06:00
	WeekendWarrior bool // reviews on the Saturday and the Sunday of one weekend
	MostOneChar    int  // the most reviews of any one character card
}

// ReviewHabits reads Habits from every review, placing each on the clock
// in loc; perfectMin is the reviews a perfect day needs.
func (s *Store) ReviewHabits(perfectMin int, loc *time.Location) (Habits, error) {
	var h Habits
	db, err := s.progress()
	if err != nil {
		return h, err
	}
	rows, err := db.Query(`SELECT card_id, at, rating FROM reviews`)
	if err != nil {
		return h, fmt.Errorf("review habits: %w", err)
	}
	defer rows.Close() //nolint:errcheck // read-only
	type day struct{ reviews, missed int }
	days := map[string]*day{}
	perChar := map[string]int{}
	for rows.Next() {
		var id, at string
		var rating int
		if err := rows.Scan(&id, &at, &rating); err != nil {
			return h, err
		}
		t, err := time.Parse(time.RFC3339, at)
		if err != nil {
			continue // a stamp that can't be placed on the clock
		}
		t = t.In(loc)
		key := t.Format(dateFmt)
		if days[key] == nil {
			days[key] = &day{}
		}
		days[key].reviews++
		if rating == int(model.DiffAgain) {
			days[key].missed++
		}
		h.NightOwl = h.NightOwl || t.Hour() < 4
		h.EarlyBird = h.EarlyBird || (t.Hour() >= 4 && t.Hour() < 6)
		if strings.HasPrefix(id, "characters/") {
			perChar[id]++
			h.MostOneChar = max(h.MostOneChar, perChar[id])
		}
	}
	if err := rows.Err(); err != nil {
		return h, err
	}
	for key, d := range days {
		h.PerfectDay = h.PerfectDay || (d.reviews >= perfectMin && d.missed == 0)
		if t, err := time.ParseInLocation(dateFmt, key, loc); err == nil && t.Weekday() == time.Saturday {
			h.WeekendWarrior = h.WeekendWarrior || days[t.AddDate(0, 0, 1).Format(dateFmt)] != nil
		}
	}
	return h, nil
}
