package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// dropStale deletes the vocabulary and grammar pages an earlier run wrote
// for a lesson that this run didn't: their names follow the lesson's title
// and the points' patterns, so a better reading of the book would leave
// the old page beside the new and every card on it twice. A page's cards
// move to the page that took its place first, so their reviews stay with
// them. It returns how many pages it deleted.
func (w writer) dropStale(l Lesson) (int, error) {
	vocab := w.vocabRel(l)
	kept := map[string]bool{vocab: true} // the pages this run wrote
	grammarFor := map[string]string{}    // "grammar/l1-03-2-" -> the point's card id now
	for _, g := range l.Grammar {
		prefix := fmt.Sprintf("grammar/%s-%d-", w.lessonID(l), g.Number)
		switch {
		case g.Page != "":
			kept[g.Page] = true
			grammarFor[prefix] = w.c.courseDir() + "/" + g.Page
		case g.Link != "":
			grammarFor[prefix] = g.Link + ".md" // the wiki's own page, outside the course
		}
	}
	var stale []string
	for _, dir := range []string{"vocabulary", "grammar"} {
		pages, err := filepath.Glob(w.path(dir + "/" + w.lessonID(l) + "-*.md"))
		if err != nil {
			return 0, err
		}
		for _, p := range pages {
			if rel := dir + "/" + filepath.Base(p); !kept[rel] {
				stale = append(stale, rel)
			}
		}
	}
	for _, rel := range stale {
		if now := w.successor(rel, vocab, grammarFor); now != "" {
			if err := w.store.MoveCards(w.c.courseDir()+"/"+rel, now); err != nil {
				return 0, fmt.Errorf("carry the reviews of %s: %w", rel, err)
			}
		}
		// The page goes last: while it is there, a failure above is tried
		// again at the next run.
		if err := os.Remove(w.path(rel)); err != nil {
			return 0, err
		}
	}
	return len(stale), nil
}

// successor is the card id of the page that took a stale page's place:
// the lesson's word list, or its grammar point of the same number. None
// for a point the lesson no longer has.
func (w writer) successor(rel, vocab string, grammarFor map[string]string) string {
	if strings.HasPrefix(rel, "vocabulary/") {
		return w.c.courseDir() + "/" + vocab
	}
	for prefix, id := range grammarFor {
		if strings.HasPrefix(rel, prefix) {
			return id
		}
	}
	return ""
}
