package model

import "time"

// CardType identifies the source category of a flashcard.
type CardType string

const (
	CardCharacter  CardType = "character"
	CardVocabulary CardType = "vocabulary"
	CardGrammar    CardType = "grammar"
)

// DrillMode determines how the card is presented.
type DrillMode string

const (
	ModeRecognition DrillMode = "recognition" // show Chinese → recall meaning
	ModeProduction  DrillMode = "production"  // show English → produce Chinese
	ModeSentence    DrillMode = "sentence"    // fill in missing word
	ModeListening   DrillMode = "listening"   // hear TTS → type Chinese
)

// DrillDifficulty represents the user's self-assessed difficulty after a drill.
type DrillDifficulty int

const (
	DiffAgain DrillDifficulty = iota // failed, reset interval
	DiffHard                         // correct but difficult
	DiffGood                         // correct, normal
	DiffEasy                         // effortless
)

// Card is a single flashcard derived from a wiki page.
type Card struct {
	ID       string // file path relative to wiki/
	Type     CardType
	Chinese  string
	Pinyin   string
	English  string
	Examples []string // example sentences

	// SRS fields
	Introduced     time.Time
	LastReviewed   time.Time
	ReviewInterval int // days
	NextReview     time.Time
	New            bool // never reviewed in the game: one of today's new words
}

// IsDue reports whether the card is due for review on or before the given date.
func (c Card) IsDue(now time.Time) bool {
	if c.NextReview.IsZero() {
		return true
	}
	// Calendar days, not instants: a stored date reads as midnight UTC, and
	// it is due on that day wherever the learner is.
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	due := time.Date(c.NextReview.Year(), c.NextReview.Month(), c.NextReview.Day(), 0, 0, 0, 0, time.UTC)
	return !due.After(today)
}

// DrillResult holds the Claude evaluation of a single drill answer.
type DrillResult struct {
	Correct    bool
	Feedback   string          // Claude's feedback (Chinese + English)
	Score      int             // 0-5 quality rating
	Difficulty DrillDifficulty // user-selected difficulty grade
}

// EnterRating is the rating enter gives on the rating screen: Good after a
// right answer, Again after a wrong one, so moving on from a miss doesn't
// push the card further out. The keys 1-4 still pick any rating.
func (r DrillResult) EnterRating() DrillDifficulty {
	if r.Correct {
		return DiffGood
	}
	return DiffAgain
}

// EnterHelp is the help line for the rating screen, naming what enter gives.
func (r DrillResult) EnterHelp() string {
	if r.Correct {
		return "  1-4 rate · enter Good · esc back"
	}
	return "  1-4 rate · enter Again · esc back"
}
