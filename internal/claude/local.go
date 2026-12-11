package claude

import (
	"os"
	"strings"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Without an API key the tutor still works offline: drill and review
// answers are checked here, against the card itself.

// NeedsKey says where the key goes, for screens that can't work without it.
const NeedsKey = "needs ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)"

// KeyPresent reports whether an API key is set.
func KeyPresent() bool { return os.Getenv("ANTHROPIC_API_KEY") != "" }

// Ready reports whether Claude can be reached: there is a client, and it
// goes through the game's server or has a key.
func (c *Client) Ready() bool { return c != nil && (c.server || KeyPresent()) }

// IfReady returns the client when it can reach Claude, else nil, for
// screens that say what they need when given none.
func (c *Client) IfReady() *Client {
	if c.Ready() {
		return c
	}
	return nil
}

// toneless maps pinyin vowels with tone marks to plain letters, and ü
// (however typed) to v.
var toneless = strings.NewReplacer(
	"ā", "a", "á", "a", "ǎ", "a", "à", "a",
	"ē", "e", "é", "e", "ě", "e", "è", "e",
	"ī", "i", "í", "i", "ǐ", "i", "ì", "i",
	"ō", "o", "ó", "o", "ǒ", "o", "ò", "o",
	"ū", "u", "ú", "u", "ǔ", "u", "ù", "u",
	"ǖ", "v", "ǘ", "v", "ǚ", "v", "ǜ", "v", "ü", "v",
	"u:", "v", // nu:3, the CC-CEDICT spelling of nǚ (#884)
)

// plain lowercases text and keeps only its letters and characters, so
// "Shū!" and "shu" compare equal.
func plain(s string) string {
	var b strings.Builder
	for _, r := range toneless.Replace(strings.ToLower(s)) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// bare is an English meaning without a leading "to", "a", "an" or "the",
// in brackets or not: "(to) look" and "to look" are both "look".
func bare(s string) string {
	first, rest, ok := strings.Cut(strings.TrimSpace(s), " ")
	if ok {
		switch strings.ToLower(strings.Trim(first, "()")) {
		case "to", "a", "an", "the":
			return strings.TrimSpace(rest)
		}
	}
	return s
}

// glosses splits a card's English into the meanings it lists, at commas,
// semicolons and slashes outside brackets, each also without its bracketed
// parts: "book; letter (to write)" gives "book", "letter (to write)" and
// "letter"; "(TV, radio) station (n)" gives it whole and "station" (#882).
func glosses(english string) []string {
	depth := 0
	parts := strings.FieldsFunc(english, func(r rune) bool {
		switch r {
		case '(':
			depth++
		case ')':
			depth = max(depth-1, 0)
		}
		return depth == 0 && (r == ',' || r == ';' || r == '/')
	})
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		out = append(out, p)
		if s := unbracketed(p); s != "" && s != p {
			out = append(out, s)
		}
	}
	return out
}

// unbracketed is s without its bracketed parts, spaces squeezed.
func unbracketed(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth = max(depth-1, 0)
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// LocalGrade checks an answer against the card without Claude: a meaning
// against the English glosses, Chinese against the characters or their
// toneless pinyin.
func LocalGrade(card model.Card, answer string, mode model.DrillMode) model.DrillResult {
	got := plain(answer)
	ok := false
	if mode == model.ModeRecognition {
		for _, g := range glosses(card.English) {
			if g := plain(bare(g)); g != "" && (got == g || plain(bare(answer)) == g) {
				ok = true
			}
		}
	} else {
		ok = got != "" && (got == plain(card.Chinese) || got == plain(card.Pinyin))
	}
	res := model.DrillResult{Correct: ok, Score: localScore(ok)}
	res.Feedback = "Checked without Claude: " + card.Chinese + " " + card.Pinyin + " · " + card.English
	return res
}

// localScore is the score of an answer known only to be right or wrong.
func localScore(correct bool) int {
	if correct {
		return 4
	}
	return 1
}
