package app

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A rank lost (a mastered word failed, so fewer are mastered) is no
// breakthrough to celebrate.
func TestLosingARankIsNotCelebrated(t *testing.T) {
	m := Model{store: uitest.Wiki(t, nil), prevRank: 1, prevLevel: 1}
	m.checkCelebrations()
	if m.celebration != nil {
		t.Errorf("celebrated falling back to 凡人: %+v", m.celebration)
	}
	if m.prevRank != 0 {
		t.Errorf("rank kept at %d; a rank won back should be celebrated again", m.prevRank)
	}
}

// A level reached with a rank is in that rank's celebration; the next
// visit, with nothing new, celebrates nothing (#658).
func TestLevelWithARankIsNotCelebratedLater(t *testing.T) {
	m := Model{store: uitest.Wiki(t, nil), prevRank: -1, prevLevel: 0}
	m.checkCelebrations()
	if m.celebration == nil {
		t.Fatal("no celebration for the rank reached")
	}
	m.celebration, m.celebrationTTL = nil, 0
	m.checkCelebrations()
	if m.celebration != nil {
		t.Errorf("celebrated on a visit with nothing new: %+v", m.celebration)
	}
}
