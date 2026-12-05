package radicals

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/mnemonic"
)

// Every example whose parts the mnemonic stories know carries its family's
// radical: 拿 is 合 over 手 (手字底), no example of 扌 提手旁 (#832).
func TestEveryExampleCarriesItsRadical(t *testing.T) {
	for _, g := range defaultRadicals() {
		for _, ch := range g.Examples {
			d, ok := mnemonic.Lookup(ch)
			if !ok {
				continue
			}
			has := false
			for _, c := range d.Components {
				has = has || c.Part == g.Radical
			}
			if !has {
				t.Errorf("%s lists %s, made of %v", g.Radical, ch, d.Components)
			}
		}
	}
}
