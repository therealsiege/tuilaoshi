package mobile

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/segment"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Reading on the phone: the wiki's readings, the dialogues of the
// learner's courses and episodes (wiki/private, which ships only in the
// learner's own build), and the journey episodes the pilgrimage has
// reached, split into words and glossed, as the Mac's reader does.

type readingItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Tag   string `json:"tag"`
}

type token struct {
	Text    string `json:"text"`
	Word    bool   `json:"word"`
	Pinyin  string `json:"pinyin,omitempty"`
	English string `json:"english,omitempty"`
	InDeck  bool   `json:"inDeck,omitempty"`
}

type readingLine struct {
	Speaker string  `json:"speaker,omitempty"`
	Tokens  []token `json:"tokens"`
	English string  `json:"english,omitempty"`
	Pinyin  string  `json:"pinyin,omitempty"`
	StartMs int64   `json:"startMs,omitempty"` // where the line is spoken in the audio
	EndMs   int64   `json:"endMs,omitempty"`
}

// Readings lists what can be read, as JSON: the wiki's readings, the
// learner's course dialogues and episodes, then the scenes of the
// chapters and the journey episodes reached so far.
func (c *Core) Readings() (string, error) {
	readings, err := c.store.ListPagesByType("reading")
	if err != nil {
		return "", err
	}
	out := []readingItem{}
	for _, p := range readings {
		out = append(out, readingItem{ID: "page:" + p.Path, Title: p.Title, Tag: p.Level})
	}
	private, err := c.store.PrivateEpisodes()
	if err != nil {
		return "", err
	}
	for _, e := range private {
		tag := e.Course
		if tag == "" {
			tag = "your episode"
		}
		out = append(out, readingItem{ID: "private:" + e.Source, Title: e.Title, Tag: tag})
	}
	chapters, err := c.chapterReadings()
	if err != nil {
		return "", err
	}
	out = append(out, chapters...)
	eps, err := c.reachedEpisodes()
	if err != nil {
		return "", err
	}
	for _, e := range eps {
		out = append(out, readingItem{ID: "episode:" + e.Title, Title: e.Title, Tag: "journey episode"})
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func (c *Core) reachedEpisodes() ([]model.Episode, error) {
	pages, err := c.store.ListPages()
	if err != nil {
		return nil, err
	}
	cleared, err := c.store.ClearedStages()
	if err != nil {
		return nil, err
	}
	return journey.ReachedEpisodes(journey.Pilgrimage(pages, cleared).Tribulation), nil
}

// episodeLines are an episode's lines for reading, with their timings.
func episodeLines(e model.Episode) []readingLine {
	var lines []readingLine
	for _, l := range e.Lines {
		en := l.English
		if l.Original {
			en = "原文, from the novel: " + en
		}
		lines = append(lines, readingLine{Speaker: l.Speaker, Tokens: []token{{Text: l.Chinese}}, English: en, Pinyin: l.Pinyin,
			StartMs: l.Start.Milliseconds(), EndMs: l.End.Milliseconds()})
	}
	return lines
}

// Reading opens one item from Readings, or a told chapter ("story:N",
// see Storyteller), as JSON: its title, its audio when
// it has a recording, and its lines split into words. Each word is
// glossed by the text's own vocabulary first and then the learner's
// decks, and carries its pinyin: from the line's own pinyin, else the
// glosses, else the characters' readings in the decks.
func (c *Core) Reading(id string) (string, error) {
	c.mu.Lock()
	c.forgotten = map[string]bool{} // a new visit: its words can be marked again
	c.mu.Unlock()
	kind, key, _ := strings.Cut(id, ":")
	var title, audio string
	var lines []readingLine
	var vocab []model.Card
	dict := pinyin.NewDict() // readings of characters, for words with no other pinyin
	switch kind {
	case "page":
		p, err := c.store.ReadPage(key)
		if err != nil {
			return "", err
		}
		title, vocab = p.Title, wiki.ReadingVocab(p)
		for _, l := range wiki.ReadingText(p.Body) {
			lines = append(lines, readingLine{Tokens: []token{{Text: l}}})
		}
	case "story":
		var err error
		if title, lines, vocab, err = c.storyReading(key); err != nil {
			return "", err
		}
	case "chapter":
		var err error
		if title, lines, err = c.chapterReading(key); err != nil {
			return "", err
		}
		if vocab, err = c.chapterVocab(); err != nil {
			return "", err
		}
	case "private":
		eps, err := c.store.PrivateEpisodes()
		if err != nil {
			return "", err
		}
		for _, e := range eps {
			if e.Source == key {
				title, audio, lines = e.Title, e.Audio, episodeLines(e)
			}
			for _, l := range e.Lines {
				dict.AddText(l.Chinese, l.Pinyin)
			}
		}
	case "episode":
		eps, err := c.reachedEpisodes()
		if err != nil {
			return "", err
		}
		for _, e := range eps {
			if e.Title == key {
				title, vocab, lines = e.Title, journey.StoryGlossary(), episodeLines(e)
			}
		}
	}
	if title == "" {
		return "", fmt.Errorf("nothing to read called %q", id)
	}
	gloss, err := c.glosser(vocab, dict)
	if err != nil {
		return "", err
	}
	for i := range lines {
		lines[i].Tokens = gloss(lines[i].Tokens[0].Text, lines[i].Pinyin)
	}
	data, err := json.Marshal(map[string]any{"title": title, "audio": audio, "lines": lines})
	return string(data), err
}

// glosser splits a line into words (with the line's own pinyin, when it
// has some), each glossed by vocab first and then the learner's decks;
// dict, filled with the decks' and vocab's readings, gives the pinyin of
// words with no other.
func (c *Core) glosser(vocab []model.Card, dict *pinyin.Dict) (func(text, linePinyin string) []token, error) {
	decks, err := c.decks()
	if err != nil {
		return nil, err
	}
	glossary := map[string]model.Card{}
	known := map[string]bool{}
	for w, cs := range decks {
		glossary[w], known[w] = cs[0], true
		dict.Add(w, cs[0].Pinyin)
	}
	for _, v := range vocab {
		glossary[v.Chinese], known[v.Chinese] = v, true // the text's own meaning first
		dict.Add(v.Chinese, v.Pinyin)
	}
	return func(text, linePinyin string) []token {
		return glossLine(text, linePinyin, known, glossary, decks, dict)
	}, nil
}

// pinyinOf is text's pinyin, word by word as gloss reads it.
func pinyinOf(gloss func(text, linePinyin string) []token, text string) string {
	var parts []string
	for _, t := range gloss(text, "") {
		if t.Pinyin != "" {
			parts = append(parts, t.Pinyin)
		}
	}
	return strings.Join(parts, " ")
}

// Gloss splits a line of Chinese met on the road or in town into words,
// as JSON tokens like Reading's, each glossed with pinyin and English by
// the learner's decks and the journey's story words where they know it.
func (c *Core) Gloss(text string) (string, error) {
	gloss, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	toks := gloss(text, "")
	if toks == nil {
		toks = []token{}
	}
	data, err := json.Marshal(toks)
	return string(data), err
}

// glossLine splits a line into words with their pinyin and meanings.
func glossLine(text, linePinyin string, known map[string]bool, glossary map[string]model.Card, decks map[string][]model.Card, dict *pinyin.Dict) []token {
	syl := pinyin.ForHan(text, linePinyin) // a syllable a character, when the line's pinyin spells it
	han := 0
	var toks []token
	for _, t := range segment.Split(text, known) {
		tok := token{Text: t.Text, Word: t.Word}
		n := 0
		for _, r := range t.Text {
			if unicode.Is(unicode.Han, r) {
				n++
			}
		}
		if g, ok := glossary[t.Text]; ok && t.Word {
			tok.Pinyin, tok.English, tok.InDeck = g.Pinyin, g.English, len(decks[t.Text]) > 0
		}
		if t.Word && n > 0 {
			switch {
			case syl != nil && han+n <= len(syl):
				// The gloss keeps its spaces (Huāguǒ Shān) where both spell the same.
				if as := strings.Join(syl[han:han+n], ""); !strings.EqualFold(as, strings.ReplaceAll(tok.Pinyin, " ", "")) {
					tok.Pinyin = as
				}
			case tok.Pinyin == "":
				tok.Pinyin = dict.Word(t.Text)
			}
		}
		han += n
		toks = append(toks, tok)
	}
	return toks
}

func (c *Core) decks() (map[string][]model.Card, error) {
	cards, err := c.store.DrillableCards()
	if err != nil {
		return nil, err
	}
	decks := map[string][]model.Card{}
	for _, cd := range cards {
		decks[cd.Chinese] = append(decks[cd.Chinese], cd)
	}
	return decks, nil
}

// MarkUnknown records that the learner didn't know a word met in reading:
// each of its deck cards is reviewed as "Again", so it comes back tomorrow.
// A card is sent once a visit to a text (Reading), so a double tap or a
// retry after a failed save doesn't count it again. It reports false when
// the word isn't in the decks.
func (c *Core) MarkUnknown(word string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	decks, err := c.decks()
	if err != nil {
		return false, err
	}
	if c.forgotten == nil {
		c.forgotten = map[string]bool{}
	}
	for _, cd := range decks[word] {
		if c.forgotten[cd.ID] {
			continue
		}
		card := cd
		if err := c.store.RecordForgotten(&card, time.Now()); err != nil {
			return false, err
		}
		c.forgotten[cd.ID] = true
	}
	return len(decks[word]) > 0, nil
}

// AddSentenceCard keeps a word with the line it was met in, as a card whose
// review blanks the word. It reports false when the word already has one.
func (c *Core) AddSentenceCard(word, pinyin, english, line string) (bool, error) {
	return c.store.AddSentenceCard(wiki.Word{Chinese: word, Pinyin: pinyin, Meaning: english}, line, time.Now())
}
