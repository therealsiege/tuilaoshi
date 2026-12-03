package model

import (
	"strings"
	"unicode"
)

// TrimAnswer is a typed answer without the spaces and punctuation around
// it, which input methods often add (书。 "书" 书!), so it compares with the
// word asked for. Punctuation inside a phrase stays.
func TrimAnswer(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) })
}
