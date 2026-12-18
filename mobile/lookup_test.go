package mobile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// addPage writes a page into the core's wiki and forgets the index.
func addPage(t *testing.T, c *Core, path, body string) {
	t.Helper()
	full := filepath.Join(c.store.Dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	c.lookup = nil
}

func TestLookUpFindsAPageAndLaysItOutWithPinyin(t *testing.T) {
	c := openCore(t)
	addPage(t, c, "grammar/ba3.md", "---\ntype: grammar\nlevel: HSK3\n---\n\n# 把 Construction\n\n- 请把书给我。(Qǐng bǎ shū gěi wǒ.) — Please give me the book.\n\nSee [[characters/shu1]].\n")
	addPage(t, c, "vocabulary/school.md", "---\ntype: vocabulary\nlevel: HSK2\n---\n\n# School\n\n| Word | Pinyin | Meaning |\n|---|---|---|\n| 书包 | shūbāo | schoolbag |\n")
	type found struct {
		Total int `json:"total"`
		Pages []struct {
			Path, Title, Word string
		} `json:"pages"`
	}
	for q, want := range map[string]string{"书": "characters/shu1.md", "shu": "characters/shu1.md", "shū": "characters/shu1.md", "book": "characters/shu1.md", "construction": "grammar/ba3.md", "schoolbag": "vocabulary/school.md"} {
		got := decode[found](t)(c.LookUp(q))
		if got.Total == 0 || got.Pages[0].Path != want {
			t.Errorf("%q found %+v; want %s first", q, got, want)
		}
	}
	if got := decode[found](t)(c.LookUp("schoolbag")); !strings.Contains(got.Pages[0].Word, "书包") {
		t.Errorf("the word list's row should show: %+v", got.Pages[0])
	}
	if got := decode[found](t)(c.LookUp("  ")); got.Total != 0 || got.Pages == nil {
		t.Errorf("an empty search finds nothing: %+v", got)
	}

	type page struct {
		Title  string `json:"title"`
		Blocks []struct {
			Kind   string  `json:"kind"`
			Tokens []token `json:"tokens"`
			Links  []struct{ Path, Title string }
		} `json:"blocks"`
	}
	p := decode[page](t)(c.WikiPage("grammar/ba3.md"))
	if p.Title != "把 Construction" || len(p.Blocks) != 3 || p.Blocks[1].Kind != "item" {
		t.Fatalf("page %+v", p)
	}
	var shu *token
	for i, tok := range p.Blocks[1].Tokens {
		if tok.Text == "书" {
			shu = &p.Blocks[1].Tokens[i]
		}
		if !tok.Word && strings.Count(strings.TrimSpace(tok.Text), " ") > 0 {
			t.Errorf("English should flow a word at a time: %q", tok.Text)
		}
	}
	if shu == nil || shu.Pinyin != "shū" || shu.English != "book" {
		t.Errorf("书 in the example: %+v", shu)
	}
	if l := p.Blocks[2].Links; len(l) != 1 || l[0].Path != "characters/shu1.md" {
		t.Errorf("links %+v", l)
	}
	if _, err := c.WikiPage("grammar/none.md"); err == nil {
		t.Error("a missing page opened")
	}
}

func TestRadicalsCarryTheirCharactersAndMnemonics(t *testing.T) {
	c := openCore(t)
	addPage(t, c, "characters/hao3.md", "---\ntype: character\nlevel: HSK1\n---\n\n# 好\n\n- **Character**: 好\n- **Pinyin**: hǎo\n- **Meaning**: good\n")
	type family struct {
		Radical  string `json:"radical"`
		Name     string `json:"name"`
		Examples []radicalChar
	}
	fams := decode[[]family](t)(c.Radicals())
	if len(fams) != 30 || fams[0].Radical != "氵" || fams[0].Name != "water" {
		t.Fatalf("families %d, first %+v", len(fams), fams[0])
	}
	for _, f := range fams {
		if f.Radical != "女" {
			continue
		}
		for _, e := range f.Examples {
			if e.Char == "好" && (e.Page != "characters/hao3.md" || e.Story == "" || len(e.Parts) != 2 || e.Pinyin != "hǎo") {
				t.Errorf("好: %+v", e)
			}
		}
		return
	}
	t.Error("no 女 family")
}

func TestAChaptersQuestionsAreAnsweredByTheMacsRules(t *testing.T) {
	c := openCore(t)
	if err := c.TellSampleChapter(); err != nil {
		t.Fatal(err)
	}
	type shelf struct {
		Chapters []toldChapter `json:"chapters"`
	}
	s := decode[shelf](t)(c.Storyteller())
	if len(s.Chapters) != 1 || s.Chapters[0].Questions != 2 {
		t.Fatalf("shelf %+v", s)
	}
	h := decode[hearingView](t)(c.HearChapter(s.Chapters[0].ID))
	if h.Question != 1 || h.Of != 2 || len(h.Choices) != 3 || h.Picked != -1 || h.RightChoice != -1 || !strings.Contains(h.Text, "花果山") {
		t.Fatalf("first question %+v", h)
	}
	wrong := 0
	for i, ch := range h.Choices {
		if ch != "石头里" {
			wrong = i
		}
	}
	h = decode[hearingView](t)(c.AnswerChapter(wrong))
	if h.Picked != wrong || h.RightChoice < 0 || h.Choices[h.RightChoice] != "石头里" || h.Right != 0 {
		t.Fatalf("after a wrong answer %+v", h)
	}
	if h = decode[hearingView](t)(c.AnswerChapter(h.RightChoice)); h.Picked != wrong {
		t.Error("a question takes one answer")
	}
	h = decode[hearingView](t)(c.NextChapterQuestion())
	right := 0
	for i, ch := range h.Choices {
		if ch == "花果山" {
			right = i
		}
	}
	decode[hearingView](t)(c.AnswerChapter(right))
	h = decode[hearingView](t)(c.NextChapterQuestion())
	if !h.Done || h.Right != 1 || h.Question != 2 {
		t.Errorf("at the end %+v", h)
	}
	if _, err := c.HearChapter("story:9"); err == nil {
		t.Error("an untold chapter was heard")
	}
}
