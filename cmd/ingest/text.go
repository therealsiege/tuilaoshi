package main

import (
	"regexp"
	"strings"
	"unicode"
)

func isHan(r rune) bool { return unicode.Is(unicode.Han, r) }

// counts reports a string's Chinese characters and its Latin letters.
func counts(s string) (han, latin int) {
	for _, r := range s {
		switch {
		case isHan(r):
			han++
		case unicode.IsLetter(r) && unicode.In(r, unicode.Latin):
			latin++
		}
	}
	return han, latin
}

// mostlyChinese reports whether a line is Chinese text rather than
// English or pinyin with a Chinese word in it.
func mostlyChinese(s string) bool {
	han, latin := counts(s)
	return han >= 1 && han*2 >= latin
}

// hanOnly keeps only a string's Chinese characters, for matching text
// against a transcript.
func hanOnly(s string) []rune {
	var out []rune
	for _, r := range s {
		if isHan(r) {
			out = append(out, r)
		}
	}
	return out
}

var (
	// Book markers: note and grammar references like (1), (G2), (G2.3), (F).
	noteMarks = regexp.MustCompile(`[(（]\s*(?:G\s*\d+(?:\.\d+)*|\d+|F)\s*[)）]`)
	looseF    = regexp.MustCompile(`(\p{Han}|[，。！？、])F\b`)
	// Optional characters in parentheses, e.g. 聊天(兒).
	hanInParens = regexp.MustCompile(`[(（](\p{Han}+)[)）]`)
	spaces      = regexp.MustCompile(`\s+`)
	// Whitespace next to Chinese text or punctuation means nothing.
	spaceNearHan = regexp.MustCompile(`\s*([\p{Han}，。！？、：；“”‘’（）《》…])\s*`)
)

// cleanChinese strips a line of the book's reference marks, low-frequency
// markers and stray spacing, keeping the words.
func cleanChinese(s string) string {
	s = noteMarks.ReplaceAllString(s, "")
	s = looseF.ReplaceAllString(s, "$1")
	s = hanInParens.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("#", "", "*", "", "\u00a0", " ", "\u3000", " ").Replace(s)
	s = spaceNearHan.ReplaceAllString(strings.TrimSpace(s), "$1")
	return spaces.ReplaceAllString(s, " ")
}

// cleanEnglish collapses a line's whitespace (the book wraps with tabs).
func cleanEnglish(s string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(strings.ReplaceAll(s, "\u00a0", " "), " "))
}

// splitSentences cuts Chinese prose after each 。！？ (with any closing
// quote), keeping a final fragment without one.
func splitSentences(s string) []string {
	var out []string
	rs := []rune(s)
	start := 0
	for i := 0; i < len(rs); i++ {
		if !strings.ContainsRune("。！？!?", rs[i]) {
			continue
		}
		for i+1 < len(rs) && strings.ContainsRune("”’」』）)", rs[i+1]) {
			i++
		}
		if sent := strings.TrimSpace(string(rs[start : i+1])); sent != "" {
			out = append(out, sent)
		}
		start = i + 1
	}
	if rest := strings.TrimSpace(string(rs[start:])); rest != "" {
		out = append(out, rest)
	}
	return out
}

// endsSentence reports whether Chinese text ends with sentence-final punctuation.
func endsSentence(s string) bool {
	rs := []rune(strings.TrimSpace(s))
	return len(rs) > 0 && strings.ContainsRune("。！？!?”", rs[len(rs)-1])
}

// englishSentences splits English prose into sentences.
var englishSentenceEnd = regexp.MustCompile(`([.!?]["”’)]?)\s+`)

func englishSentences(s string) []string {
	var out []string
	for _, part := range strings.Split(englishSentenceEnd.ReplaceAllString(s, "$1\n"), "\n") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// hanKeys returns the Chinese words of a title, joining runs linked by an
// ellipsis: "一边...一边 (While ...)" gives [一边...一边].
func hanKeys(title string) []string {
	var keys []string
	rs := []rune(strings.ReplaceAll(title, "…", "..."))
	for i := 0; i < len(rs); {
		if !isHan(rs[i]) {
			i++
			continue
		}
		var key strings.Builder
		for i < len(rs) {
			if isHan(rs[i]) {
				key.WriteRune(rs[i])
				i++
				continue
			}
			j := i
			for j < len(rs) && (rs[j] == '.' || rs[j] == ' ') {
				j++
			}
			if j < len(rs) && isHan(rs[j]) && strings.Contains(string(rs[i:j]), "..") {
				key.WriteString("...")
				i = j
				continue
			}
			break
		}
		keys = append(keys, key.String())
	}
	return keys
}
