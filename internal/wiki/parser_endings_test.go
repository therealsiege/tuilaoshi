package wiki

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A page saved with a byte-order mark still has its frontmatter read, so it
// still gives its card (#904).
func TestParsePageReadsAPageWithABOM(t *testing.T) {
	data := "\xEF\xBB\xBF---\ntype: character\n---\n# 好\n\n- **Character**: 好\n- **Meaning**: good\n"
	p, err := ParsePage("characters/hao3.md", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if p.Type != "character" {
		t.Fatalf("type = %q, want character", p.Type)
	}
	if cards := CardsFromPages([]model.Page{p}); len(cards) != 1 {
		t.Fatalf("got %d cards, want 1", len(cards))
	}
}

// A page saved with CRLF line endings reads like the same page with LF: no
// stray \r in the title, and the grammar pattern is found (#904).
func TestParsePageReadsAPageWithCRLF(t *testing.T) {
	lf := "---\ntype: grammar\n---\n# 把 sentences\n\n## Pattern\n\nS 把 O V\n\n## Examples\n\n- 我把书放在桌子上。\n"
	crlf := ""
	for _, r := range lf {
		if r == '\n' {
			crlf += "\r"
		}
		crlf += string(r)
	}
	want, err := ParsePage("grammar/ba3.md", []byte(lf))
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParsePage("grammar/ba3.md", []byte(crlf))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != want.Title {
		t.Errorf("title = %q, want %q", got.Title, want.Title)
	}
	gc, wc := CardsFromPages([]model.Page{got}), CardsFromPages([]model.Page{want})
	if len(gc) != 1 || len(wc) != 1 {
		t.Fatalf("cards: got %d, want %d (both 1)", len(gc), len(wc))
	}
	if gc[0].Chinese != wc[0].Chinese || gc[0].English != wc[0].English {
		t.Errorf("card = %q / %q, want %q / %q", gc[0].Chinese, gc[0].English, wc[0].Chinese, wc[0].English)
	}
	if len(gc[0].Examples) != len(wc[0].Examples) {
		t.Errorf("examples = %q, want %q", gc[0].Examples, wc[0].Examples)
	}
}
