// Package pinyin splits tone-marked pinyin into syllables, matches them to
// the characters they spell, and writes them with tone numbers (for file
// names). It knows the shape of syllables, not which character says what:
// that comes from the text's own pinyin or a dictionary of cards.
package pinyin

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// marked maps each tone-marked vowel to its plain letter (v for ü) and tone.
var marked = map[rune]struct {
	base rune
	tone int
}{}

func init() {
	for base, forms := range map[rune]string{'a': "āáǎà", 'e': "ēéěè", 'i': "īíǐì", 'o': "ōóǒò", 'u': "ūúǔù", 'v': "ǖǘǚǜ"} {
		for i, r := range []rune(forms) {
			marked[r] = struct {
				base rune
				tone int
			}{base, i + 1}
			upper := unicode.ToUpper(r)
			marked[upper] = struct {
				base rune
				tone int
			}{unicode.ToUpper(base), i + 1}
		}
	}
	// The syllables with no vowel (嗯 ǹg, 呣 ḿ) carry the mark on n or m;
	// n̄, m̄ and m̀ have no precomposed letter, only combining marks.
	for r, base := range map[rune]rune{'ń': 'n', 'ň': 'n', 'ǹ': 'n', 'ḿ': 'm'} {
		tone := map[rune]int{'ń': 2, 'ň': 3, 'ǹ': 4, 'ḿ': 2}[r]
		marked[r] = struct {
			base rune
			tone int
		}{base, tone}
		marked[unicode.ToUpper(r)] = struct {
			base rune
			tone int
		}{unicode.ToUpper(base), tone}
	}
	marked['ü'] = struct {
		base rune
		tone int
	}{'v', 0}
	marked['Ü'] = struct {
		base rune
		tone int
	}{'V', 0}
}

// combining maps each combining tone mark (as in Unicode NFD, "a" then
// U+030C for ǎ) to its tone.
var combining = map[rune]int{'\u0304': 1, '\u0301': 2, '\u030C': 3, '\u0300': 4}

const diaeresis = '\u0308' // the dots of a combining ü

// HasToneMark reports whether s has a tone-marked vowel (or n or m).
func HasToneMark(s string) bool {
	for _, r := range s {
		if m, ok := marked[r]; (ok && m.tone > 0) || combining[r] > 0 {
			return true
		}
	}
	return false
}

// plain strips a syllable's tone mark, lower-cased with ü as v, and gives
// its tone (0 when unmarked).
func plain(s string) (string, int) {
	var b []rune
	tone := 0
	for _, r := range s {
		if t := combining[r]; t > 0 {
			tone = t
			continue
		}
		if r == diaeresis {
			if n := len(b); n > 0 && b[n-1] == 'u' {
				b[n-1] = 'v'
			}
			continue
		}
		if m, ok := marked[r]; ok {
			r = m.base
			if m.tone > 0 {
				tone = m.tone
			}
		}
		b = append(b, unicode.ToLower(r))
	}
	return string(b), tone
}

var initials = []string{"zh", "ch", "sh", "b", "p", "m", "f", "d", "t", "n", "l", "g", "k", "h", "j", "q", "x", "r", "z", "c", "s", "y", "w"}

var finals = map[string]bool{
	"a": true, "o": true, "e": true, "i": true, "u": true, "v": true, "ai": true, "ei": true, "ao": true, "ou": true,
	"an": true, "en": true, "ang": true, "eng": true, "er": true, "ong": true, "ia": true, "ie": true, "iao": true,
	"iu": true, "ian": true, "in": true, "iang": true, "ing": true, "iong": true, "ua": true, "uo": true, "uai": true,
	"ui": true, "uan": true, "un": true, "uang": true, "ue": true, "ve": true, "van": true, "vn": true,
}

// valid reports whether a plain lower-case string is a pinyin syllable.
func valid(s string) bool {
	if finals[s] {
		// Alone, only a, o and e finals are written bare: i, u and ü ones
		// take y or w (yi, yin, wu, wo, yu), so "in" and "ui" are English.
		return startsWithVowel(s) && s != "ong"
	}
	for _, in := range initials {
		if f, ok := strings.CutPrefix(s, in); ok && finals[f] && f != "er" {
			return true
		}
	}
	return false
}

// interjection reports whether a whole word is one of the syllables with no
// vowel: 嗯 ng and hng, 噷 hm, and 呣 m or 嗯 n, which need their tone mark
// (an unmarked m or n is just a letter).
func interjection(p string, tone int) bool {
	switch p {
	case "ng", "hng", "hm":
		return true
	case "m", "n":
		return tone > 0
	}
	return false
}

func startsWithVowel(s string) bool { return s != "" && strings.ContainsRune("aoe", rune(s[0])) }

