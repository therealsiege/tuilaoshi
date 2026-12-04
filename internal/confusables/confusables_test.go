package confusables

import (
	"strings"
	"testing"
)

// The keys say which way the middle stroke of 由, 甲 and 申 leaves the box:
// up out of 由, down out of 甲.
func TestTheBoxCharactersKeysPointTheRightWay(t *testing.T) {
	want := map[string][2]string{"由": {"above", "below"}, "甲": {"below", "above"}} // the way out, and not the other
	for _, p := range Pairs() {
		for _, c := range p.Chars {
			if w, ok := want[c.Hanzi]; ok && p.Category == "visual" {
				if !strings.Contains(c.Key, w[0]) || strings.Contains(c.Key, w[1]) {
					t.Errorf("%s: key %q, want its stroke %s the box", c.Hanzi, c.Key, w[0])
				}
				delete(want, c.Hanzi)
			}
		}
	}
	if len(want) > 0 {
		t.Errorf("not found: %v", want)
	}
}
