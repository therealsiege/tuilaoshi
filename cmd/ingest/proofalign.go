package main

import (
	"github.com/therealsiege/tuilaoshi/internal/confusables"
	"github.com/therealsiege/tuilaoshi/internal/phonetic"
)

// Proofreading a scanned line against what whisper heard of it: the two
// are aligned a character at a time (Chinese characters only, so
// punctuation is ignored; both are in simplified characters, the scan
// simplified when read and the transcripts when heard). Where they differ:
//
//   - a character of the same sound (toneless pinyin) is whisper writing
//     a homophone, not the scan misreading, and is left;
//   - a character the scan could have mistaken for whisper's (visually
//     confusable), or one Vision read with low confidence, is a proposed
//     fix. It is made only when whisper's character makes a word the
//     course or the wiki knows, whisper heard that whole word, and the
//     scan's own character makes none there; otherwise the line is
//     flagged for a person (or Claude) to look at;
//   - any other difference is most likely whisper mishearing and is left.

// heardAlign aligns a line's characters within a stretch of a transcript
// that may run past the line at either end: for each character of line,
// the index in heard of the character it was read as (the same or
// another), or -1 where nothing was heard for it.
func heardAlign(line, heard []rune) []int {
	n, m := len(line), len(heard)
	const match, sub, gap = 2, -1, -2
	score := make([][]int, n+1)
	for i := range score {
		score[i] = make([]int, m+1)
		score[i][0] = i * gap
	}
	step := func(i, j int) int {
		if line[i-1] == heard[j-1] {
			return match
		}
		return sub
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			score[i][j] = max(score[i-1][j-1]+step(i, j), score[i-1][j]+gap, score[i][j-1]+gap)
		}
	}
	bj := 0
	for j := 1; j <= m; j++ {
		if score[n][j] > score[n][bj] {
			bj = j
		}
	}
	at := make([]int, n)
	for i := range at {
		at[i] = -1
	}
	for i, j := n, bj; i > 0; {
		switch {
		case j > 0 && score[i][j] == score[i-1][j-1]+step(i, j):
			at[i-1] = j - 1
			i, j = i-1, j-1
		case score[i][j] == score[i-1][j]+gap:
			i--
		default:
			j--
		}
	}
	return at
}

// findingKind is what a difference between scan and transcript is taken
// to be.
type findingKind int

const (
	homophone findingKind = iota // whisper wrote a character of the same sound
	misheard                     // not a likely misreading: whisper, most likely
	fixed                        // the scan's misreading, corrected
	flagged                      // a likely misreading the word list can't settle
)

// finding is one character where scan and transcript differ.
type finding struct {
	At         int // its index among the line's Chinese characters
	OCR, Heard rune
	Kind       findingKind
	Low        bool // Vision read it with low confidence
	Visual     bool // the two look alike
	BothWords  bool // flagged because the scan's character makes a word too
}

// proofKnow is what proofreading knows of characters and words.
type proofKnow struct {
	readings func(rune) []string // a character's readings, toneless
	known    map[string]bool     // words of the course, the wiki and the frequency list
	visual   map[[2]rune]bool    // characters that look alike, both ways
}

func (k proofKnow) sameSound(a, b rune) bool {
	for _, x := range k.readings(a) {
		for _, y := range k.readings(b) {
			if x != "" && x == y {
				return true
			}
		}
	}
	return false
}

// proofLine compares a line's Chinese characters (han) with the stretch
// of transcript heard for it. low marks the characters Vision read with
// low confidence. It returns the characters corrected (han itself when
// nothing was), whether every character was heard alike, and the
// differences found.
func proofLine(han, heard []rune, low []bool, k proofKnow) (out []rune, agree bool, fs []finding) {
	at := heardAlign(han, heard)
	out = append([]rune(nil), han...)
	agree = true
	for i, j := range at {
		if j < 0 {
			agree = false
			continue
		}
		o, h := han[i], heard[j]
		if o == h {
			continue
		}
		agree = false
		f := finding{At: i, OCR: o, Heard: h, Low: i < len(low) && low[i], Visual: k.visual[[2]rune{o, h}]}
		switch {
		case k.sameSound(o, h):
			f.Kind = homophone
		case !f.Visual && !f.Low:
			f.Kind = misheard
		case heardWord(han, heard, at, i, h, k.known):
			if makesWord(han, i, k.known) {
				f.Kind, f.BothWords = flagged, true
			} else {
				f.Kind = fixed
				out[i] = h
			}
		default:
			f.Kind = flagged
		}
		fs = append(fs, f)
	}
	return out, agree, fs
}

// heardWord reports whether putting r at line[i] makes a known word of two
// to four characters that whisper heard whole, in a row.
func heardWord(line, heard []rune, at []int, i int, r rune, known map[string]bool) bool {
	for n := 4; n >= 2; n-- {
		for s := max(0, i-n+1); s <= i && s+n <= len(line); s++ {
			w := append([]rune(nil), line[s:s+n]...)
			w[i-s] = r
			if !known[string(w)] {
				continue
			}
			whole := true
			for c := s; c < s+n; c++ {
				if at[c] != at[i]+c-i || c != i && heard[at[c]] != line[c] {
					whole = false
					break
				}
			}
			if whole {
				return true
			}
		}
	}
	return false
}

// makesWord reports whether line[i] is in a known word of two to four
// characters as it stands.
func makesWord(line []rune, i int, known map[string]bool) bool {
	for n := 4; n >= 2; n-- {
		for s := max(0, i-n+1); s <= i && s+n <= len(line); s++ {
			if known[string(line[s:s+n])] {
				return true
			}
		}
	}
	return false
}

// ocrLookalikes are characters a scan commonly reads one for another, as
// well as the wiki's visually confusable sets and the characters sharing
// a phonetic component (清 请 情).
var ocrLookalikes = []string{
	"人入八", "己已巳", "未末", "天夫", "日曰目", "土士", "千干于", "午牛", "刀力",
	"儿几", "王玉主", "大太犬", "自白百", "问间", "候侯", "拔拨", "买卖", "免兔",
	"贝见", "今令", "冶治", "汩汨", "戊戌戍", "睛晴", "厂广", "历厉", "折拆",
	"右石", "使便", "休体", "住往", "很根", "银很", "设没", "坐座", "辩辨辫",
	"了子", "口日", "田由甲申", "木本术",
}

// lookalikes builds the visual map, both ways.
func lookalikes() map[[2]rune]bool {
	m := map[[2]rune]bool{}
	group := func(rs []rune) {
		for _, a := range rs {
			for _, b := range rs {
				if a != b {
					m[[2]rune{a, b}] = true
				}
			}
		}
	}
	for _, s := range ocrLookalikes {
		group([]rune(s))
	}
	for _, p := range confusables.Pairs() {
		if p.Category != "visual" {
			continue
		}
		var rs []rune
		for _, c := range p.Chars {
			rs = append(rs, []rune(c.Hanzi)...)
		}
		group(rs)
	}
	for _, f := range phonetic.Families() {
		rs := []rune(f.Component)
		for _, mem := range f.Members {
			rs = append(rs, []rune(mem.Hanzi)...)
		}
		group(rs)
	}
	return m
}
