package main

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// A latin turn: "Wáng Péng:\tNǐ hǎo!" or "Wang Peng: Hello!".
var latinTurn = regexp.MustCompile(`^([A-Z][^:\t()]{0,30}?)\s*:\s*(.*)$`)

func latinSpeech(t string) (speech string, ok bool) {
	m := latinTurn.FindStringSubmatch(t)
	if m == nil || len(strings.Fields(m[1])) > 4 {
		return "", false
	}
	return trim(m[2]), true
}

// unitBlock is a run of lines of one kind (pinyin or English) read as the
// units of a text: turns, or sentences of prose.
type unitBlock struct {
	units    []string
	turns    bool
	syllable int // pinyin syllables, for pinyin blocks
}

// readUnits joins a block's lines into units: a turn and the lines
// wrapped from it; prose split into sentences, short lines alone.
func readUnits(lines []string, split func(string) []string) unitBlock {
	var b unitBlock
	spoken := 0 // turns with speech; "Dear Li You:" opens a letter
	for _, t := range lines {
		if s, ok := latinSpeech(t); ok && s != "" {
			spoken++
		}
	}
	b.turns = spoken >= 2
	prose := ""
	flush := func() {
		b.units = append(b.units, split(prose)...)
		prose = ""
	}
	for _, t := range lines {
		if speech, ok := latinSpeech(t); ok && b.turns {
			b.units = append(b.units, speech)
			continue
		}
		if b.turns && len(b.units) > 0 {
			b.units[len(b.units)-1] = cleanEnglish(b.units[len(b.units)-1] + " " + t)
			continue
		}
		if len(t) < 30 && !strings.ContainsAny(t, ".!?") && (prose == "" || englishEnds(prose)) {
			flush()
			b.units = append(b.units, cleanEnglish(t))
			continue
		}
		prose = cleanEnglish(prose + " " + t)
	}
	flush()
	var kept []string
	for _, u := range b.units {
		if u = cleanEnglish(u); u != "" {
			kept = append(kept, u)
		}
	}
	b.units = kept
	return b
}

func isPinyinLine(t string) bool {
	return t != "" && hanOf(t) == 0 && pinyin.HasToneMark(t) && latinOf(t) >= 4
}

// pinyinBlocks finds runs of pinyin lines, the texts in pinyin among them.
func pinyinBlocks(lines []string) []unitBlock {
	var out []unitBlock
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			b := readUnits(cur, englishSentences)
			for _, u := range b.units {
				b.syllable += len(pinyin.Syllables(u))
			}
			if b.syllable >= 15 {
				out = append(out, b)
			}
		}
		cur = nil
	}
	for _, raw := range lines {
		t := trim(raw)
		switch {
		case t == "" || isStage(t) || isRule(t):
		case numberMark.MatchString(t) || isVocabEntry(raw):
			flush()
		case isPinyinLine(t):
			cur = append(cur, t)
		default:
			flush()
		}
	}
	flush()
	return out
}

// pairPinyin gives each text the pinyin block that spells it: the one
// whose syllables come closest to its characters, taken in order.
func pairPinyin(texts []Text, blocks []unitBlock) {
	next := 0
	for ti := range texts {
		t := &texts[ti]
		han := 0
		for _, l := range t.Lines {
			han += hanOf(l.Chinese)
		}
		if han == 0 {
			continue
		}
		best, bestDiff := -1, 0.12
		for bi := next; bi < len(blocks); bi++ {
			diff := float64(abs(blocks[bi].syllable-han)) / float64(han)
			if diff < bestDiff {
				best, bestDiff = bi, diff
			}
		}
		if best < 0 {
			debugf("  text %d: no pinyin block near %d syllables among %d blocks\n", ti, han, len(blocks))
			continue
		}
		next = best + 1
		b := blocks[best]
		debugf("  text %d: pinyin block %d, units %d for %d lines, syllables %d for %d han\n", ti, best, len(b.units), len(t.Lines), b.syllable, han)
		if len(b.units) == len(t.Lines) {
			for i := range t.Lines {
				t.Lines[i].Pinyin = b.units[i]
			}
			continue
		}
		spreadPinyin(t.Lines, b.units)
	}
}

// spreadPinyin shares pinyin out among lines when the book breaks its
// pinyin into different units: word by word, each line taking words
// while their syllables stay within its characters.
func spreadPinyin(lines []Line, units []string) {
	words := strings.Fields(strings.Join(units, " "))
	wi, want, got := 0, 0, 0
	for i := range lines {
		want += hanOf(lines[i].Chinese)
		var mine []string
		for wi < len(words) {
			n := len(pinyin.Syllables(words[wi]))
			if i < len(lines)-1 && got+n > want && got+n-want > want-got {
				break
			}
			mine = append(mine, words[wi])
			got += n
			wi++
		}
		lines[i].Pinyin = strings.Join(mine, " ")
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func isEnglishLine(t string) bool {
	return t != "" && hanOf(t) == 0 && !pinyin.HasToneMark(t) && latinOf(t) > 0
}

// englishEnds reports whether English prose ends with a sentence's last mark,
// a closing curly quote included (#641).
func englishEnds(prose string) bool {
	r, _ := utf8.DecodeLastRuneInString(prose)
	return strings.ContainsRune(".!?\"”", r)
}
