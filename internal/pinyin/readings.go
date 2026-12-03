package pinyin

import (
	"regexp"
	"slices"
	"strings"
)

// readingSep splits a pinyin field that gives several readings.
var readingSep = regexp.MustCompile(`\s*(?:/|,|，|;|；|、|\bor\b)\s*`)

// gloss is a note in parentheses, e.g. "jiě (solve)".
var gloss = regexp.MustCompile(`\([^)]*\)`)

// Readings is each reading a pinyin field gives, glosses in parentheses
// dropped: "jiě (solve) / jiè (escort)" gives "jiě" and "jiè", and
// "tán/dàn" gives "tán" and "dàn". A single reading comes back as is.
func Readings(field string) []string {
	field = gloss.ReplaceAllString(field, "")
	var out []string
	for _, r := range readingSep.Split(field, -1) {
		if r = strings.TrimSpace(r); r != "" && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}
