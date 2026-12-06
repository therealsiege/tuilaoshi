package mobile

import (
	"sync"
	"testing"
)

// The app calls the engine from many tasks at once: camp refreshing while
// a card is rated, the road drawn while a town is open. Run under the race
// detector (make race), this catches a Core method that touches its state
// without c.mu, and every call must still succeed.
func TestTheEngineTakesOverlappingCalls(t *testing.T) {
	c := townCore(t, 100)
	calls := map[string]func() error{
		"Camp":     func() error { _, err := c.Camp(); return err },
		"Road":     func() error { _, err := c.Road(); return err },
		"Towns":    func() error { _, err := c.Towns(); return err },
		"Town":     func() error { _, err := c.Town("changan"); return err },
		"Progress": func() error { _, err := c.Progress(); return err },
		"Trail":    func() error { _, err := c.Trail(); return err },
		"Review":   func() error { _, err := c.Review("characters/shu1.md", 2); return err },
		"DueCards": func() error { _, err := c.DueCards(10); return err },
		"Settings": func() error { _, err := c.Settings(); return err },
		"Quest":    func() error { _, err := c.OpenQuest("changan", "changan-baker"); return err },
		// A step may be refused (blocked ground): what matters is that it
		// races with nothing.
		"Step": func() error {
			_, _ = c.Step(1, 0)  //nolint:errcheck // a refused step is fine here
			_, _ = c.Step(-1, 0) //nolint:errcheck // likewise
			return nil
		},
		// Likewise a stage may not be open to start: it reads the road
		// Step moves.
		"StartStage": func() error {
			_, _ = c.StartStage() //nolint:errcheck // a refused start is fine here
			return nil
		},
	}
	var wg sync.WaitGroup
	for range 6 {
		for name, call := range calls {
			wg.Go(func() {
				if err := call(); err != nil {
					t.Errorf("%s: %v", name, err)
				}
			})
		}
	}
	wg.Wait()
}
