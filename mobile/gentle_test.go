package mobile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// A fresh phone has a day's new words due, not the whole wiki; studying
// ahead adds more, and a new word's first review starts it afresh.
func TestAFreshPhoneStartsGently(t *testing.T) {
	wikiDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(wikiDir, "characters"), 0755); err != nil {
		t.Fatal(err)
	}
	for i := range 15 {
		page := fmt.Sprintf("---\ntype: character\nlevel: HSK1\nreview_interval: 9\nnext_review: 2020-01-02\n---\n\n# 字%d\n\n- **Character**: 字%d\n- **Pinyin**: zì\n- **Meaning**: word %d\n", i, i, i)
		if err := os.WriteFile(filepath.Join(wikiDir, "characters", fmt.Sprintf("c%02d.md", i)), []byte(page), 0644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := Open(wikiDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close() //nolint:errcheck // test
	if n, err := c.DueCount(); err != nil || n != 10 {
		t.Fatalf("a fresh phone has %d due (%v), want 10", n, err)
	}
	data, err := c.Camp()
	var camp struct {
		Due     int `json:"due"`
		NewLeft int `json:"newLeft"`
		Waiting int `json:"newWaiting"`
	}
	if err != nil || json.Unmarshal([]byte(data), &camp) != nil || camp.Due != 10 || camp.NewLeft != 10 || camp.Waiting != 15 {
		t.Errorf("camp = %s %v", data, err)
	}
	list, err := c.DueCards(1)
	var cards []card
	if err != nil || json.Unmarshal([]byte(list), &cards) != nil || len(cards) != 1 || !cards[0].New || cards[0].Pinyin == "" {
		t.Fatalf("due cards %s %v; want a new word with its pinyin", list, err)
	}
	got, err := c.Review(cards[0].ID, 2)
	var after card
	if err != nil || json.Unmarshal([]byte(got), &after) != nil || after.Interval != 1 || after.New {
		t.Errorf("first review %s %v; want a day's interval, not the page's nine", got, err)
	}
	if err := c.StudyAhead(); err != nil {
		t.Fatal(err)
	}
	if n, _ := c.DueCount(); n != 14 { //nolint:errcheck // checked above
		t.Errorf("after studying ahead: %d due, want the other 14", n)
	}
}
