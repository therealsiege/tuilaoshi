package forge

import (
	"math/rand"
	"slices"
	"testing"
)

// A seeded tray is the same every time: the decoys' pool doesn't follow
// the map's order, which changes from one call to the next.
func TestASeededTrayIsTheSameEachTime(t *testing.T) {
	comps := map[string][]string{
		"明": {"日", "月"}, "好": {"女", "子"}, "林": {"木", "木"}, "休": {"亻", "木"},
		"江": {"氵", "工"}, "想": {"相", "心"}, "们": {"亻", "门"}, "问": {"门", "口"},
	}
	first := Tray([]string{"日", "月"}, Pool(comps), rand.New(rand.NewSource(7)))
	for range 20 {
		if got := Tray([]string{"日", "月"}, Pool(comps), rand.New(rand.NewSource(7))); !slices.Equal(got, first) {
			t.Fatalf("tray %v, then %v, from the same seed", first, got)
		}
	}
}
