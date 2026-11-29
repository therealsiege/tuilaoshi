package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// bline is one line of a scanned page once read: its text in simplified
// characters, how many of its characters were traditional, and where it
// sits on its page.
type bline struct {
	Text    string
	Trad    int // characters opencc changed: a traditional line has some
	Page    int // its page, from 1 in the file
	X, Y, H float64
	Conf    float32
}

// scannedLines reads pages from..to of a scanned book as lines, in
// simplified characters, without its running heads and page numbers
// (lines at the very top or bottom of a page with no Chinese text).
func scannedLines(s scanned, from, to int, tmp string) ([][]bline, error) {
	pages, err := s.pages(from, to, tmp)
	if err != nil {
		return nil, err
	}
	var raw []string
	var out [][]bline
	damaged := 0
	for i, p := range pages {
		if p.Unreadable {
			damaged++
		}
		var ls []bline
		for _, l := range pageLines(p) {
			t := strings.ReplaceAll(l.Text, "\n", " ")
			if (l.Y < 0.05 || l.Y > 0.965) && (hanOf(t) == 0 || len([]rune(trim(t))) <= 12 && latinOf(t) > 0) {
				continue
			}
			ls = append(ls, bline{Text: t, Page: from + i, X: l.X, Y: l.Y, H: l.H, Conf: l.Conf})
			raw = append(raw, t)
		}
		out = append(out, ls)
	}
	if damaged > 0 {
		fmt.Printf("%s: %d of %d pages damaged in the scan, left out\n", filepath.Base(s.path), damaged, len(pages))
	}
	if len(raw) == 0 {
		return out, nil
	}
	simple, err := simplifyStrings(raw, tmp)
	if err != nil {
		return nil, err
	}
	k := 0
	for i := range out {
		for j := range out[i] {
			a, b := []rune(raw[k]), []rune(simple[k])
			for c := range a {
				if c < len(b) && a[c] != b[c] {
					out[i][j].Trad++
				}
			}
			out[i][j].Text = simple[k]
			k++
		}
	}
	return out, nil
}

// similar reports how alike two texts' Chinese characters are: the
// longest run they share in order, over the shorter.
func similar(a, b string) float64 {
	x, y := hanOnly(a), hanOnly(b)
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	prev := make([]int, len(y)+1)
	cur := make([]int, len(y)+1)
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			switch {
			case x[i-1] == y[j-1]:
				cur[j] = prev[j-1] + 1
			case prev[j] > cur[j-1]:
				cur[j] = prev[j]
			default:
				cur[j] = cur[j-1]
			}
		}
		prev, cur = cur, prev
	}
	return float64(prev[len(y)]) / float64(min(len(x), len(y)))
}

// systemPinyin spells Chinese lines in pinyin with macOS's own
// transliteration (the ocr tool's -pinyin), a syllable a character,
// with the sentence punctuation in Latin.
func systemPinyin(tool string, lines []string) ([]string, error) {
	cmd := exec.Command(tool, "-pinyin")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ocr -pinyin: %w", err)
	}
	got := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(got) != len(lines) {
		return nil, fmt.Errorf("ocr -pinyin gave %d lines for %d", len(got), len(lines))
	}
	for i, g := range got {
		got[i] = tidyPinyin(g)
	}
	return got, nil
}

// tidyPinyin puts Chinese punctuation in Latin and spaces it as English.
func tidyPinyin(s string) string {
	s = punctPinyin.Replace(s)
	s = strings.NewReplacer(" ,", ",", " .", ".", " ?", "?", " !", "!", " :", ":", " ;", ";", "（", "(", "）", ")", "《", "\"", "》", "\"", "…", "...").Replace(s)
	return cleanEnglish(s)
}

// toneless is pinyin without tone marks, spaces or case, for comparing
// what the scan shows with a spelling.
func toneless(s string) string {
	var b strings.Builder
	for _, syl := range pinyin.Syllables(s) {
		n := pinyin.Numbered(syl)
		b.WriteString(strings.TrimRight(strings.ToLower(n), "012345"))
	}
	return strings.ReplaceAll(b.String(), "v", "u") // a scan's ü often reads as u
}

// pinyinPrefix splits a row's Latin text into the pinyin of a word of n
// characters and the rest: the leading words whose syllables number n.
func pinyinPrefix(text string, n int) (pin, rest string) {
	words := strings.Fields(text)
	syl := 0
	for i, w := range words {
		k := len(pinyin.Syllables(w))
		if k == 0 || k != len(pinyin.Syllables(strings.Trim(w, ",;"))) {
			break
		}
		syl += k
		if syl == n {
			return strings.Join(words[:i+1], " "), strings.Join(words[i+1:], " ")
		}
		if syl > n {
			break
		}
	}
	return "", text
}

// partsOfSpeech are the vocabulary lists' abbreviations.
var partsOfSpeech = map[string]bool{
	"n": true, "v": true, "adj": true, "adv": true, "conj": true, "prep": true, "pr": true, "m": true,
	"mw": true, "nu": true, "num": true, "qp": true, "p": true, "vo": true, "vc": true, "interj": true,
	"ce": true, "pn": true, "t": true, "pt": true, "q": true, "aux": true, "av": true, "ie": true,
	"prefix": true, "suffix": true, "pron": true, "part": true, "idiom": true, "phr": true, "mv": true, "o": true,
}

