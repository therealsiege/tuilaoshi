package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// An Integrated Chinese lesson, as text: a title, then for each text
// (dialogue or narrative) a heading, its vocabulary table and the text in
// characters; its pinyin either beside it or in a pinyin section; then
// grammar, drills, and the texts in English. Headings vary from lesson to
// lesson, so the parts are found by their shape more than their names.

var (
	tabRuns    = regexp.MustCompile(`\t+`)
	numberMark = regexp.MustCompile(`^\(?\s*\d{1,2}\s*[.)]\s*`)
	speakerSep = regexp.MustCompile(`[﹕：]`)
)

func trim(s string) string { return strings.TrimSpace(s) }

// fields splits a line at its runs of tabs, dropping empty fields.
func fields(s string) []string {
	var out []string
	for _, f := range tabRuns.Split(trim(s), -1) {
		if f = trim(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func hanOf(s string) int { h, _ := counts(s); return h }

func latinOf(s string) int { _, l := counts(s); return l }

// heading reports whether a line is a short heading starting with word.
func heading(line, word string) bool {
	t := trim(line)
	return strings.HasPrefix(t, word) && len([]rune(t)) < 40 && hanOf(t) == 0
}

// stopHeading ends a text's part of the lesson: what follows is notes on
// language, grammar, drills or the texts again in another form.
func stopHeading(line string) bool {
	for _, w := range []string{"Functional", "Supplementary", "Grammar", "Pattern", "Pronunciation", "English Text", "Pinyin Text"} {
		if heading(line, w) {
			return true
		}
	}
	return false
}

// parseLesson reads a lesson's text (simplified, standard pinyin).
func parseLesson(text string, level, number int) Lesson {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	l := Lesson{Level: level, Number: number}
	l.Title, l.TitleZh, l.TitlePin = lessonTitle(lines)

	var vocabAt []int
	for i, line := range lines {
		if heading(line, "Vocabulary") {
			vocabAt = append(vocabAt, i)
		}
	}
	for k, v := range vocabAt {
		end := len(lines)
		if k+1 < len(vocabAt) {
			end = vocabAt[k+1]
		}
		for i := v + 1; i < end; i++ {
			if stopHeading(lines[i]) {
				end = i
				break
			}
		}
		t := Text{Title: textTitle(lines, v, k), Vocab: parseVocab(lines[v+1 : end])}
		t.Lines, t.Narrative = hanText(lines[v+1 : end])
		l.Texts = append(l.Texts, t)
	}
	l.Grammar = parseGrammar(lines, vocabAt)
	pairPinyin(l.Texts, pinyinBlocks(lines))
	pairEnglish(l.Texts, englishParts(lines, l.Texts))
	return l
}

// lessonTitle finds the English title ("Lesson 2: Family"), the Chinese
// title and its pinyin in the first lines.
func lessonTitle(lines []string) (en, zh, pin string) {
	for i := 0; i < len(lines) && i < 8; i++ {
		t := trim(lines[i])
		switch {
		case en == "" && strings.HasPrefix(t, "Lesson"):
			if f := fields(t); len(f) > 1 {
				en = f[len(f)-1]
			} else if _, after, ok := strings.Cut(t, ":"); ok {
				en = trim(after)
			} else if w := strings.Fields(t); len(w) > 2 {
				en = strings.Join(w[2:], " ")
			}
		case zh == "" && hanOf(t) >= 2 && mostlyChinese(t):
			f := fields(t)
			zh = cleanChinese(f[len(f)-1])
		case zh != "" && pin == "" && t != "" && hanOf(t) == 0:
			f := fields(t)
			pin = trim(f[len(f)-1])
		}
	}
	return en, zh, pin
}

// textTitle is the line just above a vocabulary heading ("Dialogue I:
// ..."), or a plain name when there is none.
func textTitle(lines []string, vocab, k int) string {
	for i := vocab - 1; i >= 0 && i >= vocab-3; i-- {
		if t := trim(lines[i]); t != "" {
			if len([]rune(t)) < 90 && !isVocabEntry(lines[i]) {
				return cleanEnglish(t)
			}
			break
		}
	}
	return "Text " + []string{"I", "II", "III", "IV"}[min(k, 3)]
}

// isVocabEntry reports whether a line is a row of a vocabulary table:
// a number, the word, its pinyin, part of speech and meaning, separated by
// tabs (proper nouns have no part of speech; some rows have no number).
func isVocabEntry(raw string) bool {
	t := trim(raw)
	numbered := numberMark.MatchString(t)
	if !numbered && raw == t {
		return false
	}
	f := fields(numberMark.ReplaceAllString(t, ""))
	if len(f) < 3 || hanOf(f[0]) == 0 || hanOf(f[0]) > 10 || hanOf(f[1]) > 0 || latinOf(f[1]) == 0 {
		return false
	}
	return latinOf(f[0]) <= 2
}

// cleanWord strips a vocabulary word of the book's markers.
func cleanWord(s string) string {
	s = cleanChinese(s)
	return strings.Join(strings.Fields(s), "")
}

// parseVocab reads the vocabulary rows among lines; a row's meaning may
// wrap onto lines of their own.
func parseVocab(lines []string) []Word {
	var words []Word
	for _, raw := range lines {
		if isVocabEntry(raw) {
			f := fields(numberMark.ReplaceAllString(trim(raw), ""))
			w := Word{Chinese: cleanWord(f[0]), Pinyin: cleanEnglish(f[1])}
			if len(f) >= 4 {
				w.POS, w.Meaning = f[2], cleanEnglish(strings.Join(f[3:], " "))
			} else {
				w.Meaning = cleanEnglish(f[2])
			}
			if w.Chinese != "" {
				words = append(words, w)
			}
			continue
		}
		t := trim(raw)
		if len(words) == 0 || t == "" || hanOf(t) > 0 || pinyin.HasToneMark(t) {
			continue
		}
		last := &words[len(words)-1]
		open := strings.Count(last.Meaning, "(") > strings.Count(last.Meaning, ")")
		if open || raw != t && len(fields(raw)) == 1 && !strings.HasPrefix(t, "(") {
			last.Meaning = cleanEnglish(last.Meaning + " " + t)
		}
	}
	return words
}

// turn splits a line "Speaker﹕speech" when it is one. A narrated quote,
// 妈妈说：“…”, a verb of saying before a quotation mark, is not.
func turn(t string) (speaker, speech string, ok bool) {
	loc := speakerSep.FindStringIndex(t)
	if loc == nil {
		return "", "", false
	}
	who := cleanWord(t[:loc[0]])
	if n := len([]rune(who)); n == 0 || n > 6 || hanOf(who) != n {
		return "", "", false
	}
	speech = trim(t[loc[1]:])
	last, _ := utf8.DecodeLastRuneInString(who)
	if strings.ContainsRune(sayingVerbs, last) && strings.IndexAny(speech, "“「\"") == 0 {
		return "", "", false
	}
	return who, speech, true
}

// sayingVerbs end a narrated quote's lead-in: 他说, 我问, 她回答.
const sayingVerbs = "说问道喊答叫想笑"

// isStage reports a stage direction or note in English: a line in
// parentheses with at most a Chinese name in it.
func isStage(t string) bool {
	open := strings.HasPrefix(t, "(") || strings.HasPrefix(t, "（")
	closed := strings.HasSuffix(t, ")") || strings.HasSuffix(t, "）")
	return open && (hanOf(t)*4 < latinOf(t) || closed && !numberMark.MatchString(t))
}

// isRule reports a separator line: only symbols, no words.
func isRule(t string) bool {
	return t != "" && hanOf(t) == 0 && latinOf(t) == 0 && !strings.ContainsAny(t, "0123456789")
}

// hanText finds the text in characters among a text's lines: the longest
// run of Chinese lines (turns or prose), skipping blank lines and stage
// directions. It reports whether the text is prose.
func hanText(lines []string) ([]Line, bool) {
	type block struct{ lines []string }
	var blocks []block
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, block{cur})
		}
		cur = nil
	}
	for _, raw := range lines {
		t := trim(raw)
		switch {
		case t == "" || isStage(t) || isRule(t):
			continue
		case isVocabEntry(raw) || numberMark.MatchString(t):
			flush()
		case hanOf(t) > 0 && mostlyChinese(t):
			cur = append(cur, t)
		default:
			flush()
		}
	}
	flush()
	best, most := -1, 15
	for i, b := range blocks {
		if n := hanOf(strings.Join(b.lines, "")); n > most {
			best, most = i, n
		}
	}
	if best < 0 {
		return nil, false
	}
	return textUnits(blocks[best].lines)
}

