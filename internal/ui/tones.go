package ui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

// Tone colours: pinyin is drawn a syllable at a time in its tone's colour
// (first red, second orange, third green, fourth blue, neutral grey), as
// Pleco does, so tones are seen every time a word is. The tone marks stay,
// so nothing is lost without colour. Prefs.ToneColours turns it off.

var toneColours = [5]lipgloss.Color{"#9AA0A6", "#E06C5A", "#E5A84B", "#6FBF73", "#6AA0E0"}

// toneOf maps each marked vowel to its tone.
var toneOf = map[rune]int{}

func init() {
	for tone, vowels := range []string{"āēīōūǖĀĒĪŌŪǕ", "áéíóúǘÁÉÍÓÚǗ", "ǎěǐǒǔǚǍĚǏǑǓǙ", "àèìòùǜÀÈÌÒÙǛ"} {
		for _, v := range vowels {
			toneOf[v] = tone + 1
		}
	}
	for _, i := range []string{"", "b", "p", "m", "f", "d", "t", "n", "l", "g", "k", "h", "j", "q", "x", "zh", "ch", "sh", "r", "z", "c", "s", "y", "w"} {
		for _, f := range strings.Fields("a o e i u v ai ei ao ou an en ang eng ong er ia ie iao iu ian in iang ing iong ua uo uai ui uan un uang ueng ve van vn ue uan") {
			syllables[i+f] = true
		}
	}
}

// syllables are the toneless pinyin syllables, written with v for ü.
var syllables = map[string]bool{}

// plain is a pinyin letter without its tone, lower case, ü as v.
func plain(r rune) rune {
	switch {
	case strings.ContainsRune("āáǎàa", unicode.ToLower(r)):
		return 'a'
	case strings.ContainsRune("ēéěèe", unicode.ToLower(r)):
		return 'e'
	case strings.ContainsRune("īíǐìi", unicode.ToLower(r)):
		return 'i'
	case strings.ContainsRune("ōóǒòo", unicode.ToLower(r)):
		return 'o'
	case strings.ContainsRune("ūúǔùu", unicode.ToLower(r)):
		return 'u'
	case strings.ContainsRune("ǖǘǚǜü", unicode.ToLower(r)):
		return 'v'
	}
	return unicode.ToLower(r)
}

// SplitPinyin splits a pinyin word into syllables, so "xuéxí" gives "xué"
// and "xí". Of the ways to split it, it takes the one with the fewest
// letters left out of a syllable, then the fewest later syllables starting
// with a, o or e (pinyin writes nǚ'ér when ér is meant), then the fewest
// pieces: "kěnéng" is kě néng, not kěn éng. A syllable carries one tone mark
// at most, so "jīè" is jī è. Anything that isn't pinyin is a piece a letter.
func SplitPinyin(word string) []string {
	runes := []rune(word)
	type split struct {
		cost [3]int // letters left out, vowel-first later syllables, pieces
		next int    // where the piece starting here ends
	}
	// best[i] is the best split of runes[i:], worked out from the end.
	best := make([]split, len(runes)+1)
	for i := len(runes) - 1; i >= 0; i-- {
		best[i] = split{cost: [3]int{1 << 30}}
		for j := i + 1; j <= min(len(runes), i+6); j++ {
			cost := best[j].cost
			cost[2]++
			switch {
			case syllable(runes[i:j]):
				if i > 0 && strings.ContainsRune("aoe", plain(runes[i])) {
					cost[1]++
				}
			case j == i+1:
				cost[0]++
			default:
				continue
			}
			if less(cost, best[i].cost) {
				best[i] = split{cost, j}
			}
		}
	}
	var out []string
	for i := 0; i < len(runes); i = best[i].next {
		out = append(out, string(runes[i:best[i].next]))
	}
	return out
}

// syllable reports whether runes are one pinyin syllable with at most one
// tone mark.
func syllable(runes []rune) bool {
	key := make([]rune, 0, len(runes))
	marks := 0
	for _, r := range runes {
		key = append(key, plain(r))
		if _, ok := toneOf[r]; ok {
			marks++
		}
	}
	return marks <= 1 && syllables[string(key)]
}

func less(a, b [3]int) bool {
	for k := range a {
		if a[k] != b[k] {
			return a[k] < b[k]
		}
	}
	return false
}

// Pinyin draws pinyin in tone colours (or in the plain pinyin style when
// tone colours are off).
func Pinyin(s string) string {
	if !Prefs.ToneColours {
		return PinyinStyle.Render(s)
	}
	var b strings.Builder
	for i, word := range strings.Split(s, " ") {
		if i > 0 {
			b.WriteString(" ")
		}
		for _, syl := range SplitPinyin(word) {
			tone := 0
			for _, r := range syl {
				if t, ok := toneOf[r]; ok {
					tone = t
				}
			}
			b.WriteString(lipgloss.NewStyle().Foreground(toneColours[tone]).Italic(true).Render(syl))
		}
	}
	return b.String()
}
