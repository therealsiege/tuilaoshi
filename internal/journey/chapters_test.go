package journey

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/segment"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func realCards(t *testing.T) map[string]model.Card {
	t.Helper()
	dir := filepath.Join("..", "..", "wiki")
	if _, err := os.Stat(dir); err != nil || testing.Short() {
		t.Skip("needs the wiki")
	}
	store := wiki.NewStore(dir)
	store.Progress = t.TempDir() // never the real wiki's progress
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]model.Card{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	return byID
}

func TestChapterWordsHaveTheirCards(t *testing.T) {
	cards := realCards(t)
	taught := map[string]bool{}
	for _, ch := range content.Chapters {
		if TribulationAt(ch.Number) == nil || ch.Opening == "" || len(ch.Record.Words) < 2 || ch.Record.English == "" {
			t.Errorf("chapter %d needs a real tribulation, an opening and a record line", ch.Number)
		}
		if len(ch.Words) < MinStageWords {
			t.Errorf("chapter %d teaches %d words; its battles need %d", ch.Number, len(ch.Words), MinStageWords)
		}
		for _, w := range ch.Words {
			if taught[w.Word] {
				t.Errorf("chapter %d teaches %s again", ch.Number, w.Word)
			}
			taught[w.Word] = true
			if got := cards[w.Card].Chinese; got != w.Word {
				t.Errorf("chapter %d: card %s teaches %q, want %s", ch.Number, w.Card, got, w.Word)
			}
		}
	}
}

// A chapter's scene and record line are read by someone who knows only
// what the chapters so far teach: any other word must be in the glossary.
func TestChapterScenesUseOnlyTaughtWords(t *testing.T) {
	known := map[string]bool{}
	for _, g := range content.Story.Glossary {
		known[g.Word] = true
	}
	for _, ch := range content.Chapters {
		for _, w := range ch.Words {
			known[w.Word] = true
		}
		sc := SceneFor(ch.Number)
		if sc == nil {
			t.Errorf("chapter %d has no scene", ch.Number)
			continue
		}
		lines := append(append([]string{}, sc.Text...), sc.Line, ch.Record.Text())
		for _, line := range lines {
			for _, tok := range segment.Split(line, known) {
				if tok.Word && !known[tok.Text] {
					t.Errorf("chapter %d uses %q before it is taught: %s", ch.Number, tok.Text, line)
				}
			}
		}
		if len(sc.TextPinyin) != len(sc.Text) || len(sc.TextEnglish) != len(sc.Text) {
			t.Fatalf("chapter %d: %d lines, %d pinyin, %d English", ch.Number, len(sc.Text), len(sc.TextPinyin), len(sc.TextEnglish))
		}
		for i, p := range sc.TextPinyin {
			if pinyin.ForHan(sc.Text[i], p) == nil {
				t.Errorf("chapter %d: %q doesn't spell %s", ch.Number, p, sc.Text[i])
			}
		}
	}
}

// chapterPages are pages on which the first n of chapter 1's words are learned.
func chapterPages(n int) []model.Page {
	var pages []model.Page
	for i, w := range ChapterAt(1).Words {
		days := 1
		if i < n {
			days = 2
		}
		pages = append(pages, model.Page{Path: "vocabulary/x.md", Words: map[string]int{w.Card: days}})
	}
	return pages
}

func TestAChaptersWordsOpenTheNext(t *testing.T) {
	_, needed := ChapterAt(1).Progress(Counts{})
	if needed != 20 {
		t.Fatalf("chapter 2 opens on %d of 25 words, want 20", needed)
	}
	short, enough := CountProgress(chapterPages(needed-1)), CountProgress(chapterPages(needed))
	s := Stages(short, clearedThrough(1))
	if s[1].Status != StageLocked {
		t.Error("chapter 2 opened a word early")
	}
	if got := NeedText(s[1], short); got != "learn 1 more word of chapter 1" {
		t.Errorf("NeedText = %q", got)
	}
	if s := Stages(enough, clearedThrough(1)); s[1].Status != StageOpen {
		t.Error("chapter 2 stayed shut")
	}
	// A journey begun before chapters had words opens on its characters.
	if s := Stages(Counts{Learned: s[1].Unlock}, clearedThrough(1)); s[1].Status != StageOpen {
		t.Error("chapter 2 shut to a learner with characters enough")
	}
}

func TestAChapterFightsWithItsOwnWords(t *testing.T) {
	var cards []model.Card
	for _, w := range ChapterAt(1).Words {
		cards = append(cards, model.Card{ID: w.Card, Chinese: w.Word})
	}
	other := model.Card{ID: "vocabulary/numbers.md#二", Chinese: "二"}
	stage := Stages(Counts{}, nil)[0]
	if got := StageCards(stage, nil, append(cards[:MinStageWords:MinStageWords], other)); len(got) != MinStageWords {
		t.Errorf("%d cards, want the chapter's own %d", len(got), MinStageWords)
	}
	if got := StageCards(stage, nil, append(cards[:3:3], other)); len(got) != 4 {
		t.Errorf("%d cards; too few of the chapter's own, so all 4", len(got))
	}
}
