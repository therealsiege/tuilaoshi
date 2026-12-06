package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// writeLesson writes a lesson's pages as build does, then drops the pages
// an earlier run wrote that this one didn't.
func writeLesson(t *testing.T, w writer, l *Lesson) {
	t.Helper()
	for gi := range l.Grammar {
		if err := w.grammarPage(*l, &l.Grammar[gi]); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.vocabPage(*l); err != nil {
		t.Fatal(err)
	}
	if err := w.lessonPage(*l); err != nil {
		t.Fatal(err)
	}
	if _, err := w.dropStale(*l); err != nil {
		t.Fatal(err)
	}
}

// A rerun that names a lesson's pages differently (a better reading of its
// title, say) leaves no old page behind to double its cards, and the cards
// reviewed on the old pages keep their history on the new ones.
func TestRerunDropsRenamedPagesAndCarriesTheirReviews(t *testing.T) {
	dir := t.TempDir()
	store := wiki.NewStore(dir)
	store.Progress = t.TempDir()
	defer store.Close() //nolint:errcheck // a test's store
	w := writer{wiki: dir, c: integratedChinese(1), today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), store: store}

	l := testLesson()
	l.Grammar = l.Grammar[:1]
	l.Grammar[0].Number = 1
	writeLesson(t, w, &l)
	newVocab, newGrammar := w.vocabRel(l), l.Grammar[0].Page

	// An earlier run's names for the same pages.
	oldVocab, oldGrammar := "vocabulary/l1-01-di4-yi1-ke4-gong1-yuan2.md", "grammar/l1-01-1-old-slug.md"
	for _, p := range [][2]string{{newVocab, oldVocab}, {newGrammar, oldGrammar}} {
		if err := os.Rename(w.path(p[0]), w.path(p[1])); err != nil {
			t.Fatal(err)
		}
	}
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	var reviewed []string
	for i := range cards {
		c := &cards[i]
		if c.Chinese == "公园" || strings.HasSuffix(c.ID, oldGrammar) {
			if err := store.RecordReview(c, model.DiffGood, time.Now()); err != nil {
				t.Fatal(err)
			}
			reviewed = append(reviewed, c.ID)
		}
	}
	if len(reviewed) != 2 {
		t.Fatalf("reviewed %v: want the word 公园 and the grammar page", reviewed)
	}

	writeLesson(t, w, &l)

	for _, p := range []string{oldVocab, oldGrammar} {
		if _, err := os.Stat(w.path(p)); !os.IsNotExist(err) {
			t.Errorf("%s is still there (%v): its cards are doubled", p, err)
		}
	}
	scheduled, err := store.Scheduled()
	if err != nil {
		t.Fatal(err)
	}
	courseDir := w.c.courseDir() + "/"
	for _, id := range []string{courseDir + newVocab + "#公园", courseDir + newGrammar} {
		if !scheduled[id] {
			t.Errorf("%s has no schedule: its review stayed on the old page (scheduled %v)", id, scheduled)
		}
	}
	for _, id := range reviewed {
		if scheduled[id] {
			t.Errorf("%s keeps a schedule after its page is gone", id)
		}
	}
}

// A page of another lesson whose id begins the same way is not this
// lesson's: lesson 1's rerun leaves lesson 10's pages alone.
func TestRerunKeepsOtherLessonsPages(t *testing.T) {
	dir := t.TempDir()
	w := writer{wiki: dir, c: integratedChinese(1), today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), store: wiki.NewStore(dir)}
	w.store.Progress = t.TempDir()
	defer w.store.Close() //nolint:errcheck // a test's store
	other := w.path("vocabulary/l1-10-words.md")
	if err := os.MkdirAll(filepath.Dir(other), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("---\ntype: vocabulary\n---\n\n# Words\n"), 0644); err != nil {
		t.Fatal(err)
	}
	l := testLesson()
	l.Grammar = nil
	writeLesson(t, w, &l)
	if _, err := os.Stat(other); err != nil {
		t.Errorf("lesson 10's page went with lesson 1's rerun: %v", err)
	}
}