// isPOS reports whether a word is a part of speech, or several ("v/n").
func isPOS(w string) bool {
	w = strings.Trim(strings.ToLower(w), ".()")
	if w == "" {
		return false
	}
	for _, p := range strings.FieldsFunc(w, func(r rune) bool { return r == '/' || r == ',' || r == '.' }) {
		if !partsOfSpeech[p] {
			return false
		}
	}
	return true
}

// vocabRow reads a scanned vocabulary row: an optional number, the word
// (traditional and simplified forms give the same once simplified), its
// pinyin as printed, an optional part of speech and the meaning.
func vocabRow(t string) (w Word, printed string, ok bool) {
	t = trim(numberMark.ReplaceAllString(trim(t), ""))
	t = strings.TrimLeft(t, "0123456789.、 ")
	fs := fields(t)
	if len(fs) < 2 {
		return Word{}, "", false
	}
	// the word: the last of the leading fields in Chinese
	k := 0
	for k < len(fs) && hanOf(fs[k]) > 0 && latinOf(fs[k]) <= 2 {
		k++
	}
	if k == 0 || k == len(fs) || hanOf(fs[k-1]) > 10 {
		return Word{}, "", false
	}
	w.Chinese = cleanWord(fs[k-1])
	latin := strings.Join(fs[k:], " ")
	if hanOf(latin) > 0 || latinOf(latin) == 0 {
		return Word{}, "", false
	}
	n := len(hanOnly(w.Chinese))
	printed, rest := pinyinPrefix(latin, n)
	if printed == "" && len(fs) > k+1 {
		printed, rest = fs[k], strings.Join(fs[k+1:], " ")
	}
	if words := strings.Fields(rest); len(words) > 1 && isPOS(words[0]) {
		w.POS, rest = strings.Trim(words[0], "."), strings.Join(words[1:], " ")
	}
	w.Meaning = cleanEnglish(rest)
	return w, printed, w.Chinese != "" && w.Meaning != ""
}

// spellWords gives each word its pinyin: of the readings the wiki knows
// and the system's, the one matching what the scan shows (without tone
// marks), else the system's. It reports how many matched the scan.
func spellWords(words []*Word, printed []string, d *pinyin.Dict, tool string) (int, error) {
	zh := make([]string, len(words))
	for i, w := range words {
		zh[i] = w.Chinese
	}
	if len(zh) == 0 {
		return 0, nil
	}
	sys, err := systemPinyin(tool, zh)
	if err != nil {
		return 0, err
	}
	matched := 0
	for i, w := range words {
		joined := strings.ReplaceAll(sys[i], " ", "")
		w.Pinyin = joined
		want := toneless(printed[i])
		for _, cand := range []string{d.Word(w.Chinese), joined} {
			if cand != "" && want != "" && toneless(cand) == want {
				w.Pinyin, matched = cand, matched+1
				break
			}
		}
	}
	return matched, nil
}

// ocrCounts are how sure the OCR was of the lines a lesson was read from.
type ocrCounts struct {
	lines, low, mid, high int // confidence below 0.5, below 0.9, the rest
}

func ocrCount(lines []bline) ocrCounts {
	var c ocrCounts
	for _, b := range lines {
		c.lines++
		switch {
		case b.Conf < 0.5:
			c.low++
		case b.Conf < 0.9:
			c.mid++
		default:
			c.high++
		}
	}
	return c
}

// spellCourse spells a scanned course's words, lines and examples in
// pinyin: the words from the wiki's readings or the system's, checked
// against the scan; lines and examples by the system.
func spellCourse(o options, lessons []Lesson, tool string) error {
	d := courseDict(o.wiki, nil)
	var words []*Word
	var printed []string
	var zh []string
	var set []func(string)
	for li := range lessons {
		for ti := range lessons[li].Texts {
			t := &lessons[li].Texts[ti]
			for wi := range t.Vocab {
				words = append(words, &t.Vocab[wi])
				printed = append(printed, t.Vocab[wi].printed)
			}
			for i := range t.Lines {
				line := &t.Lines[i]
				zh = append(zh, line.Chinese)
				set = append(set, func(s string) { line.Pinyin = s })
			}
		}
		for gi := range lessons[li].Grammar {
			for ei := range lessons[li].Grammar[gi].Examples {
				e := &lessons[li].Grammar[gi].Examples[ei]
				zh = append(zh, e.Chinese)
				set = append(set, func(s string) { e.Pinyin = s })
			}
		}
		if l := &lessons[li]; l.TitleZh != "" {
			zh = append(zh, l.TitleZh)
			set = append(set, func(s string) { l.TitlePin = s })
		}
	}
	matched, err := spellWords(words, printed, d, tool)
	if err != nil {
		return err
	}
	fmt.Printf("words %d, their pinyin matching the scan's %d\n", len(words), matched)
	if len(zh) == 0 {
		return nil
	}
	pin, err := systemPinyin(tool, zh)
	if err != nil {
		return err
	}
	for i, s := range pin {
		set[i](s)
	}
	return nil
}
