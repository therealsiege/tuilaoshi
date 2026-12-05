package town

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// A riddle whose tries are used up ends unpaid even when it is guessed
// right after: the third miss is saved before the riddle is ended, and
// when ending it failed the screen let the player guess again, which used
// to pay.
func TestARiddleOutOfTriesPaysNothing(t *testing.T) {
	s, tw := store(t, 0), changan(t)
	for i := 0; i < journey.RiddleTries; i++ {
		if _, err := s.MissRiddle(tw.ID, day); err != nil {
			t.Fatal(err)
		}
	}
	solved, err := FinishRiddle(s, tw, day, true)
	if err != nil {
		t.Fatal(err)
	}
	if solved || purse(t, s) != 0 {
		t.Errorf("guessed after %d misses: solved %v, paid %d; want unsolved and unpaid", journey.RiddleTries, solved, purse(t, s))
	}
	if _, note, err := NextRiddle(s, tw, day); err != nil || note == "" {
		t.Errorf("the riddle should be over for today: %q %v", note, err)
	}
}
