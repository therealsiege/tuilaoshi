package phonetic

import "testing"

// Members that don't carry their family's component, by family (#901).
var notInFamily = map[string][]string{
	"成": {"程"}, // 禾 + 呈
	"非": {"飞"}, // no 非 in 飞 or 飛
}

func TestFamiliesHoldOnlyCharactersWithTheComponent(t *testing.T) {
	for comp, bad := range notInFamily {
		f := Lookup(comp)
		if f == nil {
			t.Fatalf("no %s family", comp)
		}
		for _, m := range f.Members {
			for _, b := range bad {
				if m.Hanzi == b {
					t.Errorf("%s is in the %s family but has no %s", b, comp, comp)
				}
			}
		}
	}
}

// No family lists the same character twice, or itself as a member.
func TestFamiliesHaveNoRepeats(t *testing.T) {
	for _, f := range Families() {
		seen := map[string]bool{f.Component: true}
		for _, m := range f.Members {
			if seen[m.Hanzi] {
				t.Errorf("%s family repeats %s", f.Component, m.Hanzi)
			}
			seen[m.Hanzi] = true
		}
	}
}
