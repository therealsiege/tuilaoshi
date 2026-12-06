package wiki

import (
	"testing"
	"time"
)

// A riddle's misses are kept until it is finished, then cleared for the
// town's next riddle; another day starts from none (#481).
func TestRiddleMissesLastUntilTheRiddleEnds(t *testing.T) {
	s := newTestStore(t)
	day := time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)
	for want := 1; want <= 2; want++ {
		if n, err := s.MissRiddle("changan", day); err != nil || n != want {
			t.Fatalf("miss %d: %d %v", want, n, err)
		}
	}
	if n, err := s.RiddleMisses("changan", day); err != nil || n != 2 {
		t.Fatalf("misses read back: %d %v", n, err)
	}
	if n, err := s.RiddleMisses("gao-village", day); err != nil || n != 0 {
		t.Errorf("another town has %d misses (%v)", n, err)
	}
	if n, err := s.RiddleMisses("changan", day.AddDate(0, 0, 1)); err != nil || n != 0 {
		t.Errorf("the next day has %d misses (%v)", n, err)
	}
	if err := s.FinishRiddle("changan", day, Wallet{}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RiddleMisses("changan", day); err != nil || n != 0 {
		t.Errorf("a finished riddle left %d misses for the next (%v)", n, err)
	}
}
