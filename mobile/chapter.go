package mobile

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/road"
)

// The chapter being played: the scene that opens it, the words it teaches,
// and the line the player, the pilgrims' scribe, writes in the record once
// it is won. What a chapter teaches is journey.Chapter's.

type chapterWords struct {
	Chapter int `json:"chapter"`
	Learned int `json:"learned"`
	Needed  int `json:"needed"` // how many learned open the next chapter
	Total   int `json:"total"`
}

type chapterLine struct {
	Chapter int        `json:"chapter"`
	English string     `json:"english"`
	Tiles   []gateTile `json:"tiles"` // in the order shown; lay them by position
	Built   string     `json:"built"` // the tiles laid so far, in order
	Note    string     `json:"note,omitempty"`
	Laid    string     `json:"laid,omitempty"` // the last tile laid: more, right or wrong
	Written bool       `json:"written,omitempty"`
}

type chapterState struct {
	Number  int           `json:"number"`
	Title   string        `json:"title"`
	Opening string        `json:"opening,omitempty"` // what the scribe is told before the scene
	Scene   string        `json:"scene,omitempty"`   // its scene, for Reading, once the chapter is open
	Unread  bool          `json:"unread,omitempty"`  // the scene hasn't been read yet
	Words   *chapterWords `json:"words,omitempty"`   // the words being learned, where chapters list theirs
	Line    *chapterLine  `json:"line,omitempty"`    // a chapter won whose line isn't written yet
}

// chapterTitle names a chapter as the road and its battle do.
func chapterTitle(n int) string {
	t := journey.TribulationAt(n)
	return fmt.Sprintf("第%d难 %s %s", n, t.Name, t.English)
}

// Chapter is the chapter the journey stands at, as JSON: its scene and
// whether it is still to read (see MarkChapterRead), how many of the words
// being taught are learned, and the line of the record waiting to be
// written (see LayLine). It is null once the last chapter is won.
func (c *Core) Chapter() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, err := road.Load(c.store)
	if err != nil {
		return "", err
	}
	if w.Stage == nil {
		return "null", nil
	}
	n := w.Stage.Number
	out := chapterState{Number: n, Title: chapterTitle(n)}
	if ch := journey.ChapterAt(n); ch != nil {
		out.Opening = ch.Opening
	}
	if sc := journey.SceneFor(n); sc != nil && w.Stage.Status == journey.StageOpen {
		seen, err := c.store.SceneSeen(n)
		if err != nil {
			return "", err
		}
		out.Scene, out.Unread = chapterID(n), !seen
	}
	// Won early, a chapter's words are still the ones to learn.
	for _, at := range []int{n - 1, n} {
		if ch := journey.ChapterAt(at); ch != nil && out.Words == nil {
			learned, needed := ch.Progress(w.Counts)
			out.Words = &chapterWords{at, learned, needed, len(ch.Words)}
		}
	}
	if err := c.openLine(w.Cleared); err != nil {
		return "", err
	}
	out.Line = c.toLine(road.LaidNot)
	return marshal(out)
}

// MarkChapterRead records chapter n's scene as read.
func (c *Core) MarkChapterRead(n int) error { return c.store.MarkSceneSeen(n) }

// openLine opens the first line of the record a won chapter still lacks,
// keeping one under way. The caller holds c.mu.
func (c *Core) openLine(cleared map[int]string) error {
	written, err := c.store.Record()
	if err != nil {
		return err
	}
	if c.line != nil && written[c.line.Chapter.Number] == "" {
		return nil
	}
	c.line = nil
	for n := 1; n <= len(journey.AllTribulations()); n++ {
		if ch := journey.ChapterAt(n); ch != nil && cleared[n] != "" && written[n] == "" {
			c.line = road.OpenLine(ch, gateRand())
			return nil
		}
	}
	return nil
}

func (c *Core) toLine(laid road.Laid) *chapterLine {
	l := c.line
	if l == nil {
		return nil
	}
	out := &chapterLine{Chapter: l.Chapter.Number, English: l.Chapter.Record.English, Built: l.Built(), Note: l.Note, Laid: laidWords[laid], Written: l.Written}
	for p, w := range l.Words() {
		out.Tiles = append(out.Tiles, gateTile{w, slices.Contains(l.Picked, p)})
	}
	return out
}

