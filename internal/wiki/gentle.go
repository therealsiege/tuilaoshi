package wiki

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A gentle start. A card with a saved schedule (reviewed in the game, or
// moved out of the way by the level check) keeps it. Every other card is
// new: it waits in line, easiest first, and the next few join the reviews
// each day, as many as the new-words setting allows (plus any the learner
// studies ahead). A page's own schedule frontmatter no longer makes a
// card due, so a fresh install starts with a day's new words, not the
// whole wiki. Mac and iPhone share this rule through DueItems and
// StudyCards.

// keptPerDay is how many overdue cards KeepPageReviews brings due a day.
const keptPerDay = 100

// StudyAheadStep is how many more new words studying ahead adds to today.
const StudyAheadStep = 10

// NewWordsToday is how the day's new words stand.
type NewWordsToday struct {
	Allowance int // new words allowed today: the setting plus any studied ahead
	Learned   int // new words first reviewed today
	Left      int // new words still to learn today
	Waiting   int // new words not yet learned, today's included
}

// StudyCards returns the cards being studied: every card with a saved
// schedule, and today's new cards, marked New and due today with no
// schedule of their own. The rest of the deck waits its turn.
func (s *Store) StudyCards(now time.Time) ([]model.Card, error) {
	studied, waiting, today, err := s.splitDeck(now)
	if err != nil {
		return nil, err
	}
	return append(studied, waiting[:today.Left]...), nil
}

// StudyPool is StudyCards topped up from the waiting new cards to at
// least n, for a battle that needs that many words to ask about.
func (s *Store) StudyPool(now time.Time, n int) ([]model.Card, error) {
	studied, waiting, today, err := s.splitDeck(now)
	if err != nil {
		return nil, err
	}
	take := min(len(waiting), max(today.Left, n-len(studied)))
	return append(studied, waiting[:take]...), nil
}

// Deck is every card as the gentle start sees it: the studied cards on
// their saved schedules, and every other card new, in learning order. A
// card looked up here to be reviewed starts a new word afresh, not from
// its page's frontmatter.
func (s *Store) Deck(now time.Time) ([]model.Card, error) {
	studied, waiting, _, err := s.splitDeck(now)
	return append(studied, waiting...), err
}

// NewToday reports how today's new words stand.
func (s *Store) NewToday(now time.Time) (NewWordsToday, error) {
	_, _, today, err := s.splitDeck(now)
	return today, err
}

// StudyAhead lets n more new words join today's reviews.
func (s *Store) StudyAhead(n int, now time.Time) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	if n <= 0 {
		return nil
	}
	rec, err := s.readStudy()
	if err != nil {
		return err
	}
	if day := now.Format(dateFmt); rec.AheadDay != day {
		rec.AheadDay, rec.Ahead = day, 0
	}
	rec.Ahead += n
	return s.writeStudy(rec)
}

// splitDeck sorts the cards into those with a saved schedule and the new
// ones in the order they are learned, and works out today's allowance.
// today.Left is never more than len(waiting).
func (s *Store) splitDeck(now time.Time) (studied, waiting []model.Card, today NewWordsToday, err error) {
	cards, err := s.DrillableCards()
	if err != nil {
		return nil, nil, today, err
	}
	schedules, err := s.readSchedules()
	if err != nil {
		return nil, nil, today, err
	}
	for _, c := range cards {
		if _, ok := schedules[c.ID]; ok {
			studied = append(studied, c)
			continue
		}
		// New: no schedule but the one the game gives it.
		c.New, c.Introduced, c.LastReviewed, c.ReviewInterval = true, time.Time{}, time.Time{}, 0
		c.NextReview = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		waiting = append(waiting, c)
	}
	ranks, err := s.newRanks(studied, waiting)
	if err != nil {
		return nil, nil, today, err
	}
	slices.SortStableFunc(waiting, func(a, b model.Card) int { return ranks.of(a) - ranks.of(b) })

	set, err := s.Settings()
	if err != nil {
		return nil, nil, today, err
	}
	rec, err := s.readStudy()
	if err != nil {
		return nil, nil, today, err
	}
	today.Allowance = set.NewWords
	if rec.AheadDay == now.Format(dateFmt) {
		today.Allowance += rec.Ahead
	}
	if today.Learned, err = s.firstReviewedToday(now); err != nil {
		return nil, nil, today, err
	}
	today.Waiting = len(waiting)
	today.Left = min(max(today.Allowance-today.Learned, 0), len(waiting))
	return studied, waiting, today, nil
}

