package wiki

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// gentleWiki writes a wiki whose every page says it is long overdue: the
// greetings and numbers starter pages (HSK1), 30 HSK4 characters, and an
// HSK2 character.
func gentleWiki(t *testing.T) *Store {
	t.Helper()
	overdue := "review_interval: 6\nlast_reviewed: 2020-01-01\nnext_review: 2020-01-07\n"
	pages := map[string]string{
		"vocabulary/greetings.md": "---\ntype: vocabulary\nlevel: HSK1\n" + overdue + "---\n\n# Greetings\n\n| Word | Pinyin | Meaning |\n|------|--------|---------|\n" +
			"| 你好 | nǐ hǎo | hello |\n| 再见 | zài jiàn | goodbye |\n| 谢谢 | xiè xie | thank you |\n",
		"vocabulary/numbers.md": "---\ntype: vocabulary\nlevel: HSK1\n" + overdue + "---\n\n# Numbers\n\n| Word | Pinyin | Meaning |\n|------|--------|---------|\n" +
			"| 一 | yī | one |\n| 二 | èr | two |\n| 三 | sān | three |\n| 四 | sì | four |\n| 五 | wǔ | five |\n| 六 | liù | six |\n| 七 | qī | seven |\n| 八 | bā | eight |\n",
		"characters/ren2.md": "---\ntype: character\nlevel: HSK2\n" + overdue + "---\n\n# 人\n\n- **Character**: 人\n- **Pinyin**: rén\n- **Meaning**: person\n",
	}
	for i := range 30 {
		pages[fmt.Sprintf("characters/c%02d.md", i)] = fmt.Sprintf("---\ntype: character\nlevel: HSK4\n%s---\n\n# 字%d\n\n- **Character**: 字%d\n- **Pinyin**: zì\n- **Meaning**: word %d\n", overdue, i, i, i)
	}
	dir := t.TempDir()
	for path, body := range pages {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return NewStore(dir)
}

func dueIDs(t *testing.T, s *Store, now time.Time) []string {
	t.Helper()
	due, err := DueItems(s, now)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(due))
	for i, c := range due {
		ids[i] = c.ID
	}
	return ids
}

