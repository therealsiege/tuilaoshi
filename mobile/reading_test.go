package mobile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
