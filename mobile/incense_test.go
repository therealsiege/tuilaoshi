package mobile

import (
	"strings"
	"testing"
	"time"
)

func TestIncenseIsBurntOnceAWeek(t *testing.T) {
	c := openCore(t)
	if r := decode[restDay](t)(c.RestDay()); r.Today || r.Taken != "" {
		t.Fatalf("a new week: %+v", r)
	}
	if r := decode[restDay](t)(c.BurnIncense()); !r.Today || r.Taken == "" {
		t.Errorf("burnt: %+v", r)
	}
	if r := decode[restDay](t)(c.BurnIncense()); !r.Today {
		t.Errorf("burning again today is fine: %+v", r)
	}
	if c.store.Streak(time.Now()) != 1 {
		t.Errorf("a rest day today counts toward the streak: %d", c.store.Streak(time.Now()))
	}
	c2 := openCore(t)
	if _, err := c2.Review("characters/shu1.md", 2); err != nil {
		t.Fatal(err)
	}
	if err := c2.FinishSession("review", time.Now().Add(-60e9).Unix(), `[{"id":"characters/shu1.md","correct":true,"rating":2}]`); err != nil {
		t.Fatal(err)
	}
	if _, err := c2.BurnIncense(); err == nil || !strings.Contains(err.Error(), "studied today") {
		t.Errorf("incense after studying: %v", err)
	}
}
