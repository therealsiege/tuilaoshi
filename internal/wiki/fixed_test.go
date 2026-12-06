package wiki

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func paths(t *testing.T, s *Store) []string {
	t.Helper()
	pages, err := s.ListPages()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range pages {
		out = append(out, p.Path)
	}
	return out
}

// A Fixed store lists its pages from memory, yet sees the pages it writes
// itself, a page written outside it once told (PagesChanged), and each
// review's schedule at once.
func TestAFixedStoreSeesItsOwnWritesAndWhatItIsTold(t *testing.T) {
	store := newTestStore(t)
	store.Fixed = true
	before := paths(t, store)

	if _, err := store.AddSentenceCard(Word{"书", "shū", "book"}, "我有一本书。", time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := paths(t, store); len(got) != len(before)+1 {
		t.Errorf("after a sentence card: %d pages, want %d", len(got), len(before)+1)
	}

	outside := filepath.Join(store.Dir, "characters", "shui3.md")
	page := "---\ntype: character\nlevel: HSK1\n---\n\n# 水\n\n- **Character**: 水\n- **Pinyin**: shuǐ\n- **Meaning**: water\n"
	if err := os.WriteFile(outside, []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(paths(t, store), "characters/shui3.md") {
		t.Error("a Fixed store walked the files without being told")
	}
	store.PagesChanged()
	if !slices.Contains(paths(t, store), "characters/shui3.md") {
		t.Error("told of a new page, the store didn't list it")
	}

	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := findCard(t, cards, "characters/shui3.md")
	if err := store.RecordReview(&c, model.DiffGood, time.Now()); err != nil {
		t.Fatal(err)
	}
	pages, err := store.ListPages()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pages {
		if p.Path == "characters/shui3.md" && p.ReviewInterval == 0 {
			t.Error("a review's schedule isn't on the page listed from memory")
		}
	}
}

// fixedWiki is a store over n character pages, Fixed as on the phone.
func fixedWiki(b *testing.B, n int) *Store {
	b.Helper()
	dir := b.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		b.Fatal(err)
	}
	for i := range n {
		page := fmt.Sprintf("---\ntype: character\nlevel: HSK1\n---\n\n# %c\n\n- **Character**: %c\n- **Pinyin**: zì\n- **Meaning**: word %d\n", rune(0x4e00+i), rune(0x4e00+i), i)
		if err := os.WriteFile(filepath.Join(dir, "characters", fmt.Sprintf("c%05d.md", i)), []byte(page), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	s := NewStore(dir)
	s.Progress = b.TempDir()
	s.Fixed = true
	b.Cleanup(func() { s.Close() }) //nolint:errcheck // benchmark
	return s
}

// The phone lists 6,000 pages from memory after the first walk.
func BenchmarkListPagesFixed6000(b *testing.B) {
	s := fixedWiki(b, 6000)
	if _, err := s.ListPages(); err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := s.ListPages(); err != nil {
			b.Fatal(err)
		}
	}
}
