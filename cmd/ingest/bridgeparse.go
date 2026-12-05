package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Bridge is all in Chinese but its word lists: a lesson opens with its
// number (第一课) and title, then the text, then numbered sections with
// short centred headings: the words (生词) and names (专名), words in use
// (词语例释), grammar (语法), a supplementary text (副课文) with its own
// words, and exercises (练习), which are skipped. A word list's row is
// the word, its part of speech in Chinese, pinyin (read without tone
// marks), English and a grade; a line in another language follows it.

// readBridge reads Bridge's scanned book, all of it, into lessons.
func readBridge(o options, tmp string) ([]Lesson, error) {
	tool, err := ocrTool(o.cache)
	if err != nil {
		return nil, err
	}
	s := scanned{path: filepath.Join(o.books, bridgeBook), tool: tool, cache: o.cache}
	count, err := s.count()
	if err != nil {
		return nil, err
	}
	pages, err := scannedLines(s, 1, count, tmp)
	evict(s.path)
	if err != nil {
		return nil, err
	}
	var lessons []Lesson
	for _, l := range parseBridge(flatten(pages)) {
		if l.Number >= o.from && l.Number <= o.to {
			lessons = append(lessons, l)
		}
	}
	if len(lessons) == 0 {
		return nil, fmt.Errorf("no lessons %d-%d found in %s", o.from, o.to, bridgeBook)
	}
	return lessons, spellCourse(o, lessons, tool)
}

// opener reports whether a line opens a lesson: a large, short 第N课
// high on its page and centred (the contents list the lessons too,
// smaller and many to a page). The scan misreads the numbers and at
// times the 第, so the shape counts more than the words.
func opener(b bline) bool {
	t := strings.Join(strings.Fields(b.Text), "")
	return b.Y < 0.2 && b.H >= 0.029 && b.X > 0.25 && len([]rune(t)) <= 6 && strings.Contains(t, "课")
}

// titleMark is what may come before a lesson's title: its section's
// number and "课文".
var titleMark = regexp.MustCompile(`^(?:一[、.．\s]+)?(?:[（(【]?课文[)）】:：]?\s*)?`)

// bridgeSection names a section's heading line, or "".
func bridgeSection(b bline) string {
	t := strings.Join(strings.Fields(b.Text), "")
	if b.X < 0.25 || hanOf(t) == 0 || hanOf(t) > 8 || len([]rune(t)) > 10 || endsSentence(t) {
		return ""
	}
	for _, s := range []struct{ word, name string }{
		{"副课文", "supplementary"}, {"生词", "words"}, {"专名", "names"}, {"词语", "usage"},
		{"语法", "grammar"}, {"练习", "exercises"}, {"注释", "notes"},
		{"词汇表", "exercises"}, {"附录", "exercises"}, // the glossary after the last lesson ends it too
	} {
		if strings.Contains(t, s.word) {
			return s.name
		}
	}
	return ""
}

// parseBridge cuts the book's lines into lessons and reads each.
func parseBridge(lines []bline) []Lesson {
	var lessons []Lesson
	start, number := -1, 0
	flush := func(end int) {
		if start >= 0 {
			lessons = append(lessons, bridgeLesson(lines[start:end], number))
		}
	}
	for i, b := range lines {
		if opener(b) { // lessons are counted: the scan misreads their numbers
			flush(i)
			start, number = i, number+1
		}
	}
	flush(len(lines))
	return lessons
}

// bridgeLesson reads one lesson's lines, its opener first.
func bridgeLesson(lines []bline, number int) Lesson {
	l := Lesson{Level: 1, Number: number}
	parts := map[string][]bline{}
	order := []string{}
	cur := "text"
	end := len(lines)
	for i, b := range lines[1:] {
		sec := bridgeSection(b)
		if sec == "" {
			parts[cur] = append(parts[cur], b)
			continue
		}
		if sec == "words" && strings.HasPrefix(cur, "supplementary") {
			sec = "supplementary words"
		}
		if sec == "exercises" {
			end = i + 1
			break
		}
		cur = sec
		order = append(order, sec)
	}
	debugf("  lesson %d: sections %v\n", number, order)
	text := parts["text"]
	if len(text) > 0 && hanOf(text[0].Text) > 0 && hanOf(text[0].Text) <= 16 && (text[0].X > 0.2 || !endsSentence(text[0].Text)) {
		l.TitleZh = cleanWord(titleMark.ReplaceAllString(trim(text[0].Text), ""))
		text = text[1:]
	}
	main := Text{Title: "Text", Vocab: append(bridgeWords(parts["words"]), bridgeWords(parts["names"])...)}
	main.Lines, main.Narrative = bridgeText(text)
	l.Texts = append(l.Texts, main)
	if sup := parts["supplementary"]; len(sup) > 0 {
		t := Text{Title: "Supplementary text", Vocab: bridgeWords(parts["supplementary words"])}
		if hanOf(sup[0].Text) <= 16 && !endsSentence(sup[0].Text) && sup[0].X > 0.25 {
			t.Title += ": " + cleanChinese(sup[0].Text)
			sup = sup[1:]
		}
		t.Lines, t.Narrative = bridgeText(sup)
		if len(t.Lines) > 0 {
			l.Texts = append(l.Texts, t)
		}
	}
	l.Grammar = append(bridgePoints(parts["usage"], true), bridgePoints(parts["grammar"], false)...)
	for i := range l.Grammar {
		l.Grammar[i].Number = i + 1
	}
	l.OCR = ocrCount(lines[:end])
	return l
}