// splitWord cuts one written word ("xuésheng", "zhèr") into syllables, the
// fewest that spell it. A syllable inside a word starts with a consonant
// (pinyin writes an apostrophe before a vowel), and a final r is erhua.
// It returns nil when the word isn't pinyin.
func splitWord(word string) []string {
	rs := letters(word)
	pr := make([]rune, len(rs)) // each letter's plain form
	for i, l := range rs {
		p, _ := plain(l)
		pr[i] = []rune(p)[0]
	}
	n := len(rs)
	if p, tone := plain(word); interjection(p, tone) {
		return []string{word}
	}
	best := make([]int, n+1) // fewest syllables for rs[:i], -1 when impossible
	from := make([]int, n+1)
	for i := 1; i <= n; i++ {
		best[i] = -1
		for j := max(0, i-6); j < i; j++ {
			if best[j] < 0 && j > 0 {
				continue
			}
			s := string(pr[j:i])
			ok := valid(s) && (j == 0 || !startsWithVowel(s))
			if !ok && s == "r" && i == n && j > 0 {
				ok = true // erhua
			}
			if ok && (best[i] < 0 || best[j]+1 < best[i]) {
				best[i], from[i] = best[j]+1, j
			}
		}
	}
	if best[n] < 0 {
		return nil
	}
	var out []string
	for i := n; i > 0; i = from[i] {
		out = append([]string{strings.Join(rs[from[i]:i], "")}, out...)
	}
	return out
}

// letters splits a word into its letters, each with the combining marks
// written after it.
func letters(word string) []string {
	var out []string
	for i, r := range word {
		if unicode.Is(unicode.Mn, r) && len(out) > 0 {
			out[len(out)-1] += string(r)
			continue
		}
		out = append(out, word[i:i+utf8.RuneLen(r)])
	}
	return out
}

// Words splits pinyin text into its written words, dropping punctuation;
// an apostrophe or hyphen separates syllables of one word.
func Words(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		_, isMarked := marked[r]
		return !isMarked && !unicode.Is(unicode.Mn, r) && (!unicode.IsLetter(r) || r >= 128)
	})
}

// Syllables splits pinyin text into syllables, keeping their tone marks.
// Words that aren't pinyin (English, numbers) are dropped.
func Syllables(text string) []string {
	var out []string
	for _, w := range Words(text) {
		out = append(out, splitWord(w)...)
	}
	return out
}

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }

// ForHan gives the syllable of each Han character in chinese, in order,
// from the pinyin written for it, or nil when they don't pair up one to
// one (a 儿 may be written as a final r).
func ForHan(chinese, pinyinText string) []string {
	syl := Syllables(pinyinText)
	var han []rune
	for _, r := range chinese {
		if isHan(r) {
			han = append(han, r)
		}
	}
	if len(han) == 0 {
		return nil
	}
	out := make([]string, 0, len(han))
	j := 0
	for k, r := range han {
		if j >= len(syl) {
			return nil
		}
		s := syl[j]
		nextIsEr := k+1 < len(han) && han[k+1] == '儿'
		if r != '儿' && !nextIsEr && j+1 < len(syl) && syl[j+1] == "r" {
			s += "r" // erhua written on the syllable before it
			j++
		}
		out = append(out, s)
		j++
	}
	if j != len(syl) {
		return nil
	}
	return out
}

// Numbered writes a syllable with its tone as a digit, 5 for neutral:
// "hǎo" gives "hao3", "lǜ" gives "lv4". A tone already written as a
// digit is kept: "hao3" gives "hao3".
func Numbered(syllable string) string {
	digit := 0
	if n := len(syllable); n > 0 && syllable[n-1] >= '1' && syllable[n-1] <= '5' {
		digit = int(syllable[n-1] - '0')
		syllable = syllable[:n-1]
	}
	p, tone := plain(syllable)
	if tone == 0 {
		tone = digit
	}
	if tone == 0 {
		tone = 5
	}
	return p + string(rune('0'+tone))
}

// Slug writes pinyin text as a file name of numbered syllables joined by
// hyphens: "Nǐ hǎo!" and "ni3 hao3" both give "ni3-hao3".
func Slug(text string) string {
	var parts []string
	// Words as Words reads them, but keeping tone digits: "ni3hao3".
	words := strings.FieldsFunc(text, func(r rune) bool {
		return (r < '1' || r > '5') && len(Words(string(r))) == 0
	})
	for _, w := range words {
		start := 0
		for i, r := range w {
			if r >= '1' && r <= '5' {
				parts = append(parts, numberedSyllables(w[start:i], int(r-'0'))...)
				start = i + 1
			}
		}
		parts = append(parts, numberedSyllables(w[start:], 0)...)
	}
	return strings.Join(parts, "-")
}

// numberedSyllables numbers the syllables of letters, the last one taking
// digit (a tone written after it) when it has no tone mark of its own.
func numberedSyllables(letters string, digit int) []string {
	syl := splitWord(letters)
	out := make([]string, len(syl))
	for i, s := range syl {
		if i == len(syl)-1 && digit > 0 {
			s += string(rune('0' + digit))
		}
		out[i] = Numbered(s)
	}
	return out
}
