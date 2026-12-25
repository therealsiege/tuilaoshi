package wiki

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

const courseTable = "---\ntype: vocabulary\nlevel: HSK1\n---\n\n# Words\n\n| Word | Pinyin | Meaning | Example |\n|---|---|---|---|\n"

func courseStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "vocabulary"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, rows := range map[string]string{
		"a.md": "| 一 | yī | one | 一。 |\n| 二 | èr | two | 二。 |\n| 山 | shān | mountain | 山。 |\n",
		"b.md": "| 山 | shān | hill | 山。 |\n| 去 | qù | to go | 去。 |\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, "vocabulary", name), []byte(courseTable+rows), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := NewStore(dir)
	s.Progress = t.TempDir()
	s.Course = []CourseChapter{{Number: 1, Cards: []string{"vocabulary/b.md#去", "vocabulary/b.md#山"}}}
	return s
}

func newWords(t *testing.T, s *Store, now time.Time) []string {
	t.Helper()
	_, waiting, _, err := s.splitDeck(now)
	if err != nil {
		t.Fatal(err)
	}
	return ids(waiting)
}

func ids(cards []model.Card) []string {
	var out []string
	for _, c := range cards {
		out = append(out, c.ID)
	}
	return out
}

func TestTheChaptersWordsComeFirst(t *testing.T) {
	s, now := courseStore(t), time.Now()
	got := newWords(t, s, now)
	if want := []string{"vocabulary/b.md#去", "vocabulary/b.md#山"}; !slices.Equal(got[:2], want) {
		t.Fatalf("new words %v, want %v first", got, want)
	}
	// Won early, a chapter still teaches the rest of its words.
	if err := s.RecordStageCleared(1, now); err != nil {
		t.Fatal(err)
	}
	if got := newWords(t, s, now); got[0] != "vocabulary/b.md#去" {
		t.Errorf("after chapter 1, new words %v", got)
	}
	// Past the chapter after it, its words wait their turn like any other.
	if err := s.RecordStageCleared(2, now); err != nil {
		t.Fatal(err)
	}
	if got := newWords(t, s, now); got[0] != "vocabulary/a.md#一" {
		t.Errorf("after chapter 2, new words %v", got)
	}
}

func TestAWordLearnedDoesNotComeBackAsNew(t *testing.T) {
	s, now := courseStore(t), time.Now()
	_, waiting, _, err := s.splitDeck(now)
	if err != nil {
		t.Fatal(err)
	}
	mountain := waiting[1]
	if err := s.RecordReview(&mountain, model.DiffGood, now); err != nil {
		t.Fatal(err)
	}
	got := newWords(t, s, now)
	if last := got[len(got)-1]; last != "vocabulary/a.md#山" {
		t.Errorf("new words %v; the other card of 山 should wait last", got)
	}
	pages, err := s.ListPages()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pages {
		if p.Path == "vocabulary/b.md" && p.Words["vocabulary/b.md#山"] == 0 {
			t.Errorf("the page doesn't carry its row's interval: %v", p.Words)
		}
	}
}

func TestTheRecordKeepsItsFirstLine(t *testing.T) {
	s := courseStore(t)
	for _, line := range []string{"一。", "二。"} {
		if err := s.WriteRecord(1, line); err != nil {
			t.Fatal(err)
		}
	}
	if rec, err := s.Record(); err != nil || rec[1] != "一。" {
		t.Errorf("record %v %v", rec, err)
	}
}
