package journey

import "testing"

func TestTheJourneyLogCountsWhatWasMet(t *testing.T) {
	s := State{Bosses: []Boss{{Name: "黑熊精", Defeated: true}, {Name: "黄风怪"}}, Lore: buildLore(10)}
	if d := s.Defeated(); !d["黑熊精"] || d["黄风怪"] || len(d) != 1 {
		t.Errorf("defeated %v", d)
	}
	n := 0
	for _, e := range content.Lore {
		if e.Tribulation <= 10 {
			n++
		}
	}
	if got := s.LoreUnlocked(); got != n || n == 0 || n == len(content.Lore) {
		t.Errorf("%d passages unlocked by tribulation 10, want %d of %d", got, n, len(content.Lore))
	}
}
