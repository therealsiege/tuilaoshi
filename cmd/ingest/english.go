package main

import (
	"regexp"
	"strings"
)

// A heading of a text in the English section, sometimes run on after the
// end of a drill: "... Dialogue II".
var textHead = regexp.MustCompile(`(?:^|[.?!]\s*)(Dialogue|Narrative)(\s+[IVX]+)?\s*$`)

// englishParts reads the lesson's texts in English, a part for each text
// by index, from its English section: after its heading, or else from the
// first of the last headings naming the texts. A heading naming a text
// (by the part of its title before the colon) starts that text's part; a
// plain "Dialogue" heading the next text's; lines before any heading
// belong to the first text.
func englishParts(lines []string, texts []Text) map[int][]string {
	if len(texts) == 0 {
		return nil
	}
	keys := map[string]int{}
	for i, t := range texts {
		if k := titleKey(t.Title); k != "" {
			if _, dup := keys[k]; !dup {
				keys[k] = i
			}
		}
	}
	// which text a heading line starts: its index, -2 for the next text,
	// -1 when it is no heading.
	which := func(t string) int {
		if len([]rune(t)) > 120 || hanOf(t) > 0 || isStage(t) {
			return -1
		}
		if i, ok := keys[titleKey(t)]; ok && len([]rune(t)) < 80 {
			return i
		}
		if textHead.MatchString(t) || strings.HasPrefix(t, "Dialogue") && len([]rune(t)) < 60 {
			if _, speech := latinSpeech(t); !speech {
				return -2
			}
		}
		return -1
	}
	start := -1
	for i, line := range lines {
		if t := trim(line); heading(t, "English Text") || t == "English" {
			start = i + 1
		}
	}
	if start < 0 {
		var heads []int
		for i, line := range lines {
			if which(trim(line)) != -1 {
				heads = append(heads, i)
			}
		}
		if len(heads) < len(texts) {
			return nil
		}
		start = heads[len(heads)-len(texts)]
	}
	parts := map[int][]string{}
	cur, next := 0, 0
	for _, line := range lines[start:] {
		t := trim(line)
		switch w := which(t); {
		case w >= 0:
			cur, next = w, w+1
			continue
		case w == -2:
			cur = next
			next++
			continue
		}
		if isEnglishLine(t) && !isStage(t) && cur < len(texts) {
			parts[cur] = append(parts[cur], t)
		}
	}
	return parts
}

// pairEnglish gives each text's lines their English from its part.
func pairEnglish(texts []Text, parts map[int][]string) {
	for ti := range texts {
		part, ok := parts[ti]
		if !ok {
			debugf("  text %d: no English part\n", ti)
			continue
		}
		b := readUnits(part, englishSentences)
		debugf("  text %d: han lines %d, english units %d (turns %t)\n", ti, len(texts[ti].Lines), len(b.units), b.turns)
		texts[ti].Lines = alignEnglish(texts[ti].Lines, b.units)
	}
}
