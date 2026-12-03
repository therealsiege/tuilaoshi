package journey

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func earned(t *testing.T, s State, name string) bool {
	t.Helper()
	for _, a := range s.Achievements {
		if a.Name == name {
			return a.Earned
		}
	}
	t.Fatalf("no achievement %q", name)
	return false
}

// Every answer counts toward the review achievements: Century Club comes
// with the hundredth.
func TestCenturyClubComesWithTheHundredthReview(t *testing.T) {
	dir := t.TempDir()
	page := "---\ntype: character\nlevel: HSK1\n---\n# 书\n\n**Pinyin**: shū\n**Meaning**: book\n"
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "characters", "shu1.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	store := wiki.NewStore(dir)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards %v %v", cards, err)
	}
	c := cards[0]
	at := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	for i := 1; i <= 100; i++ {
		if err := store.RecordReview(&c, model.DiffGood, at); err != nil {
			t.Fatal(err)
		}
		if i == 99 || i == 100 {
			s, err := Calculate(store)
			if err != nil {
				t.Fatal(err)
			}
			if got := earned(t, s, "Century Club"); got != (i == 100) {
				t.Errorf("after %d reviews Century Club earned = %v", i, got)
			}
		}
	}
}
