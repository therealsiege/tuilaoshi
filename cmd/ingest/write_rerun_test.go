package main

import (
	"os"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Rerunning ingest on the same material days later leaves a page's
// next_review where the first run put it (#912).
func TestRerunKeepsAPagesNextReview(t *testing.T) {
	dir := t.TempDir()
	l := testLesson()
	run := func(today time.Time) string {
		w := writer{wiki: dir, c: integratedChinese(1), today: today, links: grammarLinks(dir)}
		if err := w.vocabPage(l); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(w.path(w.vocabRel(l)))
		if err != nil {
			t.Fatal(err)
		}
		p, err := wiki.ParsePage("v.md", data)
		if err != nil {
			t.Fatal(err)
		}
		return wiki.FormatDate(p.NextReview)
	}
	first := run(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	again := run(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	if again != first {
		t.Errorf("next_review moved from %s to %s on a rerun", first, again)
	}
}
