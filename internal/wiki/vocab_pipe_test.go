package wiki

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// An escaped pipe inside a vocabulary cell stays in that cell instead of
// splitting the row (#905).
func TestVocabRowKeepsAnEscapedPipe(t *testing.T) {
	data := "---\ntype: vocabulary\n---\n# Words\n\n" +
		"| Word | Pinyin | Meaning | Example |\n|---|---|---|---|\n" +
		"| 或 | huò | or (A \\| B) | 茶或咖啡 |\n"
	p, err := ParsePage("vocabulary/huo4.md", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	cards := CardsFromPages([]model.Page{p})
	if len(cards) != 1 {
		t.Fatalf("got %d cards, want 1", len(cards))
	}
	c := cards[0]
	if c.English != "or (A | B)" {
		t.Errorf("English = %q, want %q", c.English, "or (A | B)")
	}
	if len(c.Examples) != 1 || c.Examples[0] != "茶或咖啡" {
		t.Errorf("Examples = %q, want [茶或咖啡]", c.Examples)
	}
}
