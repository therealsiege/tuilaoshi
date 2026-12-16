package main

import (
	"strings"
	"time"
)

// The shape of a course once read: lessons of texts (dialogues and
// narratives) with their vocabulary, and grammar points. A source reads a
// book into lessons; the writer turns lessons into wiki pages and episodes.

// Lesson is one lesson of a course.
type Lesson struct {
	Level    int    // the book's level (Integrated Chinese 1 or 2)
	Number   int    // the lesson number within the level
	Title    string // English title, e.g. "Greetings"
	TitleZh  string // Chinese title
	TitlePin string // its pinyin
	Texts    []Text
	Grammar  []GrammarPoint
	OCR      ocrCounts // for a scanned book, how sure the OCR was
}

// Text is a dialogue or narrative with the vocabulary it introduces.
type Text struct {
	Title     string // e.g. "Dialogue I: Greetings"
	Narrative bool   // prose rather than speakers' turns
	Lines     []Line
	Vocab     []Word
	Audio     *Clip // where the text is read, once found
}

// Line is one spoken line, timed once aligned with the recording.
type Line struct {
	Speaker, Chinese, Pinyin, English string
	Start, End                        time.Duration // within the text's clip
	Timed                             bool          // the timing came from the recording, not interpolation
	Translated                        bool          // the English was written by the tool, not the book
}

// Word is one vocabulary entry.
type Word struct {
	Chinese, Pinyin, POS, Meaning string
	Example                       *Example // a sentence of the lesson using it
	printed                       string   // the pinyin a scan shows, without tone marks
}

// GrammarPoint is one grammar note of a lesson.
type GrammarPoint struct {
	Number      int
	Title       string // e.g. "The Verb 是 (shì)"
	Pattern     string // what it teaches, "" to take the Chinese in its title
	NoPattern   bool   // the book names none, and the title isn't one
	Explanation string
	Examples    []Example
	Link        string // an existing wiki grammar page it matches, once linked
	Page        string // the course's own page for it, when there is none
}

// keys are the Chinese words of a point's pattern, if it has one.
func (g *GrammarPoint) keys() []string {
	if g.NoPattern {
		return nil
	}
	if g.Pattern != "" {
		return hanKeys(g.Pattern)
	}
	return hanKeys(g.Title)
}

// pattern is what a point's page shows as its pattern, "" for none.
func (g *GrammarPoint) pattern() string {
	switch p := strings.Join(g.keys(), " / "); {
	case g.NoPattern || g.Pattern != "":
		return g.Pattern
	case p != "":
		return p
	}
	return g.Title
}

// Example is an example sentence.
type Example struct {
	Chinese, Pinyin, English string
}

// Clip is the part of a recording where a text is read.
type Clip struct {
	Source     string        // the recording (an mp3)
	Start, End time.Duration // within Source
}
