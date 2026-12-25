package mobile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

func newPlayer(t *testing.T) *Core {
	t.Helper()
	dir := filepath.Join("..", "wiki")
	if _, err := os.Stat(dir); err != nil || testing.Short() {
		t.Skip("needs the wiki")
	}
	c, err := Open(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() }) //nolint:errcheck // test
	return c
}

func chapterNow(t *testing.T, c *Core) chapterState {
	t.Helper()
	data, err := c.Chapter()
	var ch chapterState
	if err != nil || json.Unmarshal([]byte(data), &ch) != nil {
		t.Fatalf("chapter %s %v", data, err)
	}
	return ch
}

func lay(t *testing.T, c *Core, word string) chapterLine {
	t.Helper()
	line := chapterNow(t, c).Line
	p := slices.IndexFunc(line.Tiles, func(g gateTile) bool { return g.Word == word && !g.Laid })
	data, err := c.LayLine(p)
	var out chapterLine
	if err != nil || json.Unmarshal([]byte(data), &out) != nil {
		t.Fatalf("laying %s: %s %v", word, data, err)
	}
	return out
}

// learn reviews chapter 1's words from the from-th to the to-th right on
// two days, as the game counts a word learned.
func learn(t *testing.T, c *Core, from, to int) {
	t.Helper()
	for _, ago := range []int{4, 2} {
		at := time.Now().AddDate(0, 0, -ago)
		deck, err := c.store.Deck(at)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range journey.ChapterAt(1).Words[from:to] {
			i := slices.IndexFunc(deck, func(cd model.Card) bool { return cd.ID == w.Card })
			if err := c.store.RecordReview(&deck[i], model.DiffGood, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	c.forgetRoad()
}

// Chapter 1 from a fresh install on the game's own wiki: its first words
// are the day's new words, its scene waits to be read, its battle asks its
// words, the scribe writes its line, and its words open chapter 2.
func TestANewPlayerPlaysChapterOne(t *testing.T) {
	c := newPlayer(t)
	words := journey.ChapterAt(1).Words

	list, err := c.DueCards(50)
	var due []card
	if err != nil || json.Unmarshal([]byte(list), &due) != nil || len(due) != 10 {
		t.Fatalf("due %s %v, want the day's 10 new words", list, err)
	}
	for _, d := range due {
		if !slices.ContainsFunc(words[:10], func(w journey.ChapterWord) bool { return w.Card == d.ID }) {
			t.Errorf("%s is due on the first day; it isn't one of chapter 1's first ten words", d.ID)
		}
	}

	ch := chapterNow(t, c)
	if ch.Number != 1 || ch.Scene != "chapter:1" || !ch.Unread || ch.Opening == "" || ch.Line != nil {
		t.Fatalf("a new player's chapter: %+v", ch)
	}
	if ch.Words == nil || *ch.Words != (chapterWords{1, 0, 20, 25}) {
		t.Errorf("words %+v", ch.Words)
	}
	text, err := c.Reading(ch.Scene)
	if err != nil {
		t.Fatal(err)
	}
	var read struct {
		Lines []readingLine `json:"lines"`
	}
	if err := json.Unmarshal([]byte(text), &read); err != nil || len(read.Lines) != 7 {
		t.Fatalf("scene %s %v", text, err)
	}
	// The chapter's own card, not another of the same character, and a name's spaces.
	glosses := map[string]string{
		"看":   "kàn to look, to see, to read, to watch; to visit",
		"花果山": "Huāguǒ Shān Flower-Fruit Mountain (Sun Wukong's home)",
	}
	for _, l := range read.Lines {
		if l.English == "" {
			t.Errorf("a line without English: %+v", l)
		}
		for _, tok := range l.Tokens {
			if tok.Word && (tok.Pinyin == "" || tok.English == "") {
				t.Errorf("%q has no gloss: %+v", tok.Text, tok)
			}
			if want := glosses[tok.Text]; want != "" && tok.Pinyin+" "+tok.English != want {
				t.Errorf("%s is glossed %q, want %q", tok.Text, tok.Pinyin+" "+tok.English, want)
			}
		}
	}
	if err := c.MarkChapterRead(1); err != nil {
		t.Fatal(err)
	}
	if chapterNow(t, c).Unread {
		t.Error("the scene is still unread")
	}

	fixFight(t)
	fight := must[battleState](t)(c.StartStage())
	for n := range fight.Foes {
		if n > 0 {
			must[battleState](t)(c.NextFoe())
		}
		for over := false; !over; {
			q := c.battle.Battle.Question
			if !slices.ContainsFunc(words, func(w journey.ChapterWord) bool { return w.Card == q.Card.ID }) {
				t.Errorf("chapter 1's battle asks %s %s", q.Card.Chinese, q.Card.ID)
			}
			over = answerRight(t, c).Result != nil
		}
	}
	if err := c.LeaveBattle(); err != nil {
		t.Fatal(err)
	}

	ch = chapterNow(t, c)
	if ch.Number != 2 || ch.Scene != "" || ch.Line == nil || ch.Line.Chapter != 1 {
		t.Fatalf("chapter 1 won: %+v", ch)
	}
	for _, w := range []string{"美猴王", "猴子", "叫"} {
		lay(t, c, w)
	}
	if l := lay(t, c, "小"); l.Laid != "wrong" || l.Written || l.Built != "" {
		t.Errorf("laid out of order: %+v", l)
	}
	for _, w := range []string{"小", "猴子", "叫"} {
		lay(t, c, w)
	}
	if l := lay(t, c, "美猴王"); !l.Written || l.Laid != "right" || l.Built != "小猴子叫美猴王" {
		t.Errorf("laid in order: %+v", l)
	}
	if chapterNow(t, c).Line != nil {
		t.Error("the line is asked for again")
	}
	if text, err := c.Reading("chapter:1"); err != nil || !strings.Contains(text, "You wrote") {
		t.Errorf("the scene doesn't show the line written: %v", err)
	}
	if _, err := c.Reading("chapter:2"); err == nil {
		t.Error("chapter 2 can be read before it opens")
	}
	if list, err := c.Readings(); err != nil || !strings.Contains(list, `"chapter:1"`) || strings.Contains(list, `"chapter:2"`) {
		t.Errorf("readings %s %v; want chapter 1's scene alone", list, err)
	}
}

func TestTwentyWordsOpenChapterTwo(t *testing.T) {
	c := newPlayer(t)
	if err := c.store.RecordStageCleared(1, time.Now()); err != nil {
		t.Fatal(err)
	}
	learn(t, c, 0, 19)
	ch := chapterNow(t, c)
	if ch.Words == nil || *ch.Words != (chapterWords{1, 19, 20, 25}) {
		t.Errorf("words %+v", ch.Words)
	}
	learn(t, c, 19, 20)
	if ch := chapterNow(t, c); ch.Number != 2 || !ch.Unread {
		t.Errorf("chapter 2 isn't open: %+v", ch)
	}
}
