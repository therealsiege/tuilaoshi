package mobile

import (
	"sync"
	"testing"
)

// Saving the settings while a card is rated races with nothing: the
// scheduler SaveSettings applies is read by Review at the same time. Run
// under the race detector (go test -race ./mobile).
func TestSavingSettingsWhileReviewingRacesWithNothing(t *testing.T) {
	c := townCore(t, 100)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			sched := "classic"
			if i%2 == 0 {
				sched = "fsrs"
			}
			if err := c.SaveSettings(`{"speech":true,"effects":true,"toneColours":true,"reviewChunk":20,"newWords":10,"difficulty":"adaptive","scheduler":"` + sched + `"}`); err != nil {
				t.Errorf("SaveSettings: %v", err)
			}
		})
		wg.Go(func() {
			if _, err := c.Review("characters/shu1.md", 2); err != nil {
				t.Errorf("Review: %v", err)
			}
		})
	}
	wg.Wait()
}
