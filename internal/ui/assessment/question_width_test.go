package assessment

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A level-check question fits a 40-column window: the prompt, choices
// with long meanings, the last answer and the keys wrap (#857).
func TestALevelCheckQuestionFitsFortyColumns(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	long := []string{
		"喜 xi3 to be fond of; to like; to enjoy; to be keen on",
		"爱 ai4 to love; to be fond of; to like; affection; to be inclined",
		"怕 pa4 to be afraid; to fear; to dread; to be unable to endure",
		"想 xiang3 to think; to believe; to suppose; to wish; to miss someone",
	}
	pages := map[string]string{"overview.md": "# Overview\n\n## Current Level Assessment\n_Pending_\n\n## Roadmap\n"}
	for _, c := range long {
		f := strings.SplitN(c, " ", 3)
		pages[fmt.Sprintf("characters/%s.md", f[1])] = fmt.Sprintf(
			"---\ntype: character\nlevel: HSK3\n---\n\n# %s (%s)\n\n- **Character**: %s\n- **Pinyin**: %s\n- **Meaning**: %s\n", f[0], f[1], f[0], f[1], f[2])
	}
	const w = 40
	m := New(uitest.Wiki(t, pages)).SetSize(w, 30).Refresh()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.phase != phaseAsking {
		t.Fatalf("enter did not start the check: phase %v", m.phase)
	}
	fits := func(when string) {
		t.Helper()
		for _, l := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(l) > w {
				t.Errorf("%s: %d columns in a %d-column window: %q", when, ansi.StringWidth(l), w, ansi.Strip(l))
			}
		}
	}
	fits("first question")
	m.selected = (m.check.Question.Correct + 1) % len(m.check.Question.Choices) // a wrong answer
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.phase != phaseAsking || m.check.Last == "" {
		t.Fatalf("after a wrong answer: phase %v, last %q", m.phase, m.check.Last)
	}
	fits("after a wrong answer")
}
