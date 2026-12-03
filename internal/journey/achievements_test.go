package journey

import (
	"fmt"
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

// charWiki is a wiki of n character pages.
func charWiki(t *testing.T, n int) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		page := fmt.Sprintf("---\ntype: character\nlevel: HSK1\n---\n# %c\n\n**Pinyin**: zì\n**Meaning**: word %d\n", rune(0x4e00+i), i)
		if err := os.WriteFile(filepath.Join(dir, "characters", fmt.Sprintf("c%02d.md", i)), []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return wiki.NewStore(dir)
}

// masterAll masters every character in a wiki of n, the first answered
// "again" once on the way.
func masterAll(t *testing.T, n int) State {
	t.Helper()
	store := charWiki(t, n)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) != n {
		t.Fatalf("%d cards %v", len(cards), err)
	}
	at := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	for i := range cards {
		c := cards[i]
		if i == 0 {
			if err := store.RecordReview(&c, model.DiffAgain, at); err != nil {
				t.Fatal(err)
			}
		}
		for c.ReviewInterval < 7 {
			if err := store.RecordReview(&c, model.DiffEasy, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	s, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	if s.Counts.Mastered != n {
		t.Fatalf("mastered %d, want %d", s.Counts.Mastered, n)
	}
	return s
}

// No Leech: fifty characters mastered, none ever forgotten; one forgotten
// on the way doesn't count.
func TestNoLeechNeedsFiftyCharactersNeverForgotten(t *testing.T) {
	if earned(t, masterAll(t, NoLeechMastered), "No Leech") {
		t.Error("earned with one of the fifty forgotten on the way")
	}
	if !earned(t, masterAll(t, NoLeechMastered+1), "No Leech") {
		t.Error("fifty never forgotten, one forgotten: not earned")
	}
}

// Perfect Day: twenty reviews in a day, none forgotten.
func TestPerfectDayIsTwentyReviewsNoneForgotten(t *testing.T) {
	store := charWiki(t, 1)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := cards[0]
	day := func(d, n int, missLast bool) {
		for i := range n {
			r := model.DiffGood
			if missLast && i == n-1 {
				r = model.DiffAgain
			}
			if err := store.RecordReview(&c, r, time.Date(2026, 11, d, 9, i, 0, 0, time.Local)); err != nil {
				t.Fatal(err)
			}
		}
	}
	day(1, PerfectDayReviews-1, false) // too few
	day(2, PerfectDayReviews, true)    // one forgotten
	s, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	if earned(t, s, "Perfect Day") {
		t.Error("earned without a perfect day")
	}
	day(3, PerfectDayReviews, false)
	if s, err = Calculate(store); err != nil || !earned(t, s, "Perfect Day") {
		t.Errorf("twenty right in a day: not earned (%v)", err)
	}
}

// Iron Rod to Needle: fifty reviews of one character.
func TestIronRodIsFiftyReviewsOfOneCharacter(t *testing.T) {
	store := charWiki(t, 1)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := cards[0]
	for i := 1; i <= IronRodReviews; i++ {
		if err := store.RecordReview(&c, model.DiffGood, time.Date(2026, 11, 1+i%20, 10, 0, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
		if i == IronRodReviews-1 || i == IronRodReviews {
			s, err := Calculate(store)
			if err != nil {
				t.Fatal(err)
			}
			if got := earned(t, s, "Iron Rod to Needle"); got != (i == IronRodReviews) {
				t.Errorf("after %d reviews earned = %v", i, got)
			}
		}
	}
}
