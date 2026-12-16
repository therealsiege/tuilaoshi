package main

import (
	"regexp"
	"strings"
)

// bridgeMark is the number a Bridge point's heading opens with, "（一）".
// The scan misreads some: "（=）" for 二, "（1）" for 一.
var bridgeMark = regexp.MustCompile(`^[(（〔【\[]\s*([一二三四五六七八九十]{1,3}|=|\d{1,2})\s*[)）〕】\]]\s*`)

// bridgeHeading reads a line as a point's heading, x from the page's
// margin. A page of examples alone has them at its margin, numbered in
// digits, so a heading numbered in digits can't end a sentence.
func bridgeHeading(t string, x float64) (string, bool) {
	m := bridgeMark.FindStringSubmatch(t)
	if m == nil || x >= 0.07 {
		return "", false
	}
	if c := m[1][0]; c >= '0' && c <= '9' && (x >= 0.025 || endsSentence(t)) {
		return "", false
	}
	title := cleanChinese(t[len(m[0]):])
	return title, hanOf(title) > 0
}

var (
	// quoted is what an explanation or heading quotes. The scan reads the
	// quotes' shapes loosely.
	quoted = regexp.MustCompile(`[“〝"「]([^“”〝"「」]{1,20})[”“"」]`)
	// headNote is the word some headings end with: "…（“过来”）".
	headNote = regexp.MustCompile(`[（(]\s*[“〝"「]?(\p{Han}{1,4})[^（）()]{0,4}[）)]?\s*$`)
	// dots is an ellipsis as the scan reads it.
	dots = regexp.MustCompile(`[•⋯…·.。，,、\s]*[•⋯…·.]+[•⋯…·.。，,\s]*`)
	// strokes is a 一 read as a dash, at the start or before an ellipsis.
	strokes = regexp.MustCompile(`^[—_\-]+`)
)

// bridgePattern finds what a grammar point teaches. Its heading is a
// sentence of the text that uses it, so the pattern is the word the
// heading notes at its end, or the first the explanation quotes if the
// heading holds it, and "" when neither gives one: what is quoted later
// is mostly words like it.
func bridgePattern(raw, explanation string) string {
	if m := headNote.FindStringSubmatch(raw); m != nil {
		return m[1]
	}
	if m := quoted.FindStringSubmatch(explanation); m != nil {
		return inHeading(m[1], raw)
	}
	return ""
}

// inHeading tidies a quoted pattern ("既••又⋯•" is "既…又…") if the
// heading holds its words in order, else gives "". A word the scan read
// one character apart in the two is taken as the heading has it, if it is two long.
func inHeading(p, heading string) string {
	p = strokes.ReplaceAllString(strings.TrimSpace(p), "一")
	p = dots.ReplaceAllString(p, "…")
	words := strings.FieldsFunc(p, func(r rune) bool { return !isHan(r) })
	if len(words) == 0 {
		return ""
	}
	rest := heading
	for _, w := range words {
		i := strings.Index(rest, w)
		switch {
		case i < 0 && len(words) == 1 && hanOf(w) == 2:
			return nearly([]rune(w), []rune(heading))
		case i < 0:
			return ""
		}
		rest = rest[i+len(w):]
	}
	if len(words) == 1 {
		return words[0]
	}
	if strings.HasSuffix(p, "…") {
		return strings.Join(words, "…") + "…"
	}
	return strings.Join(words, "…")
}

// nearly finds a stretch of the heading one character apart from w.
func nearly(w, heading []rune) string {
	for i := 0; i+len(w) <= len(heading); i++ {
		apart := 0
		for j, r := range w {
			switch {
			case !isHan(heading[i+j]):
				apart = len(w)
			case heading[i+j] != r:
				apart++
			}
		}
		if apart <= 1 {
			return string(heading[i : i+len(w)])
		}
	}
	return ""
}
