package wiki

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A page whose name isn't ASCII moves its words' cards too: the prefix
// is measured in characters, as SQLite reads it, not in bytes.
func TestMoveCardsOfANonASCIIPage(t *testing.T) {
	s := NewStore(t.TempDir())
	s.Progress = t.TempDir()
	defer s.Close() //nolint:errcheck // a test's store
	old, now := "private/courses/x/grammar/l1-03-2-是-de.md", "private/courses/x/grammar/l1-03-2-shi4-de.md"
	for _, id := range []string{old, old + "#的"} {
		c := model.Card{ID: id}
		if err := s.RecordReview(&c, model.DiffGood, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.MoveCards(old, now); err != nil {
		t.Fatal(err)
	}
	got, err := s.Scheduled()
	if err != nil {
		t.Fatal(err)
	}
	if !got[now] || !got[now+"#的"] || got[old] || got[old+"#的"] {
		t.Errorf("scheduled %v: want both cards under %s", got, now)
	}
}