// textUnits turns a text's lines into spoken lines: each turn one line
// (its wrapped lines joined), prose a line a sentence, a short line with
// no sentence in it (a date, a greeting) a line of its own.
func textUnits(lines []string) ([]Line, bool) {
	turns := 0
	for _, t := range lines {
		if _, speech, ok := turn(t); ok && speech != "" {
			turns++
		}
	}
	dialogue := turns >= 2
	var out []Line
	prose := ""
	flushProse := func() {
		for _, s := range splitSentences(prose) {
			if c := cleanChinese(s); hanOf(c) > 0 {
				out = append(out, Line{Chinese: c})
			}
		}
		prose = ""
	}
	for _, t := range lines {
		if who, speech, ok := turn(t); ok && speech != "" && dialogue {
			out = append(out, Line{Speaker: who, Chinese: cleanChinese(speech)})
			continue
		}
		if dialogue && len(out) > 0 {
			out[len(out)-1].Chinese = cleanChinese(out[len(out)-1].Chinese + t)
			continue
		}
		short := hanOf(t) <= 12 && !strings.ContainsAny(t, "。！？")
		if short && (prose == "" || endsSentence(prose)) {
			flushProse()
			out = append(out, Line{Chinese: cleanChinese(speakerSep.ReplaceAllString(t, "："))})
			continue
		}
		prose += t
	}
	flushProse()
	return out, !dialogue
}

// titleKey is the part of a title before its colon, for finding the same
// text again in the English section: "Dialogue I: ..." gives "dialogue i".
func titleKey(s string) string {
	s, _, _ = strings.Cut(trim(s), ":")
	return strings.ToLower(strings.Join(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " "))
}
