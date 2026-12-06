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
	if _, _, err := w.dropStale(*l); err != nil {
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

// reviewed records a review of each card whose id ends with one of ids.
func reviewed(t *testing.T, store *wiki.Store, suffixes ...string) {
	t.Helper()
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for i := range cards {
		for _, s := range suffixes {
			if strings.HasSuffix(cards[i].ID, s) {
				if err := store.RecordReview(&cards[i], model.DiffGood, time.Now()); err != nil {
					t.Fatal(err)
				}
				n++
			}
		}
	}
	if n != len(suffixes) {
		t.Fatalf("reviewed %d cards of %v", n, suffixes)
	}
}

func staleWriter(t *testing.T) writer {
	dir := t.TempDir()
	store := wiki.NewStore(dir)
	store.Progress = t.TempDir()
	t.Cleanup(func() { store.Close() }) //nolint:errcheck // a test's store
	return writer{wiki: dir, c: integratedChinese(1), today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), store: store}
}

// A point the rerun no longer finds keeps its page and its reviews: a
// failed or partial read of the book mustn't delete what it missed.
func TestRerunKeepsAPointItNoLongerFinds(t *testing.T) {
	w := staleWriter(t)
	l := testLesson()
	l.Grammar = l.Grammar[:1]
	l.Grammar[0].Number = 1
	writeLesson(t, w, &l)
	page := l.Grammar[0].Page
	l.Grammar = nil
	n, kept, err := w.dropStale(l)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.path(page)); err != nil || n != 0 || kept != 1 {
		t.Errorf("deleted %d, kept %d (%v): want %s kept and counted", n, kept, err, page)
	}
}

// A point that now links to the wiki's own grammar page takes its reviews
// there.
func TestRerunCarriesAPointsReviewsToTheWikiPageItLinks(t *testing.T) {
	w := staleWriter(t)
	wikiPage := "---\ntype: grammar\n---\n\n# Questions with 吗\n\n- **Pattern**: Statement + 吗？\n"
	if err := os.MkdirAll(filepath.Join(w.wiki, "grammar"), 0755); err != nil {
		t.Fatal(err)
	}
	l := testLesson()
	l.Grammar = l.Grammar[:1]
	l.Grammar[0].Number = 1
	writeLesson(t, w, &l)
	old := l.Grammar[0].Page
	reviewed(t, w.store, old)
	if err := os.WriteFile(filepath.Join(w.wiki, "grammar", "ma5-questions.md"), []byte(wikiPage), 0644); err != nil {
		t.Fatal(err)
	}
	l.Grammar[0].Page, l.Grammar[0].Link = "", "grammar/ma5-questions"
	if _, _, err := w.dropStale(l); err != nil {
		t.Fatal(err)
	}
	got, err := w.store.Scheduled()
	if err != nil {
		t.Fatal(err)
	}
	if !got["grammar/ma5-questions.md"] {
		t.Errorf("scheduled %v: the point's review didn't go to the wiki's page", got)
	}
	if _, err := os.Stat(w.path(old)); !os.IsNotExist(err) {
		t.Errorf("%s is still there", old)
	}
}

// A page named as the rerun names it but for letter case is the page the
// rerun just wrote, on a disk that ignores case: it stays.
func TestRerunKeepsAPageNamedButForCase(t *testing.T) {
	w := staleWriter(t)
	l := testLesson()
	l.Grammar = nil
	writeLesson(t, w, &l)
	vocab := w.vocabRel(l)
	upper := strings.Replace(vocab, "gong1", "Gong1", 1)
	if err := os.Rename(w.path(vocab), w.path(upper)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.dropStale(l); err != nil {
		t.Fatal(err)
	}
	pages, _ := filepath.Glob(w.path("vocabulary/*.md")) //nolint:errcheck // a fixed pattern
	if len(pages) != 1 {
		t.Errorf("vocabulary pages %v: the page written went with its old-case name", pages)
	}
}
