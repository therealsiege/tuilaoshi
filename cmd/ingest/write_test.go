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

func testLesson() Lesson {
	l := parseLesson(fixture, 1, 1)
	findExamples([]Lesson{l})
	return l
}

func TestWriteLesson(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "grammar"), 0755); err != nil {
		t.Fatal(err)
	}
	page := "---\ntype: grammar\n---\n\n# Questions with 吗\n\n- **Pattern**: Statement + 吗？\n"
	if err := os.WriteFile(filepath.Join(dir, "grammar", "ma5-questions.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	l := testLesson()
	w := writer{wiki: dir, c: integratedChinese(1), today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), links: grammarLinks(dir)}
	if link := w.linkFor(&l.Grammar[0]); link != "grammar/ma5-questions" {
		t.Errorf("grammar link %q", link)
	}
	l.Grammar[0].Number = 1
	if err := w.grammarPage(l, &l.Grammar[0]); err != nil {
		t.Fatal(err)
	}
	for k := range l.Texts {
		if err := w.episode(l, k); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.vocabPage(l); err != nil {
		t.Fatal(err)
	}
	if err := w.lessonPage(l); err != nil {
		t.Fatal(err)
	}
	if err := w.indexPage(); err != nil {
		t.Fatal(err)
	}

	store := wiki.NewStore(dir)
	store.Progress = t.TempDir()
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]model.Card{}
	for _, c := range cards {
		words[c.Chinese] = c
	}
	park := words["公园"]
	if park.Pinyin != "gōngyuán" || park.English != "park (n)" || len(park.Examples) != 1 || !strings.Contains(park.Examples[0], "Are you going to the park?") {
		t.Errorf("the word's card %+v", park)
	}
	if !strings.HasPrefix(park.ID, integratedChinese(1).courseDir()+"/vocabulary/l1-01-gong1-yuan2.md#") {
		t.Errorf("vocabulary page %q", park.ID)
	}

	eps, err := store.CourseEpisodes()
	if err != nil || len(eps) != 1 {
		t.Fatalf("episodes %d %v", len(eps), err)
	}
	ep := eps[0]
	if ep.Title != "Lesson 1 · Dialogue I: Meeting a Friend" || ep.Course != "Integrated Chinese 1 · Lesson 1: At the Park" || len(ep.Lines) != 3 {
		t.Errorf("episode %q %q %d", ep.Title, ep.Course, len(ep.Lines))
	}
	for _, line := range ep.Lines {
		if line.Speaker == "" || line.Pinyin == "" || line.English == "" || line.End <= line.Start {
			t.Errorf("line %+v", line)
		}
	}

	index, err := os.ReadFile(filepath.Join(dir, integratedChinese(1).courseDir(), "index.md"))
	if err != nil || !strings.Contains(string(index), "Lesson 1: At the Park") || !strings.Contains(string(index), "topic: Meeting a Friend") {
		t.Errorf("index %q %v", index, err)
	}
}
