package mobile

import (
	"strings"
	"testing"
)

func TestAGatePassThatIsntSavedIsTriedAgain(t *testing.T) {
	c := beforeTheLair(t)
	step(t, c, -1, 0)
	run := onProgress(t, c)
	for round := 0; round < 5; round++ {
		ps := inOrder(c)
		for _, p := range ps[:len(ps)-1] {
			must[*roadGate](t)(c.LayTile(p))
		}
		if round == 4 {
			run(`CREATE TRIGGER full_i BEFORE INSERT ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
			run(`CREATE TRIGGER full_u BEFORE UPDATE ON docs BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
		}
		_, err := c.LayTile(ps[len(ps)-1])
		if round < 4 && err != nil {
			t.Fatal(err)
		}
		if round == 4 && err == nil {
			t.Fatal("the last tile laid with saves failing gave no error")
		}
	}
	if c.walk.GatePassed() {
		t.Fatal("the lair opened on a pass that wasn't saved")
	}
	if _, err := c.Gate(); err == nil {
		t.Error("the gate with saves still failing gave no error")
	}
	if _, err := c.WalkOn(); err == nil || c.gate == nil {
		t.Errorf("walking on with saves still failing: %v, gate %v", err, c.gate)
	}
	run(`DROP TRIGGER full_i`)
	run(`DROP TRIGGER full_u`)
	if g := must[*roadGate](t)(c.Gate()); !g.Passed || !c.walk.GatePassed() {
		t.Fatalf("the gate once saves work: %+v, lair open %v", g, c.walk.GatePassed())
	}
	if on := must[stepOutcome](t)(c.WalkOn()); !strings.HasPrefix(on.Text, "The gate stands open") {
		t.Errorf("walking on: %+v", on)
	}
	c.forgetRoad()
	if rm := must[roadMap](t)(c.Road()); rm.Gate == nil || !rm.Gate.Passed {
		t.Errorf("the gate on the road after reloading: %+v", rm.Gate)
	}
}
