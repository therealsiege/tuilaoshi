package model

import "testing"

func TestMixModePicksEveryModeAndSkipsSentenceWithoutOne(t *testing.T) {
	seen := map[DrillMode]bool{}
	for i := range len(MixModes) {
		seen[MixMode(func(int) int { return i }, true)] = true
	}
	if len(seen) != 4 {
		t.Errorf("modes picked: %v", seen)
	}
	last := func(n int) int { return n - 1 }
	if m := MixMode(last, false); m == ModeSentence || m != ModeListening {
		t.Errorf("no sentence, yet %s", m)
	}
}
