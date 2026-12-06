package mobile

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// The app's UI tests (-boss-first) open a boss stage on its demon, so a
// boss's written question can be reached without winning its soldiers.
func TestBossFirstOpensAStageOnItsDemon(t *testing.T) {
	fixFight(t)
	c, _ := openRoadIn(t, wordsWiki(t, journey.TribulationAt(8).Unlock), t.TempDir())
	if err := c.ReachStage(8); err != nil {
		t.Fatal(err)
	}
	c.BossFirst(true)
	b := must[battleState](t)(c.StartStage())
	if b.Stage == nil || !b.Stage.Boss || b.Question == nil || b.Question.Mode != "write" {
		t.Fatalf("stage 8 opened on its demon: stage %+v, question %+v", b.Stage, b.Question)
	}
}
