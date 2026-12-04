package mobile

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A course dialogue as cmd/ingest writes it, in words written for the test.
func writeCourseEpisode(t *testing.T, wikiDir string) {
	t.Helper()
	dir := filepath.Join(wikiDir, "private", "courses", "test-course", "episodes", "c1-l01-1")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"zh.srt":     "1\n00:00:00,500 --> 00:00:02,000\n小明：你去公园吗？\n\n2\n00:00:02,500 --> 00:00:04,000\n小红：我去公园散步。\n\n",
		"en.srt":     "1\n00:00:00,500 --> 00:00:02,000\nAre you going to the park?\n\n2\n00:00:02,500 --> 00:00:04,000\nI'm going for a walk in the park.\n\n",
		"pinyin.srt": "1\n00:00:00,500 --> 00:00:02,000\nNǐ qù gōngyuán ma?\n\n2\n00:00:02,500 --> 00:00:04,000\nWǒ qù gōngyuán sànbù.\n\n",
		"title.txt":  "Lesson 1 · At the Park\nTest Course · Lesson 1\n",
		"audio.mp3":  "not really audio",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadingACourseDialogue(t *testing.T) {
	wikiDir := t.TempDir()
	writeCourseEpisode(t, wikiDir)
	c, err := Open(wikiDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	list, err := c.Readings()
	if err != nil {
		t.Fatal(err)
	}
	var items []readingItem
	if err := json.Unmarshal([]byte(list), &items); err != nil || len(items) == 0 {
		t.Fatalf("readings %s %v", list, err)
	}
	if items[0].ID != "private:c1-l01-1" || items[0].Title != "Lesson 1 · At the Park" || items[0].Tag != "Test Course · Lesson 1" {
		t.Errorf("course item %+v", items[0])
	}
	data, err := c.Reading(items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Audio string        `json:"audio"`
		Lines []readingLine `json:"lines"`
	}
	if err := json.Unmarshal([]byte(data), &r); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(r.Audio, "audio.mp3") || len(r.Lines) != 2 {
		t.Fatalf("audio %q lines %d", r.Audio, len(r.Lines))
	}
	l := r.Lines[1]
	if l.Speaker != "小红" || l.English == "" || l.Pinyin != "Wǒ qù gōngyuán sànbù." || l.StartMs != 2500 || l.EndMs != 4000 {
		t.Errorf("line %+v", l)
	}
	for _, line := range r.Lines {
		for _, tok := range line.Tokens {
			if tok.Word && tok.Pinyin == "" {
				t.Errorf("%q has no pinyin", tok.Text)
			}
		}
	}
	if got := l.Tokens[0]; got.Text != "我" || got.Pinyin != "Wǒ" {
		t.Errorf("first word %+v", got)
	}
}

// A word marked unknown twice in one visit to a text, by a double tap or
// a retry, is sent to the reviews once; opening the text again lets it be
// marked again.
func TestMarkingAWordTwiceInAVisitCountsOnce(t *testing.T) {
	dir := fixtureWiki(t)
	if err := os.MkdirAll(filepath.Join(dir, "readings"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "readings", "shu.md"), []byte("---\ntype: reading\nlevel: HSK1\n---\n\n# 书\n\n## Text\n\n这是我的书。\n"), 0644); err != nil {
		t.Fatal(err)
	}
	c, err := Open(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	if _, err := c.Reading("page:readings/shu.md"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 2 { // a double tap: both calls start before either returns
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, err := c.MarkUnknown("书"); err != nil || !ok {
				t.Errorf("MarkUnknown(书) = %v, %v", ok, err)
			}
		}()
	}
	wg.Wait()
	if ok, err := c.MarkUnknown("书"); err != nil || !ok {
		t.Errorf("MarkUnknown(书) again = %v, %v", ok, err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(c.store.Progress, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	lapses := func() (n int) {
		t.Helper()
		if err := db.QueryRow(`SELECT coalesce(sum(lapses), 0) FROM schedules`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := lapses(); n != 1 {
		t.Errorf("书 marked three times in one visit: %d lapses, want 1", n)
	}
	if _, err := c.Reading("page:readings/shu.md"); err != nil {
		t.Fatal(err)
	}
	if ok, err := c.MarkUnknown("书"); err != nil || !ok {
		t.Errorf("MarkUnknown(书) on a new visit = %v, %v", ok, err)
	}
	if n := lapses(); n != 2 {
		t.Errorf("书 marked on a second visit: %d lapses, want 2", n)
	}
}
