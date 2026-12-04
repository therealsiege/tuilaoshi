package radical

import (
	"testing"
	"unicode/utf8"
)

func TestEveryRadicalHasAFamily(t *testing.T) {
	gs := Groups()
	if len(gs) != 30 {
		t.Fatalf("%d radicals; the explorer has 30", len(gs))
	}
	seen := map[string]bool{}
	for _, g := range gs {
		if seen[g.Radical] || g.Name == "" || g.Chinese == "" || g.Strokes <= 0 || len(g.Examples) == 0 {
			t.Errorf("radical %+v is repeated or incomplete", g)
		}
		seen[g.Radical] = true
		for _, e := range g.Examples {
			if utf8.RuneCountInString(e) != 1 {
				t.Errorf("%s's example %q isn't one character", g.Radical, e)
			}
		}
	}
	gs[0].Name = "changed"
	if Groups()[0].Name == "changed" {
		t.Error("Groups hands out its own slice")
	}
	if g, ok := Find("氵"); !ok || g.Name != "water" {
		t.Errorf("Find 氵: %+v %v", g, ok)
	}
	if _, ok := Find("x"); ok {
		t.Error("Find x found a radical")
	}
}

func TestMnemonicsTellTheParts(t *testing.T) {
	story, parts := Mnemonic("好")
	if story == "" || len(parts) != 2 || parts[0].Part != "女" || parts[0].Meaning != "woman" {
		t.Errorf("好: %q %+v", story, parts)
	}
	if story, parts := Mnemonic("龘"); story != "" || parts != nil {
		t.Error("a character without a mnemonic has none")
	}
}
