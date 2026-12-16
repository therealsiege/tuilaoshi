package stats

import (
	"fmt"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The daily goal is the one the daily bonus pays at (#849): a day with
// fewer answers isn't shown as having met it.
func TestTheDailyGoalIsTheBonusGoal(t *testing.T) {
	var m Model
	m.daily = wiki.DailyStats{CardsReviewed: wiki.DailyGoal - 1}
	out := uitest.Plain(m.renderStreak())
	if want := fmt.Sprintf("Daily goal: %d/%d cards", wiki.DailyGoal-1, wiki.DailyGoal); !strings.Contains(out, want) {
		t.Errorf("want %q in:\n%s", want, out)
	}
}