// bridgeText reads a text: prose a line a sentence, or a dialogue a line
// a turn. Lines set right (a source, a signature) and page numbers are
// left out.
func bridgeText(lines []bline) ([]Line, bool) {
	var kept []string
	turns := 0
	for _, b := range lines {
		t := trim(strings.ReplaceAll(b.Text, ":", "："))
		if b.X > 0.45 || hanOf(t) == 0 || !mostlyChinese(t) {
			continue
		}
		if _, _, ok := turn(t); ok {
			turns++
		}
		kept = append(kept, t)
	}
	if turns >= 3 {
		return textUnits(kept)
	}
	var out []Line
	for _, s := range splitSentences(cleanChinese(strings.Join(kept, ""))) {
		if hanOf(s) > 0 {
			out = append(out, Line{Chinese: s})
		}
	}
	return out, true
}

// Bridge's parts of speech, in Chinese.
var zhPOS = map[string]string{
	"名": "n", "动": "v", "形": "adj", "副": "adv", "介": "prep", "连": "conj", "量": "m", "代": "pr",
	"助": "part", "数": "num", "叹": "interj", "能愿": "mv", "助动": "aux", "象声": "onom", "动量": "m",
}

var (
	zhPOSMark = regexp.MustCompile(`[(（]\s*(\p{Han}{1,2})\s*[)）]?`)
	gradeMark = regexp.MustCompile(`\s*[甲乙丙丁超]\s*$`)
)

// bridgeRow reads a word-list row.
func bridgeRow(t string) (w Word, printed string, ok bool) {
	t = trim(numberMark.ReplaceAllString(trim(t), ""))
	t = strings.TrimLeft(t, "0123456789.、．。 ")
	fs := fields(t)
	if len(fs) < 2 {
		return Word{}, "", false
	}
	head := strings.Fields(fs[0])
	if len(head) == 0 || hanOf(head[0]) == 0 || hanOf(head[0]) > 8 || latinOf(head[0]) > 0 {
		return Word{}, "", false
	}
	w.Chinese = cleanWord(head[0])
	rest := strings.Join(append(head[1:], fs[1:]...), " ")
	if m := zhPOSMark.FindStringSubmatch(rest); m != nil {
		w.POS = zhPOS[m[1]]
		rest = strings.Replace(rest, m[0], " ", 1)
	}
	rest = gradeMark.ReplaceAllString(strings.NewReplacer("（", " ", "）", " ", "(", " ", ")", " ").Replace(rest), "")
	if hanOf(rest) > 0 || latinOf(rest) == 0 {
		return Word{}, "", false
	}
	printed, meaning := pinyinPrefix(rest, len(hanOnly(w.Chinese)))
	if printed == "" {
		if words := strings.Fields(rest); len(words) > 1 {
			printed, meaning = words[0], strings.Join(words[1:], " ")
		}
	}
	w.Meaning = cleanEnglish(meaning)
	return w, printed, w.Chinese != "" && w.Meaning != ""
}

// bridgeWords reads the rows of a word list, leaving out the line in
// another language under each.
func bridgeWords(lines []bline) []Word {
	var words []Word
	for _, b := range lines {
		if w, printed, ok := bridgeRow(b.Text); ok {
			w.printed = printed
			words = append(words, w)
		}
	}
	return words
}

// bridgePoints reads the points of a section on words in use or grammar,
// each a numbered heading at the margin, explanation in Chinese wrapped to
// the margin, and examples indented further. A word in use is its point's
// heading; a grammar point's pattern is found from its heading and
// explanation, if they name one.
func bridgePoints(lines []bline, words bool) []GrammarPoint {
	var points []GrammarPoint
	var headings []string       // as printed
	margin := map[int]float64{} // the margin of each page
	for _, b := range lines {
		if m, ok := margin[b.Page]; (!ok || b.X < m) && hanOf(b.Text) > 0 {
			margin[b.Page] = b.X
		}
	}
	for _, b := range lines {
		t := trim(b.Text)
		if hanOf(t) == 0 || b.X > 0.45 {
			continue
		}
		x := b.X - margin[b.Page]
		title, heading := bridgeHeading(t, x)
		switch {
		case heading:
			points = append(points, GrammarPoint{Title: title})
			headings = append(headings, t)
		case len(points) == 0:
		case x >= 0.08:
			p := &points[len(points)-1]
			zh := cleanChinese(strings.ReplaceAll(exampleMark.ReplaceAllString(t, ""), ":", "："))
			if n := len(p.Examples); n > 0 && !endsSentence(p.Examples[n-1].Chinese) {
				p.Examples[n-1].Chinese = cleanChinese(p.Examples[n-1].Chinese + zh)
				continue
			}
			p.Examples = append(p.Examples, Example{Chinese: zh})
		default:
			p := &points[len(points)-1]
			if len([]rune(p.Explanation)) < 600 {
				p.Explanation = cleanChinese(p.Explanation + t)
			}
		}
	}
	var kept []GrammarPoint
	for i, p := range points {
		if len(p.Examples) > 0 || p.Explanation != "" {
			if words {
				p.Pattern = dots.ReplaceAllString(p.Title, "…")
			} else {
				p.Pattern = bridgePattern(headings[i], p.Explanation)
			}
			p.NoPattern = p.Pattern == ""
			kept = append(kept, p)
		}
	}
	return kept
}
