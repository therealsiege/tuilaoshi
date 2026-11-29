package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Integrated Chinese Level 2 is scanned, a PDF a lesson: the texts (a
// narrative and a dialogue) in traditional characters and again in
// simplified (a page of either is sometimes missing), the vocabulary
// with proper nouns, grammar, more notes, and the texts in pinyin. The
// scan reads pinyin without tone marks, so the pinyin is spelled anew;
// the book gives the texts no English.

// readIC2 reads Level 2's scanned lessons.
func readIC2(o options, tmp string) ([]Lesson, error) {
	tool, err := ocrTool(o.cache)
	if err != nil {
		return nil, err
	}
	paths, err := filepath.Glob(filepath.Join(o.books, "Level 2", "Textbook", "Lesson*.PDF"))
	if err != nil {
		return nil, err
	}
	files := map[int]string{}
	for _, p := range paths {
		if n, err := strconv.Atoi(digits.FindString(filepath.Base(p))); err == nil {
			files[n] = p
		}
	}
	var numbers []int
	for n := range files {
		if n >= o.from && n <= o.to {
			numbers = append(numbers, n)
		}
	}
	sort.Ints(numbers)
	if len(numbers) == 0 {
		return nil, fmt.Errorf("no Level 2 lessons %d-%d under %s", o.from, o.to, o.books)
	}
	var lessons []Lesson
	for _, n := range numbers {
		s := scanned{path: files[n], tool: tool, cache: o.cache}
		count, err := s.count()
		if err != nil {
			return nil, err
		}
		lines, err := scannedLines(s, 1, count, tmp)
		evict(files[n])
		if err != nil {
			return nil, fmt.Errorf("lesson %d: %w", n, err)
		}
		lessons = append(lessons, parseIC2(lines, n))
	}
	return lessons, spellCourse(o, lessons, tool)
}

// heading gives a short line of English words alone (a section's
// heading) in lower case, or "".
func sectionHeading(b bline) string {
	t := trim(b.Text)
	if hanOf(t) > 0 || strings.ContainsAny(t, "0123456789") || len(strings.Fields(t)) > 4 || latinOf(t) < 4 {
		return ""
	}
	return strings.ToLower(strings.Join(strings.Fields(t), " "))
}

// flat is the lines of a lesson in order, with each one's page.
func flatten(pages [][]bline) []bline {
	var out []bline
	for _, p := range pages {
		out = append(out, p...)
	}
	return out
}

func findHeading(lines []bline, from int, match func(string) bool) int {
	for i := max(from, 0); i < len(lines); i++ {
		if h := sectionHeading(lines[i]); h != "" && match(h) {
			return i
		}
	}
	return -1
}

func is(words ...string) func(string) bool {
	return func(h string) bool {
		for _, w := range words {
			if strings.HasPrefix(h, w) {
				return true
			}
		}
		return false
	}
}

// parseIC2 reads one lesson's lines.
func parseIC2(pages [][]bline, number int) Lesson {
	l := Lesson{Level: 2, Number: number}
	lines := flatten(pages)
	vocab := findHeading(lines, 0, is("vocabulary"))
	if vocab < 0 {
		return l
	}
	grammar := findHeading(lines, vocab+1, is("grammar"))
	if grammar < 0 {
		grammar = len(lines)
	}
	end := findHeading(lines, grammar+1, is("pinyin", "narrative", "dialogue", "english"))
	if end < 0 {
		end = len(lines)
	}
	var textPages [][]bline
	for _, p := range pages {
		if len(p) > 0 && p[0].Page < lines[vocab].Page {
			textPages = append(textPages, p)
		}
	}
	l.TitleZh, l.Texts = ic2Texts(textPages)
	vocabEnd := grammar // notes on the words may follow them
	if notes := findHeading(lines, vocab+1, is("notes")); notes >= 0 && notes < grammar {
		vocabEnd = notes
	}
	words := ic2Vocab(lines[vocab+1 : vocabEnd])
	if len(l.Texts) > 0 {
		l.Texts[0].Vocab = words
	}
	if grammar < end {
		l.Grammar = scannedGrammar(lines[grammar+1 : end])
	}
	l.OCR = ocrCount(lines[:end])
	return l
}

// ic2Texts reads the texts from their pages: of a page in both scripts
// the simplified is kept, then the lines are the narrative before the
// "Dialogue" heading (or the first turn) and the dialogue after.
func ic2Texts(pages [][]bline) (title string, texts []Text) {
	type page struct {
		lines     []bline
		han, trad int
	}
	var kept []page
	for _, ls := range pages {
		p := page{lines: ls}
		for _, b := range ls {
			p.han += hanOf(b.Text)
			p.trad += b.Trad
		}
		if p.han < 10 {
			continue
		}
		dup := -1
		for k := range kept {
			if similar(pageText(p.lines), pageText(kept[k].lines)) > 0.8 {
				dup = k
			}
		}
		debugf("  text page %d: han %d trad %d dup %d\n", ls[0].Page, p.han, p.trad, dup)
		switch {
		case dup < 0:
			kept = append(kept, p)
		case p.trad*kept[dup].han < kept[dup].trad*p.han:
			kept[dup] = p // the simplified original reads better than a conversion
		}
	}
	var all []bline
	for _, p := range kept {
		all = append(all, dropStray(p.lines)...)
	}
	debugf("  kept %d pages, %d lines\n", len(kept), len(all))
	var narrative, dialogue []string
	inDialogue := false
	for i, b := range all {
		t := trim(b.Text)
		switch h := sectionHeading(b); {
		case h == "dialogue":
			inDialogue = true
			continue
		case h != "" || hanOf(t) == 0 || !mostlyChinese(t):
			continue
		case title == "" && i < 3 && strings.HasPrefix(t, "第") && strings.Contains(t, "课"):
			_, after, _ := strings.Cut(t, "课")
			title = cleanWord(after)
			continue
		}
		t = strings.ReplaceAll(t, ":", "：")
		if _, _, ok := turn(t); ok && !inDialogue && len(narrative) == 0 {
			inDialogue = true
		}
		if inDialogue {
			dialogue = append(dialogue, t)
		} else {
			narrative = append(narrative, t)
		}
	}
	if len(narrative) > 0 {
		var units []Line
		for _, s := range splitSentences(cleanChinese(strings.Join(narrative, ""))) {
			units = append(units, Line{Chinese: s})
		}
		texts = append(texts, Text{Title: "Narrative", Narrative: true, Lines: units})
	}
	if len(dialogue) > 0 {
		units, prose := textUnits(dialogue)
		texts = append(texts, Text{Title: "Dialogue", Narrative: prose, Lines: units})
	}
	if debug {
		in, out, turns := 0, 0, 0
		for _, b := range all {
			in += hanOf(b.Text)
		}
		for _, t := range texts {
			for _, l := range t.Lines {
				out += hanOf(l.Chinese)
				if l.Speaker != "" {
					turns++
				}
			}
		}
		debugf("  han on kept pages %d, in texts %d, turns %d\n", in, out, turns)
	}
	return title, texts
}

func pageText(ls []bline) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.Text)
	}
	return b.String()
}

