package lookup

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func titles(entries []Entry, hits []Hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, entries[h.Entry].Title)
	}
	return out
}

func TestSearchRanksWholeWordsFirst(t *testing.T) {
	var entries []Entry
	for _, e := range []struct{ title, pinyin string }{{"小说 novel", "xiǎoshuō"}, {"水 water", "shuǐ"}, {"书 book", "shū"}} {
		entries = append(entries, NewEntry(model.Page{Title: e.title, Pinyin: e.pinyin}))
	}
	var got []string
	for _, i := range Match(entries, "shu") {
		got = append(got, entries[i].Title)
	}
	if strings.Join(got, ",") != "书 book,水 water,小说 novel" {
		t.Errorf("ranked %v; want 书 (shu), then 水 (starts shui), then 小说 (shu inside xiaoshuo)", got)
	}
}

func TestSearchFindsChinesePinyinWithOrWithoutTonesAndEnglish(t *testing.T) {
	pages := []model.Page{
		{Path: "vocabulary/study.md", Type: "vocabulary", Level: "HSK2", Title: "Study words"},
		{Path: "characters/shu1-book.md", Type: "character", Level: "HSK1", Title: "书 Book", Character: "书", Pinyin: "shū", Meaning: "book"},
		{Path: "grammar/ba3-construction.md", Type: "grammar", Level: "HSK3", Title: "把 Construction"},
	}
	entries := WithWords(Index(pages), []model.Card{
		{ID: "vocabulary/study.md#书包", Chinese: "书包", Pinyin: "shūbāo", English: "schoolbag"},
		{ID: "characters/shu1-book.md", Chinese: "书", Pinyin: "shū", English: "book"},
	})
	for q, want := range map[string]string{
		"书": "书 Book,Study words", "shū": "书 Book,Study words", "shu1": "书 Book", "book": "书 Book",
		"schoolbag": "Study words", "shubao": "Study words", "construction": "把 Construction",
	} {
		if got := strings.Join(titles(entries, Search(entries, q)), ","); got != want {
			t.Errorf("%q found %q; want %q", q, got, want)
		}
	}
	hits := Search(entries, "schoolbag")
	if hits[0].Word == nil || hits[0].Word.Chinese != "书包" {
		t.Errorf("a page found by its word list should say which word: %+v", hits[0])
	}
	if hits := Search(entries, "书"); hits[0].Word != nil {
		t.Error("a page found by its own fields has no word")
	}
}

func TestBlocksTakeTheMarkdownOut(t *testing.T) {
	body := "# 把 Construction\n\n- **Pattern**: S + 把 + O + V\n\nThe 把 (bǎ) construction\nmoves the object.\n\n" +
		"## Words\n\n| Word | Pinyin |\n|------|--------|\n| 课题 | kètí |\n\n1. First rule\n\n- [[grammar/le5-completion]] — with 了\n- [[grammar/x|Other]]\n"
	name := func(p string) string {
		if p == "grammar/le5-completion.md" {
			return "了 Completion"
		}
		return ""
	}
	bs := Blocks(body, name)
	var got []string
	for _, b := range bs {
		got = append(got, b.Kind+":"+b.Text)
	}
	want := []string{
		"heading:把 Construction", "item:Pattern: S + 把 + O + V", "text:The 把 (bǎ) construction moves the object.",
		"heading:Words", "header:Word · Pinyin", "row:课题 · kètí", "item:1. First rule",
		"item:了 Completion — with 了", "item:Other",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("blocks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if bs[0].Level != 1 || bs[3].Level != 2 {
		t.Errorf("heading levels %d %d", bs[0].Level, bs[3].Level)
	}
	if l := bs[7].Links; len(l) != 1 || l[0] != "grammar/le5-completion.md" {
		t.Errorf("links %v", l)
	}
	if c := bs[5].Cells; len(c) != 2 || c[0] != "课题" {
		t.Errorf("cells %v", c)
	}
}
