package episode

import (
	"strings"
	"unicode"
)

// Shadowing compares a line said back (as whisper heard it) with the line
// itself, character by character, ignoring punctuation and spaces. A 儿
// ending (一点儿) counts as said even when unheard: speech-to-text often
// drops it. A 儿 said as its own syllable (儿子, 女儿) has to be heard.

// ShadowChar is one character of the line and whether it was heard.
type ShadowChar struct {
	Char  rune
	Heard bool
}

// Shadowing is how close a line said back was.
type Shadowing struct {
	Chars   []ShadowChar
	Percent int // characters of the line heard, of all its characters
}

// numerals are digits as speech-to-text writes them in Chinese.
var numerals = []rune("〇一二三四五六七八九")

// spoken keeps the characters a speaker says: no punctuation or spaces,
// and numbers in Chinese numerals as they are read (subtitles write 第10集,
// whisper 第十集). read marks the characters that were Arabic digits.
func spoken(s string) (out []rune, read []bool) {
	var digits []rune
	flush := func(next rune) {
		if len(digits) > 0 {
			n := spokenNumber(digits, next == '年')
			out = append(out, n...)
			read = append(read, make([]bool, len(n))...)
			for i := len(read) - len(n); i < len(read); i++ {
				read[i] = true
			}
			digits = digits[:0]
		}
	}
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits = append(digits, r-'0')
			continue
		case r >= '０' && r <= '９':
			digits = append(digits, r-'０')
			continue
		}
		flush(r)
		if unicode.Is(unicode.Han, r) || unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, r)
			read = append(read, false)
		}
	}
	flush(0)
	return out, read
}

// spokenNumber reads digits (their values) as they are said: 10 as 十, 108 as
// 一百零八. A year (before 年), a number with a leading zero (007) and
// one too long to say as an amount are read digit by digit.
func spokenNumber(digits []rune, year bool) []rune {
	if year || len(digits) > 8 || (len(digits) > 1 && digits[0] == 0) {
		out := make([]rune, len(digits))
		for i, d := range digits {
			out[i] = numerals[d]
		}
		return out
	}
	n := 0
	for _, d := range digits {
		n = n*10 + int(d)
	}
	if n == 0 {
		return []rune{'零'}
	}
	var out []rune
	if hi := n / 10000; hi > 0 {
		out = append(section(hi), '万')
		if lo := n % 10000; lo > 0 {
			if lo < 1000 {
				out = append(out, '零')
			}
			out = append(out, section(lo)...)
		}
	} else {
		out = section(n)
	}
	if len(out) >= 2 && out[0] == '一' && out[1] == '十' {
		out = out[1:] // 十二, not 一十二
	}
	return out
}

// section reads 1 to 9999: 一千零五, 二百三十.
func section(n int) []rune {
	var out []rune
	zero := false
	for _, p := range []struct {
		div  int
		unit rune
	}{{1000, '千'}, {100, '百'}, {10, '十'}, {1, 0}} {
		d := n / p.div % 10
		if d == 0 {
			zero = len(out) > 0
			continue
		}
		if zero {
			out = append(out, '零')
			zero = false
		}
		out = append(out, numerals[d])
		if p.unit != 0 {
			out = append(out, p.unit)
		}
	}
	return out
}

// same reports whether a character of the line and one heard match: 零
// and 〇 are one zero, and a 2 written as a digit may be said 两.
func same(a, b rune, aRead, bRead bool) bool {
	switch {
	case a == b:
		return true
	case (a == '零' || a == '〇') && (b == '零' || b == '〇'):
		return true
	case a == '二' && b == '两':
		return aRead
	case a == '两' && b == '二':
		return bRead
	}
	return false
}

// CompareShadow lines up the line and what was heard by their longest
// common sequence of characters.
func CompareShadow(line, heard string) Shadowing {
	a, aRead := spoken(line)
	b, bRead := spoken(heard)
	// lcs[i][j]: the longest common sequence of a[i:] and b[j:].
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if same(a[i], b[j], aRead[i], bRead[j]) {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	s := Shadowing{Chars: make([]ShadowChar, len(a))}
	for i, j := 0, 0; i < len(a); {
		switch {
		case j < len(b) && same(a[i], b[j], aRead[i], bRead[j]):
			s.Chars[i] = ShadowChar{a[i], true}
			i, j = i+1, j+1
		case j < len(b) && lcs[i][j+1] >= lcs[i+1][j]:
			j++
		default:
			s.Chars[i] = ShadowChar{a[i], erhua(a, i)}
			i++
		}
	}
	heardN := 0
	for _, c := range s.Chars {
		if c.Heard {
			heardN++
		}
	}
	if len(a) > 0 {
		s.Percent = heardN * 100 / len(a)
	}
	return s
}

// erhua reports whether a[i] is a 儿 ending (哪儿, 一点儿), which is free,
// rather than ér said as a syllable of its own: starting a word (儿子,
// 儿童) or after a character it makes a word with (女儿, 孤儿, 婴儿).
func erhua(a []rune, i int) bool {
	if a[i] != '儿' || i == 0 {
		return false
	}
	if i+1 < len(a) && strings.ContainsRune(erStarts, a[i+1]) {
		return false
	}
	return !strings.ContainsRune(erAfter, a[i-1])
}

const (
	erStarts = "子童女科歌媳孙戏"       // 儿子, 儿童, 儿女, 儿科, 儿歌, 儿媳, 儿孙, 儿戏
	erAfter  = "女婴孤幼健胎患宠育托弃男少血" // 女儿, 婴儿, 孤儿, 幼儿, 健儿, 胎儿, 患儿, 宠儿, 育儿, 托儿所, 弃儿, 男儿, 少儿, 混血儿
)

// shadowMax is the longest line, in characters, offered for shadowing.
const shadowMax = 24

// ShadowLines are the lines to shadow: two to shadowMax characters, and,
// when the episode has audio, a clip of their own to hear first.
func (e Episode) ShadowLines() []int {
	var lines []int
	for i, l := range e.Lines {
		n := hanCount(l.Chinese)
		if n >= 2 && n <= shadowMax && (e.Audio == "" || l.End > l.Start) {
			lines = append(lines, i)
		}
	}
	return lines
}