// LayLine lays the shown tile at position p (from 0) of the record's line
// next and returns the line. In order, it is written in the record for
// good; out of order, the tiles are shuffled again.
func (c *Core) LayLine(p int) (string, error) {
	return c.onLine(func(l *road.Line) road.Laid { return l.Lay(p) })
}

// UndoLine takes back the line's last tile laid and returns the line.
func (c *Core) UndoLine() (string, error) {
	return c.onLine(func(l *road.Line) road.Laid {
		if !l.Written {
			l.Undo()
		}
		return road.LaidNot
	})
}

func (c *Core) onLine(do func(*road.Line) road.Laid) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.line == nil {
		return "", errors.New("no line of the record is waiting")
	}
	laid := do(c.line)
	if c.line.Written { // saved again after a save that failed: writing is once only
		if err := c.store.WriteRecord(c.line.Chapter.Number, c.line.Chapter.Record.Text()); err != nil {
			return "", err
		}
	}
	return marshal(c.toLine(laid))
}

func chapterID(n int) string { return fmt.Sprintf("chapter:%d", n) }

// chapterReadings lists the scenes of the chapters won or open, to read again.
func (c *Core) chapterReadings() ([]readingItem, error) {
	w, err := road.Load(c.store)
	if err != nil {
		return nil, err
	}
	var out []readingItem
	for n := 1; n <= len(journey.AllTribulations()); n++ {
		if sc := journey.SceneFor(n); sc != nil && reached(w, n) {
			out = append(out, readingItem{ID: chapterID(n), Title: chapterTitle(n), Tag: "chapter"})
		}
	}
	return out, nil
}

func reached(w road.Walk, n int) bool {
	return w.Cleared[n] != "" || w.Stage != nil && w.Stage.Number == n && w.Stage.Status == journey.StageOpen
}

// chapterReading is a chapter's scene for reading: its text, the line a
// companion closes it with, and the scribe's line once written.
func (c *Core) chapterReading(key string) (string, []readingLine, error) {
	n, err := strconv.Atoi(key)
	sc := journey.SceneFor(n)
	if err != nil || sc == nil {
		return "", nil, fmt.Errorf("no scene for chapter %q", key)
	}
	w, err := road.Load(c.store)
	if err != nil {
		return "", nil, err
	}
	if !reached(w, n) {
		return "", nil, fmt.Errorf("chapter %d isn't open yet", n)
	}
	var lines []readingLine
	for i, text := range sc.Text {
		l := readingLine{Tokens: []token{{Text: text}}}
		if i < len(sc.TextPinyin) {
			l.Pinyin = sc.TextPinyin[i]
		}
		if i < len(sc.TextEnglish) {
			l.English = sc.TextEnglish[i]
		} else if len(sc.TextEnglish) == 0 && i == len(sc.Text)-1 {
			l.English = sc.English // the whole scene's, under it
		}
		lines = append(lines, l)
	}
	lines = append(lines, readingLine{Speaker: sc.Speaker, Tokens: []token{{Text: sc.Line}}, English: sc.LineEnglish})
	written, err := c.store.Record()
	if err != nil {
		return "", nil, err
	}
	if text := written[n]; text != "" {
		l := readingLine{Speaker: "你写 You wrote", Tokens: []token{{Text: text}}}
		if ch := journey.ChapterAt(n); ch != nil {
			l.English = ch.Record.English
		}
		lines = append(lines, l)
	}
	return chapterTitle(n), lines, nil
}

// chapterVocab glosses a chapter's scene: the story's names, and each word
// a chapter teaches by the card it teaches it with, where the decks hold
// others for the same character (看 kàn, to look, not kān, to guard).
func (c *Core) chapterVocab() ([]model.Card, error) {
	decks, err := c.decks()
	if err != nil {
		return nil, err
	}
	vocab := journey.StoryGlossary()
	for n := range journey.AllTribulations() {
		ch := journey.ChapterAt(n + 1)
		if ch == nil {
			continue
		}
		for _, w := range ch.Words {
			for _, cd := range decks[w.Word] {
				if cd.ID == w.Card {
					vocab = append(vocab, cd)
				}
			}
		}
	}
	return vocab, nil
}
