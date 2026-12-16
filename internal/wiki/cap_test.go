package wiki

import (
	"fmt"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A passing review never shortens an interval, even at the year's cap,
// where the spread could pull it back below where it was.
func TestAPassingReviewAtTheCapNeverShortens(t *testing.T) {
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	for _, d := range []model.DrillDifficulty{model.DiffHard, model.DiffGood, model.DiffEasy} {
		for _, was := range []int{300, 340, maxInterval} {
			for i := 0; i < 100; i++ {
				id := fmt.Sprint("card", i)
				if got := classicInterval(was, d, id, now); got < min(was+1, maxInterval) {
					t.Fatalf("%s at %d days rated %v: %d", id, was, d, got)
				}
			}
		}
	}
}

// Under FSRS too: a passing review whose own target is the cap doesn't
// come back sooner than the interval it had.
func TestAnFSRSReviewAtTheCapNeverShortens(t *testing.T) {
	now := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 100; i++ {
		c := model.Card{ID: fmt.Sprint("card", i), ReviewInterval: maxInterval, LastReviewed: now.AddDate(0, 0, -maxInterval)}
		mem := fsrsMemory{Stability: 2000, Difficulty: 3}
		updateSRS(&c, model.DiffGood, now, &mem, true)
		if c.ReviewInterval < maxInterval {
			t.Fatalf("%s at the cap rated good under FSRS: %d", c.ID, c.ReviewInterval)
		}
	}
}
