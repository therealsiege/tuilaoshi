package reader

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/segment"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// sentenceOf is the sentence the card for word was saved with.
func sentenceOf(t *testing.T, m Model, word string) string {
	t.Helper()
	cards, err := m.store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cards {
		if strings.HasSuffix(c.ID, "sentence-cards.md#"+word) && len(c.Examples) == 1 {
			return c.Examples[0]
		}
	}
	t.Fatalf("no sentence card for %s", word)
	return ""
}

// A sentence card from a line of dialogue keeps what was said, not who
// said it: "服务员：" isn't part of the sentence to review.
func TestASentenceCardLeavesOutTheSpeaker(t *testing.T) {
	m := openRestaurant(t)
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if got := sentenceOf(t, m, "菜单"); strings.Contains(got, "服务员") || !strings.HasPrefix(got, "这是菜单。") {
		t.Errorf("sentence %q: want the line without its speaker", got)
	}
}

// The same for an episode's line, whose speaker the reader puts in front.
func TestAnEpisodeSentenceCardLeavesOutTheSpeaker(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"vocabulary/food.md": food})
	m := New(store).SetSize(80, 30).Refresh()
	m = m.OpenEpisode(model.Episode{Title: "ep", Lines: []model.DialogueLine{
		{Speaker: "小张", Chinese: "这是菜单。"},
	}})
	for m.current() != "菜单" {
		m = press(m, tea.KeyRight)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if got := sentenceOf(t, m, "菜单"); strings.Contains(got, "小张") || !strings.HasPrefix(got, "这是菜单。") {
		t.Errorf("sentence %q: want the line without its speaker", got)
	}
}

// A word in the speaker's name still gets its whole line: there is no
// other sentence to blank it in.
func TestASentenceCardForTheSpeakerKeepsTheLine(t *testing.T) {
	m := openRestaurant(t)
	for m.current() != "服务员" {
		m = press(m, tea.KeyRight)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if got := sentenceOf(t, m, "服务员"); !strings.Contains(got, "服务员") {
		t.Errorf("sentence %q: lost the word itself", got)
	}
}

// Narration that quotes someone isn't a speaker's label: "老李说：" is
// part of the sentence, and so is anything before an opening quote.
func TestASentenceCardKeepsNarrationBeforeAQuote(t *testing.T) {
	known := map[string]bool{"老李": true, "父母": true, "你们": true, "小姐": true}
	for _, line := range []string{
		"老李说：“从小父母就不允许。”",
		"小姐问：你们好！",
		"信上写道：父母都好。",
		"小姐：“你们好！”",
	} {
		toks := segment.Split(line, known)
		tok := -1
		for i, tk := range toks {
			if tk.Text == "父母" || tk.Text == "你们" {
				tok = i
			}
		}
		if tok < 0 {
			t.Fatalf("%s: no card word in %v", line, toks)
		}
		if got := spoken(toks, tok); got != line {
			t.Errorf("sentence %q, want the whole line %q", got, line)
		}
	}
}
