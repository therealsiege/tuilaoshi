package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A meaning or example holding a line break (merged OCR text) still writes
// one table row per word, and one bullet per example (#910).
func TestWrittenRowsAndExamplesStayOnOneLine(t *testing.T) {
	dir := t.TempDir()
	l := testLesson()
	v := &l.Texts[0].Vocab[0]
	v.Meaning = "to be\nsurnamed"
	v.Example = &Example{Chinese: "我姓王。", Pinyin: "Wǒ xìng\nWáng.", English: "My surname is Wang.\n\nIII. Listening Text: …"}
	w := writer{wiki: dir, c: integratedChinese(1), today: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), links: grammarLinks(dir)}
	if err := w.vocabPage(l); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(w.path(w.vocabRel(l)))
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	_, table, _ := strings.Cut(body, "| Word")
	for _, line := range strings.Split(strings.TrimSpace(table), "\n") {
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			t.Errorf("table broken at line %q", line)
		}
	}
	if !strings.Contains(body, "| to be surnamed") || !strings.Contains(body, "My surname is Wang. III. Listening Text: …") {
		t.Errorf("row text not joined onto one line:\n%s", body)
	}

	var b strings.Builder
	writeExamples(&b, []Example{*v.Example})
	if got := b.String(); strings.Count(strings.TrimSpace(got), "\n") != 2 { // heading, blank, one bullet
		t.Errorf("example split across lines:\n%q", got)
	}
}
