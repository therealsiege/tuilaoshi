package input

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A character whose page gives several readings is offered under each.
func TestACharacterIsFoundByEachOfItsReadings(t *testing.T) {
	d := NewFromCards([]model.Card{
		{Chinese: "龘", Pinyin: "dá/tà"},
		{Chinese: "解", Pinyin: "jiě (solve/understand) / jiè (escort) / xiè (surname)"},
	})
	has := func(key, char string) bool {
		for _, c := range d.Lookup(key) {
			if c.Char == char {
				return true
			}
		}
		return false
	}
	for _, c := range []struct{ key, char string }{{"da", "龘"}, {"ta", "龘"}, {"jie", "解"}, {"xie", "解"}} {
		if !has(c.key, c.char) {
			t.Errorf("%s not offered for %q", c.char, c.key)
		}
	}
}
