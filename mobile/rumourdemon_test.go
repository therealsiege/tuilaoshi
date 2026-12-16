package mobile

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// UI tests fix which villager is the demon (-rumour-demon), so they know
// whom to accuse (#134); a villager the mystery doesn't have is ignored.
func TestARumourDemonCanBeFixedForUITests(t *testing.T) {
	srv := claudetest.New(t)
	for _, n := range []int{0, 2} {
		c := townCore(t, 0)
		c.SetRumourDemon(n)
		decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan"))
		if got := c.visit.rumour.Demon; got != n {
			t.Errorf("SetRumourDemon(%d): the demon is villager %d", n, got)
		}
	}
	c := townCore(t, 0)
	c.SetRumourDemon(9)
	r := decode[rumourView](t)(c.OpenRumour(srv.URL, "tok", "changan"))
	if d := c.visit.rumour.Demon; d < 0 || d >= len(r.Villagers) {
		t.Errorf("an out-of-range demon %d was kept", d)
	}
}
