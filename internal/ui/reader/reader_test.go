package reader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

const restaurant = `---
type: reading
level: HSK3
---

# 在餐厅 At the Restaurant

## Text

服务员：这是菜单。

小张：谢谢。

## Vocabulary

| Word | Pinyin | Meaning |
|------|--------|---------|
| 服务员 | fúwùyuán | waiter, server |
`

const food = `---
type: vocabulary
level: HSK2
review_interval: 10
next_review: 2026-12-30
---

# Food

| Word | Pinyin | English |
|------|--------|---------|
| 菜单 | càidān | menu |
`

func openRestaurant(t *testing.T) Model {
	t.Helper()
	store := uitest.Wiki(t, map[string]string{"readings/restaurant.md": restaurant, "vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh()
	if m.loadErr != nil || len(m.items) != 1 {
		t.Fatalf("items %d, err %v", len(m.items), m.loadErr)
	}
	uitest.Golden(t, "list", m.View())
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.Open() {
		t.Fatal("enter did not open the reading")
	}
	return m
}

func press(m Model, k tea.KeyType) Model {
	m, _ = m.Update(tea.KeyMsg{Type: k})
	return m
}

func TestReadingGlossesWords(t *testing.T) {
	m := openRestaurant(t)
	if m.current() != "服务员" {
		t.Fatalf("first word %q, want 服务员 (from the reading's vocabulary)", m.current())
	}
	uitest.Golden(t, "text", m.View())

	for m.current() != "菜单" && m.cursor < len(m.words)-1 {
		m = press(m, tea.KeyRight)
	}
	if !strings.Contains(m.View(), "càidān") {
		t.Errorf("菜单 gloss missing:\n%s", m.View())
	}
	if m = press(m, tea.KeyDown); m.current() != "小" {
		t.Errorf("down moved to %q, want the first word of the next line", m.current())
	}
	if m = press(m, tea.KeyEsc); m.Open() {
		t.Error("esc did not return to the list")
	}
}

func TestMarkingWordSchedulesItForTomorrow(t *testing.T) {
	m := openRestaurant(t)
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	m = press(m, tea.KeyEnter)
	if m.saveErr != nil || !m.marked["菜单"] {
		t.Fatalf("mark failed: err %v, marked %v", m.saveErr, m.marked)
	}
	cards, err := m.store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	for _, c := range cards {
		if c.Chinese == "菜单" && c.NextReview.Format("2006-01-02") != tomorrow {
			t.Errorf("菜单 next review %s, want %s", c.NextReview.Format("2006-01-02"), tomorrow)
		}
	}

	m = press(m, tea.KeyLeft) // 是, a lone character not in the decks
	m = press(m, tea.KeyEnter)
	if !strings.Contains(m.status, "not in your decks") {
		t.Errorf("status %q, want a note that the word isn't in the decks", m.status)
	}
}

func TestPrivateEpisodeReadsAsDialogue(t *testing.T) {
	srt := "1\n00:00:01,000 --> 00:00:02,000\n孙悟空：师父，有妖怪！\nMaster, a demon!\n\n2\n00:00:03,000 --> 00:00:04,000\n菜单在这里。\n"
	store := uitest.Wiki(t, map[string]string{"private/episodes/ep01.srt": srt, "vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh()
	if len(m.items) != 1 || m.items[0].tag != "your episode" {
		t.Fatalf("items %+v; want the private episode", m.items)
	}
	m = press(m, tea.KeyEnter)
	if !m.Open() || m.current() != "孙悟空" {
		t.Fatalf("opened %v at %q; want the speaker, glossed from the story glossary", m.Open(), m.current())
	}
	if v := m.View(); !strings.Contains(v, "Sūn Wùkōng") || !strings.Contains(v, "e: show this line in English") {
		t.Errorf("episode view:\n%s", v)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	if !strings.Contains(m.View(), "Master, a demon!") {
		t.Errorf("e didn't show the line's English:\n%s", m.View())
	}
	m = press(m, tea.KeyDown) // the next line has no translation
	if strings.Contains(m.View(), "Master, a demon!") || m.current() != "菜单" {
		t.Errorf("line 2: at %q\n%s", m.current(), m.View())
	}
}

func TestJourneyEpisodesUnlockWithTheStage(t *testing.T) {
	titles := func(m Model) string {
		var out []string
		for _, it := range m.items {
			out = append(out, it.title)
		}
		return strings.Join(out, " | ")
	}
	fresh := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).Refresh()
	if strings.Contains(titles(fresh), "鹰愁涧") {
		t.Errorf("stage 9's episode listed at the start: %s", titles(fresh))
	}
	cleared := "cleared:\n"
	for i := 1; i <= 8; i++ {
		cleared += fmt.Sprintf("    %d: \"2026-11-21\"\n", i)
	}
	at9 := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food, "journey.yaml": cleared})).Refresh()
	if !strings.Contains(titles(at9), "鹰愁涧") || strings.Contains(titles(at9), "黑风山") {
		t.Errorf("at stage 9: %s; want stage 9's episode and not stage 11's", titles(at9))
	}
}

func TestNovelLinesAreLabelledOriginal(t *testing.T) {
	m := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).SetSize(80, 30).Refresh()
	m = m.OpenEpisode(model.Episode{Title: "第十四回", Lines: []model.DialogueLine{
		{Speaker: "唐僧", Chinese: "我正是，你问怎么？", English: "I am. Why do you ask?", Original: true},
	}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	if !strings.Contains(m.View(), "原文, from the novel: I am. Why do you ask?") {
		t.Errorf("original line not labelled:\n%s", m.View())
	}
}

func TestPlaysTheLineFromTheOriginalAudio(t *testing.T) {
	var played []clip
	orig := playClip
	t.Cleanup(func() { playClip = orig })
	playClip = func(audio string, c clip) error {
		if audio != "/ep/audio.mp3" {
			return fmt.Errorf("wrong file %s", audio)
		}
		played = append(played, c)
		return nil
	}
	m := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).SetSize(80, 30).Refresh()
	m = m.OpenEpisode(model.Episode{Title: "ep", Audio: "/ep/audio.mp3", Lines: []model.DialogueLine{
		{Chinese: "猴王出世", Start: time.Second, End: 4 * time.Second},
		{Chinese: "在很久很久以前", Start: 9 * time.Second, End: 12 * time.Second},
	}})
	if !strings.Contains(m.View(), "p: hear this line") {
		t.Error("no audio hint")
	}
	m = press(m, tea.KeyDown)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	if cmd == nil {
		t.Fatal("p did nothing")
	}
	m, _ = m.Update(cmd())
	if len(played) != 1 || played[0] != (clip{9 * time.Second, 12 * time.Second}) || m.status != "" {
		t.Errorf("played %v, status %q; want line 2's clip", played, m.status)
	}

	playClip = func(string, clip) error { return fmt.Errorf("no speakers") }
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	if m, _ = m.Update(cmd()); !strings.Contains(m.View(), "Couldn't play the line: no speakers") {
		t.Errorf("the playback error isn't shown:\n%s", m.View())
	}
}

func TestALongListScrollsInASmallWindow(t *testing.T) {
	pages := map[string]string{"vocabulary/food.md": food}
	for i := range 30 {
		pages[fmt.Sprintf("readings/r%02d.md", i)] = strings.Replace(restaurant, "title:", fmt.Sprintf("title: R%02d", i), 1)
	}
	m := New(uitest.Wiki(t, pages)).SetSize(80, 24).Refresh()
	if len(m.items) < 30 {
		t.Fatalf("%d items", len(m.items))
	}
	for range 20 {
		m = press(m, tea.KeyDown)
	}
	out := m.View()
	if n := strings.Count(out, "\n") + 1; n > 24 || !strings.Contains(out, "above") || !strings.Contains(out, "below") || !strings.Contains(out, "▸") {
		t.Errorf("%d lines:\n%s", n, out)
	}
}

func TestASentenceCardKeepsTheLine(t *testing.T) {
	m := openRestaurant(t)
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if !strings.Contains(m.status, "joins your reviews") {
		t.Fatalf("status %q", m.status)
	}
	cards, err := m.store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range cards {
		if strings.HasSuffix(c.ID, "sentence-cards.md#菜单") && len(c.Examples) == 1 && strings.Contains(c.Examples[0], "菜单") {
			found = true
			if wiki.Cloze(c.Examples[0], "菜单") == "" || strings.Contains(wiki.Cloze(c.Examples[0], "菜单"), "菜单") {
				t.Errorf("cloze %q", wiki.Cloze(c.Examples[0], "菜单"))
			}
		}
	}
	if !found {
		t.Error("no sentence card with its line")
	}
	if m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}); !strings.Contains(m.status, "already") {
		t.Errorf("a second card for the same word: %q", m.status)
	}
}

