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
// them. A page nothing took the place of (a point this run didn't find)
// stays: a failed or partial read mustn't delete it. It returns how many
// pages it deleted and how many it left.
func (w writer) dropStale(l Lesson) (dropped, left int, err error) {
	vocab := w.vocabRel(l)
	kept := map[string]bool{strings.ToLower(vocab): true} // the pages this run wrote, by name in any case
	grammarFor := map[string]string{}                     // "grammar/l1-03-2-" -> the point's card id now
	for _, g := range l.Grammar {
		prefix := w.grammarPrefix(l, g.Number)
		switch {
		case g.Page != "":
			kept[strings.ToLower(g.Page)] = true
			grammarFor[prefix] = w.c.courseDir() + "/" + g.Page
		case g.Link != "":
			grammarFor[prefix] = g.Link + ".md" // the wiki's own page, outside the course
		}
	}
	for _, dir := range []string{"vocabulary", "grammar"} {
		pages, err := filepath.Glob(w.path(dir + "/" + w.lessonID(l) + "-*.md"))
		if err != nil {
			return dropped, left, err
		}
		for _, p := range pages {
			rel := dir + "/" + filepath.Base(p)
			if kept[strings.ToLower(rel)] {
				continue // on a disk that ignores case, this is the page just written
			}
			now := w.successor(rel, vocab, grammarFor)
			if now == "" {
				left++
				continue
			}
			if err := w.store.MoveCards(w.c.courseDir()+"/"+rel, now); err != nil {
				return dropped, left, fmt.Errorf("carry the reviews of %s: %w", rel, err)
			}
			// The page goes last: while it is there, a failure above is
			// tried again at the next run.
			if err := os.Remove(p); err != nil {
				return dropped, left, err
			}
			dropped++
		}
	}
	return dropped, left, nil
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

// grammarPrefix begins the names of a lesson's grammar point's pages:
// "grammar/l1-03-2-", then the slug of its pattern.
func (w writer) grammarPrefix(l Lesson, number int) string {
	return fmt.Sprintf("grammar/%s-%d-", w.lessonID(l), number)
}
