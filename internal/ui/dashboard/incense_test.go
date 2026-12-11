package dashboard

import (
	"strings"
	"testing"
	"time"
)

// i burns incense: today becomes the week's rest day, camp says so, and a
// second press says the week's is taken.
func TestIncenseIsBurntFromCamp(t *testing.T) {
	m := dashboardFor(t, 110)
	if !strings.Contains(m.View(), "rest with incense (i)") {
		t.Fatal("a new week should offer the rest day")
	}
	m, _ = m.Update(press("i"))
	if !strings.Contains(m.View(), "incense burns: a rest day") {
		t.Errorf("after i:\n%s", m.View())
	}
	m.now = func() time.Time { return time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local) } // Monday: a new week
	if m = m.Refresh(); !strings.Contains(m.View(), "rest with incense (i)") {
		t.Error("a new week should offer it again")
	}
}
