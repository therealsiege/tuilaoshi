// Package radical is the radical explorer's content, shared by the Mac's
// radical families screen and the phone's: common radicals (部首), what
// each means, the characters built from it, and the mnemonic story of
// each character where the game has one.
package radical

import "github.com/therealsiege/tuilaoshi/internal/mnemonic"

// Group holds a radical and its family of example characters.
type Group struct {
	Radical  string // e.g. "氵"
	Name     string // e.g. "water"
	Chinese  string // e.g. "三点水"
	Strokes  int
	Examples []string // e.g. ["河", "海", "湖", "洗", "流"]
}

// Groups returns the radical families, in the explorer's order.
func Groups() []Group {
	out := make([]Group, len(groups))
	copy(out, groups)
	return out
}

// Find is the family of a radical, and whether there is one.
func Find(r string) (Group, bool) {
	for _, g := range groups {
		if g.Radical == r {
			return g, true
		}
	}
	return Group{}, false
}

// Part is a component of a character and what it means.
type Part struct {
	Part     string `json:"part"`
	Meaning  string `json:"meaning"`
	Position string `json:"position"` // left, right, top, bottom, enclosure, inside
}

// Mnemonic is the story tying a character's parts to its meaning, as the
// drill tells it, and the parts; empty when the game has none for it.
func Mnemonic(char string) (story string, parts []Part) {
	d, ok := mnemonic.Lookup(char)
	if !ok {
		return "", nil
	}
	for _, c := range d.Components {
		parts = append(parts, Part{c.Part, c.Meaning, c.Position})
	}
	return d.Story, parts
}
