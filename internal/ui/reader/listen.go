package reader

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Hearing a chapter first (听书): on the shelf, l on a told chapter hides
// its text; ctrl+r reads it aloud, and three questions about it are
// answered from what was heard. Then the text opens for checking. The
// rules are camp.Hearing's, shared with the phone.

// listening is a chapter being heard.
type listening = camp.Hearing

// startListening hides a told chapter's text and asks its questions.
func (m Model) startListening(c wiki.StoryChapter) Model {
	rng := rand.New(rand.NewSource(m.now().UnixNano()))
	l, err := camp.Hear(c, rng.Perm)
	if errors.Is(err, camp.ErrNoQuestions) {
		m.status = "This chapter was told before questions came with it; ctrl+r still reads it aloud."
		return m
	}
	m.listening, m.status = l, ""
	return m
}

// updateListening takes 1-4 for an answer, enter to go on; esc leaves.
func (m Model) updateListening(k tea.KeyMsg) (Model, tea.Cmd) {
	l := m.listening
	switch {
	case key.Matches(k, m.gkeys.Back):
		m.listening = nil
	case l.Done():
		if key.Matches(k, m.gkeys.Enter) {
			c := l.Chapter
			m.listening = nil
			return m.openChapter(c), nil
		}
	case l.Answered():
		if key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace {
			l.Next()
		}
	default:
		if s := k.String(); len(s) == 1 && s[0] >= '1' {
			l.Answer(int(s[0] - '1'))
		}
	}
	return m, nil
}

func (m Model) listeningView() string {
	l := m.listening
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render(fmt.Sprintf("  听书 第%d回 %s", l.Chapter.Number, l.Chapter.Title)) + "\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Hear it first: ctrl+r reads the chapter aloud (again any time). The text opens after the questions.", m.width)) + "\n\n")
	if l.Done() {
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  %d of %d right from listening.", l.Right, len(l.Chapter.Questions))) + "\n\n")
		b.WriteString(ui.HelpStyle.Render(m.fitLine("enter read the text · esc back")))
		return b.String()
	}
	ask, choices := l.Question()
	right := l.RightChoice()
	b.WriteString(ui.ChineseStyle.Render(ui.WrapIndent(fmt.Sprintf("%d. %s", l.Q+1, ask), m.width)) + "\n")
	for i, c := range choices {
		line := fmt.Sprintf("  %d  %s", i+1, c)
		switch {
		case l.Answered() && i == right:
			line = ui.SuccessStyle.Render(line + "  ✓")
		case i == l.Picked:
			line = ui.ErrorStyle.Render(line + "  ✗")
		}
		b.WriteString(line + "\n")
	}
	help := "1-4 answer · ctrl+r hear it · esc back"
	if l.Answered() {
		help = "enter next question · ctrl+r hear it · esc back"
	}
	b.WriteString("\n" + ui.HelpStyle.Render(m.fitLine(help)))
	return b.String()
}