func TestAFreshLearnerHasADaysNewWordsDue(t *testing.T) {
	s := gentleWiki(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	due, err := DueItems(s, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := DefaultSettings().NewWords; len(due) != want {
		t.Fatalf("a fresh learner has %d due, want the allowance %d", len(due), want)
	}
	// Easiest first: greetings, then numbers, all with pinyin, all new.
	want := []string{"你好", "再见", "谢谢", "一", "二", "三", "四", "五", "六", "七"}
	for i, c := range due {
		if c.Chinese != want[i] || c.Pinyin == "" || !c.New || c.ReviewInterval != 0 || !c.LastReviewed.IsZero() {
			t.Errorf("due[%d] = %s %q new %v interval %d; want %s with pinyin, new, no schedule", i, c.Chinese, c.Pinyin, c.New, c.ReviewInterval, want[i])
		}
	}

	// Learning three leaves seven for today; their first interval is a day.
	for _, c := range due[:3] {
		if err := s.RecordReview(&c, model.DiffGood, now); err != nil {
			t.Fatal(err)
		}
		if c.ReviewInterval != 1 {
			t.Errorf("%s: first interval %d, want 1", c.Chinese, c.ReviewInterval)
		}
	}
	if got := len(dueIDs(t, s, now)); got != 7 {
		t.Errorf("after three new words: %d due, want 7", got)
	}
	today, err := s.NewToday(now)
	if err != nil || today != (NewWordsToday{Allowance: 10, Learned: 3, Left: 7, Waiting: 39}) {
		t.Errorf("new today = %+v %v", today, err)
	}

	// Studying ahead brings ten more.
	if err := s.StudyAhead(StudyAheadStep, now); err != nil {
		t.Fatal(err)
	}
	if got := len(dueIDs(t, s, now)); got != 17 {
		t.Errorf("after studying ahead: %d due, want 17", got)
	}

	// Tomorrow: the three come back, and a fresh ten new words.
	tomorrow := now.AddDate(0, 0, 1)
	if got := len(dueIDs(t, s, tomorrow)); got != 13 {
		t.Errorf("tomorrow: %d due, want 3 reviews and 10 new", got)
	}
}

func TestAnExistingReviewerKeepsEveryReviewedCard(t *testing.T) {
	s := gentleWiki(t)
	past := time.Date(2026, 11, 1, 9, 0, 0, 0, time.Local)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	deck, err := s.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	// Reviewed in the game: all thirty HSK4 characters, a month ago.
	reviewed := map[string]bool{}
	for _, c := range deck {
		if c.Type == model.CardCharacter && c.Chinese != "人" {
			if err := s.RecordReview(&c, model.DiffGood, past); err != nil {
				t.Fatal(err)
			}
			reviewed[c.ID] = true
		}
	}
	before, err := s.readSchedules()
	if err != nil {
		t.Fatal(err)
	}

	cards, err := s.StudyCards(now)
	if err != nil {
		t.Fatal(err)
	}
	kept, fresh := 0, 0
	for _, c := range cards {
		if !reviewed[c.ID] {
			fresh++
			if !c.New {
				t.Errorf("%s was never reviewed but isn't new", c.ID)
			}
			continue
		}
		kept++
		sch := before[c.ID]
		if c.New || FormatDate(c.NextReview) != sch.NextReview || c.ReviewInterval != sch.ReviewInterval || FormatDate(c.LastReviewed) != sch.LastReviewed {
			t.Errorf("%s changed: next %s interval %d, saved %+v", c.ID, FormatDate(c.NextReview), c.ReviewInterval, sch)
		}
	}
	if kept != 30 || fresh != 10 {
		t.Errorf("studying %d reviewed and %d new, want 30 and 10", kept, fresh)
	}
	// Every reviewed card is due by its schedule, beside today's new words.
	if got := len(dueIDs(t, s, now)); got != 40 {
		t.Errorf("%d due, want the 30 reviewed and 10 new", got)
	}
	after, err := s.readSchedules()
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(after) != fmt.Sprint(before) {
		t.Error("reading the deck changed saved schedules")
	}
}

func TestNoNewWordsADayStillReviewsAndBattlesHaveWords(t *testing.T) {
	s := gentleWiki(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	set := DefaultSettings()
	set.NewWords = 0
	if err := s.SaveSettings(set); err != nil {
		t.Fatal(err)
	}
	if got := dueIDs(t, s, now); len(got) != 0 {
		t.Errorf("with no new words a day, %d due", len(got))
	}
	pool, err := s.StudyPool(now, 12)
	if err != nil || len(pool) != 12 || pool[0].Chinese != "你好" {
		t.Errorf("battle pool: %d cards, %v", len(pool), err)
	}
	// The level check's known words keep their schedule: not new.
	deck, err := s.Deck(now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkKnown(deck[:2], now); err != nil {
		t.Fatal(err)
	}
	today, err := s.NewToday(now)
	if err != nil || today.Waiting != len(deck)-2 || today.Learned != 0 {
		t.Errorf("after marking two known: %+v %v", today, err)
	}
}

func TestPagesReviewedInTutoringKeepTheirSchedule(t *testing.T) {
	s := gentleWiki(t)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	n, err := s.KeepPageReviews(now)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no page reviews kept")
	}
	if again, err := s.KeepPageReviews(now); err != nil || again != 0 {
		t.Errorf("a second run kept %d more (%v), want none", again, err)
	}
	today, err := s.NewToday(now)
	if err != nil {
		t.Fatal(err)
	}
	if today.Waiting != 0 {
		t.Errorf("%d cards still new after keeping every reviewed page", today.Waiting)
	}
	if due := dueIDs(t, s, now); len(due) != min(n, keptPerDay) {
		t.Errorf("%d due today, want %d of the %d overdue cards", len(due), min(n, keptPerDay), n)
	}
}

// A page's next review is a calendar day: in an evening west of Greenwich,
// a card due tomorrow is not overdue, and keeps tomorrow (not today).
func TestAPageDueTomorrowKeepsItsDayInAnyZone(t *testing.T) {
	dir := t.TempDir()
	page := "---\ntype: character\nlevel: HSK2\nreview_interval: 6\nlast_reviewed: 2026-11-29\nnext_review: 2026-12-05\n---\n\n# 人\n\n- **Character**: 人\n- **Pinyin**: rén\n- **Meaning**: person\n"
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "characters", "ren2.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(dir)
	now := time.Date(2026, 12, 4, 20, 0, 0, 0, time.FixedZone("PST", -8*3600))
	if n, err := s.KeepPageReviews(now); err != nil || n != 1 {
		t.Fatalf("kept %d, %v", n, err)
	}
	if due := dueIDs(t, s, now); len(due) != 0 {
		t.Errorf("due on the 4th: %v, want none until the 5th", due)
	}
	if due := dueIDs(t, s, now.AddDate(0, 0, 1)); len(due) != 1 {
		t.Errorf("due on the 5th: %v, want the card", due)
	}
}

// A page reviewed in tutoring with no interval is kept as studied, so its
// first review in the game is no new word: today's allowance stays whole
// (#889).
func TestAKeptPageWithNoIntervalIsNoNewWordWhenReviewed(t *testing.T) {
	dir := t.TempDir()
	page := "---\ntype: character\nlevel: HSK2\nlast_reviewed: 2026-11-29\n---\n\n# 人\n\n- **Character**: 人\n- **Pinyin**: rén\n- **Meaning**: person\n"
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "characters", "ren2.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(dir)
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.Local)
	if n, err := s.KeepPageReviews(now); err != nil || n != 1 {
		t.Fatalf("kept %d, %v", n, err)
	}
	deck, err := s.Deck(now)
	if err != nil || len(deck) != 1 {
		t.Fatalf("deck: %d cards, %v", len(deck), err)
	}
	if err := s.RecordReview(&deck[0], model.DiffGood, now); err != nil {
		t.Fatal(err)
	}
	if today, err := s.NewToday(now); err != nil || today.Learned != 0 {
		t.Errorf("after reviewing the kept card: %+v %v, want no new word learned", today, err)
	}
}
