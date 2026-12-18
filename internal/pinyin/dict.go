package pinyin

import "strings"

// Dict knows the pinyin of words and characters from what it has been
// given: cards, and texts with their pinyin. A character read more than
// one way takes the reading seen most.
type Dict struct {
	words map[string]string
	chars map[rune]map[string]int
}

// NewDict makes an empty dictionary.
func NewDict() *Dict {
	return &Dict{words: map[string]string{}, chars: map[rune]map[string]int{}}
}

// Add learns a word's pinyin (the first given wins) and, when its
// syllables pair with its characters, each character's.
func (d *Dict) Add(chinese, pinyinText string) {
	chinese, pinyinText = strings.TrimSpace(chinese), strings.TrimSpace(pinyinText)
	if chinese == "" || pinyinText == "" {
		return
	}
	if _, ok := d.words[chinese]; !ok {
		d.words[chinese] = pinyinText
	}
	d.AddText(chinese, pinyinText)
}

// AddText learns the characters' readings from a line and its pinyin.
func (d *Dict) AddText(chinese, pinyinText string) {
	syl := ForHan(chinese, pinyinText)
	if syl == nil {
		return
	}
	i := 0
	for _, r := range chinese {
		if !isHan(r) {
			continue
		}
		s := strings.ToLower(syl[i])
		i++
		if d.chars[r] == nil {
			d.chars[r] = map[string]int{}
		}
		d.chars[r][s]++
	}
}

// Char gives a character's most seen reading, or "".
func (d *Dict) Char(r rune) string {
	best, n := "", 0
	for s, c := range d.chars[r] {
		if c > n || c == n && s < best {
			best, n = s, c
		}
	}
	return best
}

// Word gives a word's pinyin: as learned, else its characters' readings
// run together, or "" when a character is unknown. Non-Han text has none.
// A 儿 seen mostly as erhua (read "r") ends the syllable before it, and
// reads ér where nothing comes before it.
func (d *Dict) Word(w string) string {
	if p, ok := d.words[w]; ok {
		return p
	}
	var b strings.Builder
	for _, r := range w {
		if !isHan(r) {
			return ""
		}
		s := d.Char(r)
		if s == "" {
			return ""
		}
		if s == "r" && b.Len() == 0 {
			s = "ér"
		}
		b.WriteString(s)
	}
	return b.String()
}
