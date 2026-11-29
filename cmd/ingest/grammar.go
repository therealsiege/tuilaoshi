package main

import (
	"regexp"
	"strconv"
	"strings"
)

// A grammar point's heading: "3. The Particle 吗" (no tabs, short).
var pointHead = regexp.MustCompile(`^(\d{1,2})\.\s+(\S.{2,110})$`)

// grammarEnd ends the grammar notes: drills, pronunciation, the texts
// again in pinyin or English.
func grammarEnd(line string) bool {
	t := trim(line)
	for _, w := range []string{"Pattern", "Pronunciation", "English Text", "Pinyin Text"} {
		if heading(t, w) {
			return true
		}
	}
	return t == "English" || t == "Pinyin"
}

// parseGrammar reads the numbered grammar points after the last text:
// each a heading, explanation in English, and examples, each a line of
// characters with its pinyin and English after it.
func parseGrammar(lines []string, vocabAt []int) []GrammarPoint {
	start := -1
	from := 0
	if len(vocabAt) > 0 {
		from = vocabAt[len(vocabAt)-1]
	}
	for i := from; i < len(lines); i++ {
		if heading(lines[i], "Grammar") {
			start = i + 1
			break
		}
	}
	for i := from; start < 0 && i < len(lines); i++ {
		if heading(lines[i], "Supplementary") {
			start = i + 1 // some lessons run their grammar on with no heading
		}
	}
	if start < 0 {
		return nil
	}
	var points []GrammarPoint
	var ex *Example
	for _, raw := range lines[start:] {
		if grammarEnd(raw) {
			break
		}
		t := trim(raw)
		if m := pointHead.FindStringSubmatch(t); m != nil && !strings.Contains(t, "\t") && latinOf(t) >= 3 {
			if n, _ := strconv.Atoi(m[1]); n == len(points)+1 { //nolint:errcheck // digits
				points = append(points, GrammarPoint{Number: n, Title: cleanEnglish(m[2])})
				ex = nil
				continue
			}
		}
		if len(points) == 0 || t == "" {
			continue
		}
		p := &points[len(points)-1]
		body := trim(numberMark.ReplaceAllString(t, ""))
		switch {
		case hanOf(body) >= 2 && mostlyChinese(body):
			p.Examples = append(p.Examples, Example{Chinese: cleanChinese(strings.Join(fields(body), " "))})
			ex = &p.Examples[len(p.Examples)-1]
		case ex != nil && ex.Pinyin == "" && ex.English == "" && isPinyinLine(body):
			ex.Pinyin = cleanEnglish(body)
		case ex != nil && ex.English == "" && isEnglishLine(body) && len(body) < 200:
			ex.English = strings.Trim(cleanEnglish(body), "()[] ")
		case hanOf(body)*4 < latinOf(body) && latinOf(body) >= 30:
			ex = nil
			if strings.Count(p.Explanation, "\n\n") < 3 {
				p.Explanation = trim(p.Explanation + "\n\n" + cleanEnglish(strings.ReplaceAll(body, "\t", " ")))
			}
		}
	}
	return points
}