// firstReviewedToday counts the new words learned today: cards whose first
// review was today and had no interval before it. A card marked known or
// kept from its page has a schedule but no review yet, and its first review
// is no new word.
func (s *Store) firstReviewedToday(now time.Time) (int, error) {
	db, err := s.progress()
	if err != nil {
		return 0, err
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var n int
	// A card's first review is the one with no answer before it by the
	// clock: stamps carry different offsets, so they don't compare as text.
	err = db.QueryRow(`SELECT count(*) FROM reviews r
		WHERE r.interval_was = 0 AND julianday(r.at) >= julianday(?)
		AND NOT EXISTS (SELECT 1 FROM reviews p WHERE p.card_id = r.card_id
			AND (julianday(p.at) < julianday(r.at) OR (julianday(p.at) = julianday(r.at) AND p.id < r.id)))`,
		start.Format(time.RFC3339)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("new words today: %w", err)
	}
	return n, nil
}

// starterPages are learned first, in this order: the words an English
// speaker meeting Chinese wants on day one.
var starterPages = []string{"vocabulary/greetings.md", "vocabulary/first-words.md", "vocabulary/numbers.md", "vocabulary/family.md"}

// Pages the learner chose words for: kept from a reading, or from their
// own frequency list. Their words come before the rest.
var chosenPages = []string{sentencePage, frequencyPage}

// newRank orders the new cards: the words of the chapter being played (see
// course.go), words the learner chose, then by HSK
// level (HSK1 first, unlevelled last), the starter pages leading HSK1,
// then vocabulary before characters before grammar. Ties keep the wiki's
// order, which keeps a page's words in its table's order.
type newRank struct {
	level map[string]int
	order map[string]int // card ID -> its place, for the cards chapters move
}

func (s *Store) newRanks(studied, waiting []model.Card) (newRank, error) {
	pages, err := s.ListPages()
	if err != nil {
		return newRank{}, err
	}
	order, err := s.courseOrder(studied, waiting)
	if err != nil {
		return newRank{}, err
	}
	r := newRank{level: make(map[string]int, len(pages)), order: order}
	for _, p := range pages {
		r.level[p.Path] = levelRank(p.Level)
	}
	return r, nil
}

func (r newRank) of(c model.Card) int {
	if n, ok := r.order[c.ID]; ok {
		return n
	}
	page, _, _ := strings.Cut(c.ID, "#")
	if slices.Contains(chosenPages, page) {
		return 0
	}
	rank := r.level[page] * 100
	if i := slices.Index(starterPages, page); i >= 0 {
		return rank + i
	}
	switch c.Type {
	case model.CardVocabulary:
		return rank + 10
	case model.CardCharacter:
		return rank + 20
	}
	return rank + 30
}

// levelRank reads "HSK3" as 3; anything else (unlevelled, "advanced") as 7.
func levelRank(level string) int {
	if len(level) == 4 && strings.HasPrefix(level, "HSK") && level[3] >= '1' && level[3] <= '6' {
		return int(level[3] - '0')
	}
	return 7
}

// KeepPageReviews saves, as the game's own schedule, every card whose page
// frontmatter says it was reviewed (tutoring sessions write last_reviewed)
// and which has no saved schedule yet. The gentle start ignores page
// frontmatter, so without this a wiki studied outside the game would start
// over at a day's new words. It is a one-time step for that wiki, run from
// the Mac; the iPhone's bundled wiki never runs it. It returns how many
// cards it kept. Cards already overdue are spread over the coming days,
// keptPerDay a day from today, so the history doesn't arrive as one pile.
func (s *Store) KeepPageReviews(now time.Time) (int, error) {
	cards, err := s.DrillableCards()
	if err != nil {
		return 0, err
	}
	schedules, err := s.readSchedules()
	if err != nil {
		return 0, err
	}
	db, err := s.progress()
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	n, overdue := 0, 0
	for _, c := range cards {
		if _, ok := schedules[c.ID]; ok || c.LastReviewed.IsZero() {
			continue
		}
		introduced := c.Introduced
		if introduced.IsZero() {
			introduced = c.LastReviewed
		}
		// A page with no interval keeps one day, so its first review in the
		// game logs a studied card's interval, not a new word's 0 (#889).
		c.ReviewInterval = max(c.ReviewInterval, 1)
		if c.NextReview.IsZero() {
			c.NextReview = c.LastReviewed.AddDate(0, 0, c.ReviewInterval)
		}
		next := c.NextReview
		if c.IsDue(now) { // by calendar day, as DueItems reads it
			next = now.AddDate(0, 0, overdue/keptPerDay)
			overdue++
		}
		if _, err := tx.Exec(`INSERT INTO schedules (card_id, introduced, last_reviewed, review_interval, next_review) VALUES (?, ?, ?, ?, ?)`,
			c.ID, FormatDate(introduced), FormatDate(c.LastReviewed), c.ReviewInterval, FormatDate(next)); err != nil {
			return 0, err
		}
		n++
	}
	return n, tx.Commit()
}
