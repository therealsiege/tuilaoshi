// Package segment splits Chinese text into words by longest match against a
// set of known words. It runs offline on the wiki's own vocabulary.
package segment

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token is a piece of reading text: a word (or lone character) that can be
// selected and glossed, or a run of punctuation and other text.
type Token struct {
	Text string
	Word bool
}

// Split splits a line into tokens, taking the longest known word at each
// point. A known word may mix Chinese with ASCII letters and digits (4S店,
// B超, 生成式AI), but never cuts a run of letters or digits in two. Unknown
// Chinese characters become one-character words; anything else is grouped
// into non-word runs.
func Split(line string, known map[string]bool) []Token {
	runes := []rune(line)
	longest := 0 // the longest known word, in characters
	for w := range known {
		longest = max(longest, utf8.RuneCountInString(w))
	}
	var tokens []Token
	var other strings.Builder
	flush := func() {
		if other.Len() > 0 {
			tokens = append(tokens, Token{Text: other.String()})
			other.Reset()
		}
	}
	for i := 0; i < len(runes); {
		han := unicode.Is(unicode.Han, runes[i])
		n := 0
		if han || isAlnum(runes[i]) && (i == 0 || !isAlnum(runes[i-1])) {
			for l := min(longest, len(runes)-i); l > 1; l-- {
				w := runes[i : i+l]
				if wordShape(w) && (i+l == len(runes) || !isAlnum(w[l-1]) || !isAlnum(runes[i+l])) && known[string(w)] {
					n = l
					break
				}
			}
		}
		if n == 0 && han {
			n = 1
		}
		if n == 0 {
			other.WriteRune(runes[i])
			i++
			continue
		}
		flush()
		tokens = append(tokens, Token{Text: string(runes[i : i+n]), Word: true})
		i += n
	}
	flush()
	return tokens
}

// wordShape reports whether rs can be a known word: Chinese characters,
// with or without ASCII letters and digits, and at least one character.
func wordShape(rs []rune) bool {
	han := false
	for _, r := range rs {
		switch {
		case unicode.Is(unicode.Han, r):
			han = true
		case !isAlnum(r):
			return false
		}
	}
	return han
}

func isAlnum(r rune) bool {
	return r < utf8.RuneSelf && (unicode.IsLetter(r) || unicode.IsDigit(r))
}
