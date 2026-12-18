package mobile

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// An errand's reward that fails to save on the last turn is paid by the
// next thing said, and reopening the errand carries on with it (#484).
func TestAnErrandRewardThatFailedToSaveIsPaidOnThePhone(t *testing.T) {
	c := townCore(t, 0)
	srv := claudetest.New(t)
	e := decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan"))
	var ids []string
	for _, p := range e.Points {
		ids = append(ids, p.ID)
	}
	c.visit.errand.Turns = journey.ErrandTurns - 1
	restore := failSaves(t, c)
	srv = claudetest.New(t, "好的！\nEN: Fine!\nDONE: "+strings.Join(ids, ", "))
	if _, err := c.ErrandSay(srv.URL, "tok", "changan", "我们要……"); err == nil {
		t.Fatal("a reward that wasn't saved said nothing")
	}
	restore()
	if e = decode[errandView](t)(c.StartErrand(srv.URL, "tok", "changan")); e.Over || e.Finished {
		t.Fatalf("reopened an owed errand as over: %+v", e)
	}
	e = decode[errandView](t)(c.ErrandSay(srv.URL, "tok", "changan", "谢谢"))
	if w, err := c.store.Wallet(); err != nil || !e.Finished || w.Tongqian != e.Reward {
		t.Errorf("tried again: finished %v, purse %+v %v", e.Finished, w, err)
	}
}
