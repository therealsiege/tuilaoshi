package forge

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func roundStore(t *testing.T) *wiki.Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "characters")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for ch, rad := range map[string]string{"河": "氵(water)", "林": "木(wood)", "好": "女(woman)"} {
		page := fmt.Sprintf("---\ntype: character\nreview_interval: 1\n---\n\n# %s\n\n- **Character**: %s\n- **Pinyin**: p\n- **Meaning**: m %s\n- **Radical**: %s\n", ch, ch, ch, rad)
		if err := os.WriteFile(filepath.Join(dir, ch+".md"), []byte(page), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return wiki.NewStore(filepath.Dir(dir))
}

// pick picks parts from the tray, which holds each part once: 林's 木 is
// picked twice.
func pick(r *Round, parts []string) {
	for _, p := range parts {
		r.Pick(slices.Index(r.Tray, p))
	}
}

func TestMaterialsThatFailedToSaveAreTriedAgain(t *testing.T) {
	s := roundStore(t)
	r := Round{Loot: []string{"wood"}} // the answers were saved, the materials not
	for range 2 {
		if err := r.End(s, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if mats, err := s.Materials(); err != nil || mats["wood"] != 1 {
		t.Errorf("materials %v %v", mats, err)
	}
}

func TestARoundAsksForMissingPartsThenForgesAndSaves(t *testing.T) {
	s := roundStore(t)
	now := time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local)
	rng := rand.New(rand.NewSource(1))
	r, err := NewRound(s, rng, now, func(c model.Card) bool { return c.Chinese != "好" })
	if err != nil || len(r.Queue) != 2 || len(r.Missing) != 2 {
		t.Fatalf("a round of 河 and 林: %v %v %v", r.Queue, r.Missing, err)
	}
	if err := r.AddParts(s, map[string][]string{"河": {"氵", "可"}, "林": {"木", "木"}}); err != nil {
		t.Fatal(err)
	}
	if !r.Start() || len(r.Tray) == 0 {
		t.Fatal("nothing to forge after the parts came")
	}
	if again, _ := NewRound(s, rng, now, nil); len(again.Missing) != 1 || again.Missing[0] != "好" { //nolint:errcheck // checked above
		t.Errorf("cached parts aren't asked again: %v", again.Missing)
	}

	pick(&r, r.Parts())
	r.Strike(s, now)
	if !r.Struck || !r.Right || r.Earned() == "" {
		t.Fatalf("the right parts: struck %v right %v earned %q (picked %v of %v)", r.Struck, r.Right, r.Earned(), r.PickedParts(), r.Parts())
	}
	r.Pick(0)
	if len(r.Picked) != len(r.Parts()) {
		t.Error("a struck character takes no more parts")
	}
	if !r.Next() {
		t.Fatal("a second character")
	}
	r.Pick(slices.Index(r.Tray, r.Parts()[0]))
	r.Pick(0)
	r.Undo()
	r.Strike(s, now)
	if r.Right || r.Earned() != "" {
		t.Fatalf("one part of two: right %v", r.Right)
	}
	if r.Next() {
		t.Fatal("the round has two characters")
	}
	if err := r.End(s, now); err != nil {
		t.Fatal(err)
	}
	if err := r.End(s, now); err != nil {
		t.Fatal(err)
	}
	w, err := s.Wallet()
	mats, merr := s.Materials()
	if err != nil || merr != nil || w.Tongqian != 1 || len(mats) != 1 {
		t.Errorf("after the round: purse %+v, materials %v (%v %v)", w, mats, err, merr)
	}
}
