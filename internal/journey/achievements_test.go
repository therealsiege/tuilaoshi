package journey

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func earned(t *testing.T, s State, name string) bool {
	t.Helper()
	for _, a := range s.Achievements {
		if a.Name == name {
			return a.Earned
		}
	}
	t.Fatalf("no achievement %q", name)
	return false
}

// Every answer counts toward the review achievements: Century Club comes
// with the hundredth.
func TestCenturyClubComesWithTheHundredthReview(t *testing.T) {
	dir := t.TempDir()
	page := "---\ntype: character\nlevel: HSK1\n---\n# 书\n\n**Pinyin**: shū\n**Meaning**: book\n"
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "characters", "shu1.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	store := wiki.NewStore(dir)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards %v %v", cards, err)
	}
	c := cards[0]
	at := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	for i := 1; i <= 100; i++ {
		if err := store.RecordReview(&c, model.DiffGood, at); err != nil {
			t.Fatal(err)
		}
		if i == 99 || i == 100 {
			s, err := Calculate(store)
			if err != nil {
				t.Fatal(err)
			}
			if got := earned(t, s, "Century Club"); got != (i == 100) {
				t.Errorf("after %d reviews Century Club earned = %v", i, got)
			}
		}
	}
}

// charWiki is a wiki of n character pages.
func charWiki(t *testing.T, n int) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		page := fmt.Sprintf("---\ntype: character\nlevel: HSK1\n---\n# %c\n\n**Pinyin**: zì\n**Meaning**: word %d\n", rune(0x4e00+i), i)
		if err := os.WriteFile(filepath.Join(dir, "characters", fmt.Sprintf("c%02d.md", i)), []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return wiki.NewStore(dir)
}

