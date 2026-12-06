package collection

import (
	"strings"
	"testing"
)

// A radical's variant forms are one family, under the side form players
// see most (Clint, #746): 河 (氵) and 泉 (水) are both in 氵's set, and a
// set claimed under an old form's id stays claimed.
func TestVariantFormsAreOneSetAndKeepOldClaims(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md":   charPage("河", "氵 water", "7"),
		"characters/quan2.md": charPage("泉", "水 water", "7"),
		"characters/xin1.md":  charPage("想", "心 heart", "7"),
		"characters/pa4.md":   charPage("怕", "忄 heart", "7"),
		"characters/bo1.md":   charPage("波", "氵 water", "7"),
		"characters/bo1-b.md": charPage("波", "水 water", "7"),
		"journey.yaml":        "cleared: {}\nclaimed: [radical-心]\n",
	})
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	sets := map[string][]string{}
	for _, s := range b.Sets[Characters] {
		sets[s.ID] = s.Members
	}
	if len(sets) != 2 {
		t.Errorf("sets %v: want water and heart only", sets)
	}
	if got := strings.Join(sets["radical-氵"], " "); len(sets["radical-氵"]) != 3 || !strings.Contains(got, "泉") || !strings.Contains(got, "波") {
		t.Errorf("water family %q (sets %v): want 河 泉 波 in one", got, sets)
	}
	if got := strings.Join(sets["radical-忄"], " "); !strings.Contains(got, "想") || !strings.Contains(got, "怕") {
		t.Errorf("heart family %q (sets %v): want 想 and 怕 under 忄", got, sets)
	}
	for i, s := range b.Sets[Characters] {
		if s.ID != "radical-忄" {
			continue
		}
		if _, _, claimed := b.Status(Characters, s); !claimed {
			t.Error("the heart set claimed as radical-心 isn't claimed under 忄")
		}
		if note, _, paid := Claim(store, b, Characters, i); paid {
			t.Errorf("the heart set paid twice: %q", note)
		}
	}
}
