package world

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

type gradeMsg struct {
	call     int               // the visit it was sent from
	quest    journey.SideQuest // the request it answers
	score    int
	feedback string
	err      error
}

// submitWriting sends the written answer for grading.
func (m Model) submitWriting() (Model, tea.Cmd) {
	text := strings.TrimSpace(m.input.Value())
	if text == "" || m.grading {
		return m, nil
	}
	if m.grader == nil {
		m.note = "Writing requests need ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)."
		return m, nil
	}
	q := m.towns[m.town].Quests[m.quest]
	m.grading, m.feedback, m.note = true, "", ""
	grader, call := m.grader, m.calls
	return m, func() tea.Msg {
		score, fb, err := town.Grade(context.Background(), grader, q, text)
		return gradeMsg{call, q, score, fb, err}
	}
}

// onGrade pays a passing answer once; a failing one, or one whose pay
// couldn't be saved, can be sent again. An answer whose request was left
// while it was read is still paid if it passes.
func (m Model) onGrade(msg gradeMsg) Model {
	if m.screen != screenQuest || msg.call != m.calls {
		return m.paidLate(msg)
	}
	if m.answered > 0 { // a late grade from an earlier visit already paid it
		return m
	}
	m.grading = false
	if msg.err != nil {
		m.note = "Couldn't reach Claude: " + msg.err.Error()
		return m
	}
	m.feedback = msg.feedback
	if msg.score == 0 {
		return m
	}
	if err := town.PayWriting(m.store, msg.quest, msg.score); err != nil {
		m.loadErr = err // not paid: the answer stays to send again
		return m
	}
	m.loadErr = nil
	m.answered = msg.score
	m.input.Blur()
	return m
}

// paidLate pays for an answer whose request was left, if it passes; if
// that request is open again, it shows as paid. One already paid by an
// earlier send says nothing: it pays nothing.
func (m Model) paidLate(msg gradeMsg) Model {
	if msg.err != nil || msg.score == 0 || msg.call < m.since {
		return m
	}
	states, err := m.store.Quests(m.now())
	if err != nil {
		m.loadErr = err
		return m
	}
	if states[msg.quest.ID] == wiki.QuestDone {
		return m
	}
	if err := town.PayWriting(m.store, msg.quest, msg.score); err != nil {
		m.loadErr = err
		return m
	}
	if m.screen == screenTown {
		m.note = fmt.Sprintf("%s is pleased with what you wrote and pays you %d 铜钱.", msg.quest.Giver, msg.quest.Pay(msg.score))
	}
	if m.screen == screenQuest && m.towns[m.town].Quests[m.quest].ID == msg.quest.ID && m.answered <= 0 {
		// the request is open again: show it paid, with what it paid
		m.answered, m.feedback, m.grading, m.loadErr = msg.score, msg.feedback, false, nil
		m.input.Blur()
	}
	return m.Refresh()
}

// updateWriting types the answer; enter sends it, or returns once passed.
func (m Model) updateWriting(k tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case m.answered > 0 && (k.Type == tea.KeyEnter || k.Type == tea.KeySpace):
		m.screen = screenTown
		return m.Refresh(), nil
	case m.answered > 0:
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		return m.submitWriting()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// writingView shows the request, the answer box, and the grade.
func (m Model) writingView() string {
	q := m.towns[m.town].Quests[m.quest]
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render(q.Title) + "  " + ui.MutedStyle.Render(q.Giver+" · "+q.GiverEnglish) + "\n\n")
	b.WriteString("  " + ui.ChineseStyle.Render(q.Text) + "\n")
	b.WriteString(m.lines(ui.MutedStyle, q.English, "  ", 76) + "\n")
	b.WriteString("  " + m.input.View() + "\n\n")
	switch {
	case m.grading:
		b.WriteString(ui.MutedStyle.Render("  "+q.Giver+" reads it…") + "\n")
	case m.answered > 0:
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  %s is pleased and pays you %d 铜钱.", q.Giver, q.Pay(m.answered))) + "\n")
	case m.feedback != "":
		b.WriteString(ui.WarningStyle.Render("  Not yet: edit it and send again.") + "\n")
	}
	if m.feedback != "" {
		b.WriteString(m.lines(ui.MutedStyle, m.feedback, "  ", 76))
	}
	help := "  enter send · ctrl+space pinyin/English · esc back"
	if m.answered > 0 {
		help = "  enter back to the notice board"
	}
	b.WriteString("\n" + ui.HelpStyle.Render(help))
	return b.String()
}