// masterAll masters every character in a wiki of n, the first answered
// "again" once on the way.
func masterAll(t *testing.T, n int) State {
	t.Helper()
	store := charWiki(t, n)
	cards, err := store.DrillableCards()
	if err != nil || len(cards) != n {
		t.Fatalf("%d cards %v", len(cards), err)
	}
	at := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	for i := range cards {
		c := cards[i]
		if i == 0 {
			if err := store.RecordReview(&c, model.DiffAgain, at); err != nil {
				t.Fatal(err)
			}
		}
		for c.ReviewInterval < 7 {
			if err := store.RecordReview(&c, model.DiffEasy, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	s, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	if s.Counts.Mastered != n {
		t.Fatalf("mastered %d, want %d", s.Counts.Mastered, n)
	}
	return s
}

// No Leech: fifty characters mastered, none ever forgotten; one forgotten
// on the way doesn't count.
func TestNoLeechNeedsFiftyCharactersNeverForgotten(t *testing.T) {
	if earned(t, masterAll(t, NoLeechMastered), "No Leech") {
		t.Error("earned with one of the fifty forgotten on the way")
	}
	if !earned(t, masterAll(t, NoLeechMastered+1), "No Leech") {
		t.Error("fifty never forgotten, one forgotten: not earned")
	}
}

// Perfect Day: twenty reviews in a day, none forgotten.
func TestPerfectDayIsTwentyReviewsNoneForgotten(t *testing.T) {
	store := charWiki(t, 1)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := cards[0]
	day := func(d, n int, missLast bool) {
		for i := range n {
			r := model.DiffGood
			if missLast && i == n-1 {
				r = model.DiffAgain
			}
			if err := store.RecordReview(&c, r, time.Date(2026, 11, d, 9, i, 0, 0, time.Local)); err != nil {
				t.Fatal(err)
			}
		}
	}
	day(1, PerfectDayReviews-1, false) // too few
	day(2, PerfectDayReviews, true)    // one forgotten
	s, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	if earned(t, s, "Perfect Day") {
		t.Error("earned without a perfect day")
	}
	day(3, PerfectDayReviews, false)
	if s, err = Calculate(store); err != nil || !earned(t, s, "Perfect Day") {
		t.Errorf("twenty right in a day: not earned (%v)", err)
	}
}

// Iron Rod to Needle: fifty reviews of one character.
func TestIronRodIsFiftyReviewsOfOneCharacter(t *testing.T) {
	store := charWiki(t, 1)
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := cards[0]
	for i := 1; i <= IronRodReviews; i++ {
		if err := store.RecordReview(&c, model.DiffGood, time.Date(2026, 11, 1+i%20, 10, 0, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
		if i == IronRodReviews-1 || i == IronRodReviews {
			s, err := Calculate(store)
			if err != nil {
				t.Fatal(err)
			}
			if got := earned(t, s, "Iron Rod to Needle"); got != (i == IronRodReviews) {
				t.Errorf("after %d reviews earned = %v", i, got)
			}
		}
	}
}

// char is a character page at a review interval, with its pinyin and radical.
func char(c, py, radical string, interval int) model.Page {
	return model.Page{Path: "characters/" + c + ".md", Type: "character", Character: c, Pinyin: py, Radical: radical, ReviewInterval: interval}
}

func earnedBy(t *testing.T, pages []model.Page, name string) bool {
	t.Helper()
	return earned(t, State{Achievements: buildAchievements(studyStats{chars: readCharSets(pages)})}, name)
}

func TestRadicalMasterSpansTwentyRadicals(t *testing.T) {
	learning := content.Progression.LearningInterval
	var pages []model.Page
	for i := range RadicalMasterRadicals - 1 {
		pages = append(pages, char(string(rune(0x4e00+i)), "yī", string(rune(0x2f00+i))+"(gloss)", learning))
	}
	pages = append(pages, char("另", "lìng", "口(mouth)", 0)) // not learned yet: its radical doesn't count
	if earnedBy(t, pages, "Radical Master") {
		t.Error("earned on nineteen radicals")
	}
	pages[len(pages)-1].ReviewInterval = learning
	if !earnedBy(t, pages, "Radical Master") {
		t.Error("twenty radicals learned: not earned")
	}
}

func TestToneSageNeedsFourTonesAndTheNeutral(t *testing.T) {
	pages := []model.Page{char("妈", "mā", "女", 7), char("麻", "má", "麻", 7), char("马", "mǎ", "马", 7), char("骂", "mà", "口", 7), char("吗", "ma", "口", 3)}
	if earnedBy(t, pages, "Tone Sage") {
		t.Error("earned with the neutral tone not mastered")
	}
	pages[4].ReviewInterval = 7
	if !earnedBy(t, pages, "Tone Sage") {
		t.Error("all five mastered: not earned")
	}
}

func TestToneSageReadsTonesWrittenAsNumbers(t *testing.T) {
	pages := []model.Page{char("妈", "ma1", "女", 7), char("麻", "ma2", "麻", 7), char("马", "ma3", "马", 7), char("骂", "ma4", "口", 7), char("吗", "ma", "口", 7)}
	if !earnedBy(t, pages, "Tone Sage") {
		t.Error("all five mastered, tones as numbers: not earned")
	}
}

func TestCharacterSetsAreEveryCharacterMastered(t *testing.T) {
	for name, set := range map[string][]string{"Five Elements Complete": fiveElements, "Twelve Zodiac Animals": zodiacAnimals, "Four Great Novels": fourNovels} {
		var pages []model.Page
		for _, c := range set {
			pages = append(pages, char(c, "", "", 7))
		}
		if !earnedBy(t, pages, name) {
			t.Errorf("%s: every character mastered, not earned", name)
		}
		pages[len(pages)-1].ReviewInterval = 6
		if earnedBy(t, pages, name) {
			t.Errorf("%s: earned with %s not yet mastered", name, pages[len(pages)-1].Character)
		}
	}
	if len(fourNovels) != 13 { // 西游记 水浒传 三国演义 红楼梦
		t.Errorf("the four titles have %d characters, want 13", len(fourNovels))
	}
}

// The journey achievements are earned by clearing stages, not by a count of
// characters mastered: Wukong's at his own stage, the end at stage 81 (#547).
func TestJourneyAchievementsFollowTheStagesCleared(t *testing.T) {
	through := func(n int) map[int]string {
		cleared := map[int]string{}
		for i := 1; i <= n; i++ {
			cleared[i] = "2026-12-04"
		}
		return cleared
	}
	got := func(st studyStats, name string) bool {
		return earned(t, State{Achievements: buildAchievements(st)}, name)
	}
	if got(studyStats{mastered: 5000}, "Reached Thunder Temple") {
		t.Error("earned the end with nothing cleared")
	}
	if !got(studyStats{mastered: 4500, cleared: through(81)}, "Reached Thunder Temple") || !got(studyStats{mastered: 4500, cleared: through(81)}, "81 Tribulations") {
		t.Error("all 81 cleared with 4500 mastered: the end not earned")
	}
	if !got(studyStats{mastered: 60, cleared: through(8)}, "Freed the Monkey") {
		t.Error("stage 8 cleared, Wukong with the party: not earned")
	}
	if got(studyStats{mastered: 60, cleared: through(7)}, "Freed the Monkey") {
		t.Error("earned before Wukong's stage")
	}
}

// Diligent Scholar counts today's answers, done at 10 (#659).
func TestDiligentScholarCountsTodaysReviews(t *testing.T) {
	store := charWiki(t, 1)
	items := make([]model.SessionItem, 12)
	for i := range items {
		items[i] = model.SessionItem{CardID: "c00", UserAnswer: "word", Correct: true, Difficulty: model.DiffGood}
	}
	now := time.Now()
	if err := store.WriteSession(model.Session{StartedAt: now, EndedAt: now.Add(time.Minute), Type: "drill", Items: items}); err != nil {
		t.Fatal(err)
	}
	s, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range s.Quests {
		if q.Name == "Diligent Scholar" {
			if q.Current != 10 || !q.Done {
				t.Errorf("quest %+v after 12 reviews today, want 10/10 done", q)
			}
			return
		}
	}
	t.Error("no Diligent Scholar quest")
}