// dropStray drops a page's last line or two when a wide gap sets them
// apart from the text: a caption, or a word of a picture.
func dropStray(ls []bline) []bline {
	for i := max(1, len(ls)-2); i < len(ls); i++ {
		if ls[i].Y-(ls[i-1].Y+ls[i-1].H) > 0.15 {
			return ls[:i]
		}
	}
	return ls
}

// ic2Vocab reads the vocabulary rows; a meaning may wrap onto lines of
// its own, to the right of the word.
func ic2Vocab(lines []bline) []Word {
	var words []Word
	rowX := 0.0
	for _, b := range lines {
		if w, printed, ok := vocabRow(b.Text); ok {
			w.printed = printed
			words = append(words, w)
			rowX = b.X
			continue
		}
		t := trim(b.Text)
		if len(words) > 0 && hanOf(t) == 0 && latinOf(t) > 0 && sectionHeading(b) == "" && b.X > rowX+0.15 {
			last := &words[len(words)-1]
			last.Meaning = cleanEnglish(last.Meaning + " " + t)
		}
	}
	return words
}

// A grammar point's heading: "3. 才 and 就" (a number, a short title).
var scannedPoint = regexp.MustCompile(`^(\d{1,2})\s*[.、．]\s*(\S.{0,80})$`)

// exampleMark is an example's own label: "a.", "(1)", "1)".
var exampleMark = regexp.MustCompile(`^(?:[a-zA-Z]\s*[.)]|\(?\d{1,2}\)|\d{1,2}\.)\s*`)

// scannedGrammar reads numbered grammar points: each a heading, then
// examples (a line of characters, the same again in the other script,
// the English below it, indented) and explanation in English.
func scannedGrammar(lines []bline) []GrammarPoint {
	var points []GrammarPoint
	var ex *Example
	var exLine, enLine bline
	for _, b := range lines {
		t := trim(b.Text)
		if m := scannedPoint.FindStringSubmatch(t); m != nil && len([]rune(t)) <= 60 && !endsSentence(t) {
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
		body := trim(exampleMark.ReplaceAllString(t, ""))
		switch {
		case hanOf(body) >= 3 && mostlyChinese(body):
			zh := cleanChinese(strings.ReplaceAll(body, ":", "："))
			if ex != nil && ex.English == "" && similar(ex.Chinese, zh) > 0.7 {
				if b.Trad < exLine.Trad {
					ex.Chinese, exLine = zh, b
				}
				continue
			}
			p.Examples = append(p.Examples, Example{Chinese: zh})
			ex, exLine = &p.Examples[len(p.Examples)-1], b
		case hanOf(body)*4 < latinOf(body):
			en := cleanEnglish(body)
			switch {
			case ex != nil && ex.English == "" && b.X >= exLine.X-0.01 && len(en) < 200:
				ex.English, enLine = strings.Trim(en, "()[] "), b
			case ex != nil && ex.English != "" && !endsEnglish(ex.English) && abs64(b.X-enLine.X) < 0.02:
				ex.English, enLine = strings.Trim(ex.English+" "+en, "()[] "), b
			case latinOf(en) >= 20:
				ex = nil
				if strings.Count(p.Explanation, "\n\n") < 3 {
					p.Explanation = trim(p.Explanation + "\n\n" + en)
				}
			}
		}
	}
	return points
}

func endsEnglish(s string) bool {
	s = strings.TrimRight(s, ")]\"” ")
	return s == "" || strings.ContainsAny(s[len(s)-1:], ".!?")
}

func abs64(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
