package wiki

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A word listed twice on one vocabulary page never gives two cards with one
// ID (they would share one schedule): a repeated row is dropped, and a
// second reading of the same characters gets its own ID (#906).
func TestVocabPageGivesEachCardItsOwnID(t *testing.T) {
	data := "---\ntype: vocabulary\n---\n# Words\n\n" +
		"| Word | Pinyin | Meaning |\n|---|---|---|\n" +
		"| 行 | xíng | OK |\n" +
		"| 银行 | yínháng | bank |\n" +
		"| 行 | háng | row; trade |\n" +
		"| 行 | xíng | OK, will do |\n"
	p, err := ParsePage("vocabulary/hang2.md", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	cards := CardsFromPages([]model.Page{p})
	got := map[string]string{}
	for _, c := range cards {
		if prev, dup := got[c.ID]; dup {
			t.Errorf("ID %q given to both %q and %q", c.ID, prev, c.English)
		}
		got[c.ID] = c.English
	}
	want := map[string]string{
		"vocabulary/hang2.md#行":      "OK",
		"vocabulary/hang2.md#银行":     "bank",
		"vocabulary/hang2.md#行#háng": "row; trade",
	}
	if len(got) != len(want) {
		t.Errorf("cards = %v, want %v", got, want)
	}
	for id, en := range want {
		if got[id] != en {
			t.Errorf("card %q = %q, want %q", id, got[id], en)
		}
	}
}
