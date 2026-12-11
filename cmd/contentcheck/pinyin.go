package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"gopkg.in/yaml.v3"
)

// toneVowels are the tone-marked vowels display pinyin may use, ü, and the
// marked n and m of the syllables with no vowel (嗯 ǹg, 呣 ḿ).
const toneVowels = "āáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜüĀÁǍÀĒÉĚÈĪÍǏÌŌÓǑÒŪÚǓÙǕǗǙǛÜńňǹḿŃŇǸḾ"

var numbered = regexp.MustCompile(`(?i)\b[a-zü]+[1-5]\b`)

// pinyin checks one display pinyin field. chinese are the lines it may
// spell; it should pair with one of them, syllable for character.
func (c *checker) pinyin(n *yaml.Node, chinese []string) {
	text := n.Value
	if m := numbered.FindString(text); m != "" {
		c.add(n, "pinyin", "tone number %q in display pinyin (diacritics in display, numbers in file names)", m)
	}
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Mn, r):
			c.add(n, "pinyin", "combining mark U+%04X in %q: write the precomposed vowel", r, text)
			return
		case r > unicode.MaxASCII && unicode.IsLetter(r) && !unicode.Is(unicode.Han, r) && !strings.ContainsRune(toneVowels, r):
			c.add(n, "pinyin", "%q is not a pinyin letter (a breve ă for the caron ǎ?) in %q", string(r), text)
			return
		}
	}
	for _, w := range pinyin.Words(text) {
		syl := pinyin.Syllables(w)
		if syl == nil {
			if !numbered.MatchString(w) {
				c.add(n, "pinyin", "%q is not pinyin", w)
			}
			continue
		}
		for _, s := range syl {
			if msg := markPlace(s); msg != "" {
				c.add(n, "pinyin", "%s in %q", msg, w)
			}
		}
	}
	if len(chinese) == 0 {
		return
	}
	for _, zh := range chinese {
		if strings.IndexFunc(zh, isLatin) >= 0 {
			return // Chinese mixed with English: 得 (verb 得 how)
		}
		if syl := pinyin.ForHan(zh, text); syl != nil {
			c.citationTones(n, zh, syl)
			return
		}
	}
	c.add(n, "pinyin", "%q doesn't pair syllable for character with %s", text, quoteAll(chinese))
}

// citationTones reports 一 and 不 written in their changed tones; the repo
// writes yī and bù throughout (docs/proofread-2026-11.md).
func (c *checker) citationTones(n *yaml.Node, zh string, syl []string) {
	i := 0
	for _, r := range zh {
		if !unicode.Is(unicode.Han, r) {
			continue
		}
		s := syl[i]
		i++
		switch {
		case r == '一' && strings.ContainsAny(s, "íì"):
			c.add(n, "pinyin", "一 written %q: the repo writes the citation tone yī", s)
		case r == '不' && strings.ContainsRune(s, 'ú'):
			c.add(n, "pinyin", "不 written %q: the repo writes the citation tone bù", s)
		}
	}
}

// markPlace checks where a syllable's tone mark sits: on a or e, else on
// the o of ou, else on the last vowel. It gives "" when right.
func markPlace(s string) string {
	rs := []rune(strings.ToLower(s))
	marked, marks := -1, 0
	plain := make([]rune, len(rs))
	for i, r := range rs {
		plain[i] = r
		if b, ok := unmark(r); ok {
			plain[i] = b
			marked = i
			marks++
		}
	}
	if marks == 0 {
		return ""
	}
	if marks > 1 {
		return "more than one tone mark in " + s
	}
	want := -1
	ps := string(plain)
	idx := func(sub string) int {
		if i := strings.Index(ps, sub); i >= 0 {
			return len([]rune(ps[:i]))
		}
		return -1
	}
	switch {
	case idx("a") >= 0:
		want = idx("a")
	case idx("e") >= 0:
		want = idx("e")
	case idx("ou") >= 0:
		want = idx("ou")
	case strings.ContainsAny(ps, "iouü"):
		for i, r := range plain {
			if strings.ContainsRune("iouü", r) {
				want = i
			}
		}
	default: // ng, hng, hm, m, n: the mark goes on the n or m
		want = strings.IndexAny(ps, "nm")
	}
	if want != marked {
		return "tone mark on the wrong vowel of " + s
	}
	return ""
}

// unmark gives a tone-marked vowel's plain form.
func unmark(r rune) (rune, bool) {
	for _, set := range []struct {
		base  rune
		forms string
	}{{'a', "āáǎà"}, {'e', "ēéěè"}, {'i', "īíǐì"}, {'o', "ōóǒò"}, {'u', "ūúǔù"}, {'ü', "ǖǘǚǜ"}, {'n', "ńňǹ"}, {'m', "ḿ"}} {
		if strings.ContainsRune(set.forms, r) {
			return set.base, true
		}
	}
	return r, false
}

func isLatin(r rune) bool { return r < unicode.MaxASCII && unicode.IsLetter(r) }

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = strconv.Quote(s)
	}
	return strings.Join(q, " or ")
}