// A short window with only a reading or two draws them all instead of
// reaching before the first.
func TestAShortListInAShortWindowDraws(t *testing.T) {
	pages := map[string]string{"vocabulary/food.md": food, "readings/restaurant.md": restaurant}
	for _, h := range []int{5, 10, 14} {
		m := New(uitest.Wiki(t, pages)).SetSize(80, h).Refresh()
		if len(m.items) == 0 || len(m.items) > 2 {
			t.Fatalf("%d items", len(m.items))
		}
		m = press(m, tea.KeyDown)
		if out := m.View(); !strings.Contains(out, "▸") || strings.Contains(out, "above") {
			t.Errorf("height %d:\n%s", h, out)
		}
	}
}

// A line whose audio fails says so as an error, still there when the
// learner has closed the text before the player gave up.
func TestAFailedClipIsShownAfterTheTextIsClosed(t *testing.T) {
	orig := playClip
	t.Cleanup(func() { playClip = orig })
	playClip = func(string, clip) error { return fmt.Errorf("no speakers") }
	m := New(uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})).SetSize(80, 30).Refresh()
	m = m.OpenEpisode(model.Episode{Title: "ep", Audio: "/ep/audio.mp3", Lines: []model.DialogueLine{
		{Chinese: "猴王出世", Start: time.Second, End: 4 * time.Second},
	}})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	m = press(m, tea.KeyEsc)
	m, _ = m.Update(cmd())
	if v := m.View(); !strings.Contains(v, "Couldn't play the line: no speakers") {
		t.Errorf("the failed clip isn't shown after esc:\n%s", v)
	}
}

// A selected episode gone from the list on the next visit leaves the
// cursor on the new last item, not back at the top.
func TestTheListCursorStaysNearWhenTheListShrinks(t *testing.T) {
	srt := "1\n00:00:01,000 --> 00:00:02,000\n菜单在这里。\n"
	store := uitest.Wiki(t, map[string]string{
		"vocabulary/food.md": food, "readings/restaurant.md": restaurant,
		"private/episodes/ep01.srt": srt, "private/episodes/ep02.srt": srt,
	})
	m := New(store).SetSize(80, 30).Refresh()
	if len(m.items) != 3 {
		t.Fatalf("%d items, want 3", len(m.items))
	}
	for range len(m.items) - 1 {
		m = press(m, tea.KeyDown)
	}
	last := m.items[len(m.items)-1].title
	for _, ep := range []string{"ep01.srt", "ep02.srt"} {
		if strings.Contains(last, strings.TrimSuffix(ep, ".srt")) {
			if err := os.Remove(filepath.Join(store.Dir, "private", "episodes", ep)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if m = m.Refresh(); len(m.items) != 2 || m.listCursor != 1 {
		t.Errorf("%d items, cursor %d; want the new last item (1)", len(m.items), m.listCursor)
	}
}
