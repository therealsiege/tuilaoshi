package diary

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// shown is how many past entries the diary shows.
const shown = 4

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("日记 Travel diary") + "  " + ui.MutedStyle.Render(fmt.Sprintf("第%d天 day %d on the road", m.day, m.day)) + "\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if m.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent("Could not save the entry: "+m.saveErr.Error(), m.width)) + "\n\n")
	}
	if !m.written || m.passed > 0 {
		b.WriteString("  " + ui.ChineseStyle.Render("今天走到了哪里？遇到了什么？心情怎么样？写两三句话。") + "\n")
		b.WriteString(m.muted("Where did you go today, what happened, how did you feel? Two or three sentences.") + "\n")
	}
	if !m.written {
		b.WriteString("  " + m.input.View() + "\n\n")
	}
	switch {
	case m.grading:
		b.WriteString(ui.MutedStyle.Render("  The master reads your entry…") + "\n")
	case m.passed > 0:
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  Kept in the diary. Reading it by the fire lifts everyone's spirits (+%d).", camp.DiaryMorale[m.passed])) + "\n")
	case m.written:
		b.WriteString(ui.MutedStyle.Render("  Today's entry is written. Come back tomorrow for the next.") + "\n")
	case m.feedback != "":
		b.WriteString(ui.WarningStyle.Render("  Not yet: revise it and send again.") + "\n")
	}
	if m.feedback != "" {
		b.WriteString(m.muted(m.feedback))
	}
	var tail strings.Builder
	if m.note != "" {
		tail.WriteString("\n" + ui.WarningStyle.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	help := "  esc back to camp"
	if !m.written {
		help = "  enter send · ctrl+space pinyin/English · esc back to camp"
	}
	tail.WriteString("\n" + ui.HelpStyle.Render(help))
	b.WriteString(m.earlier(lipgloss.Height(b.String()) - 1 + lipgloss.Height(tail.String())))
	b.WriteString(tail.String())
	return b.String()
}

// earlier renders the last few entries, newest first, in the rows the
// window has left after used rows of the rest of the screen; an entry that
// doesn't fit whole is left off, along with the older ones.
func (m Model) earlier(used int) string {
	if len(m.entries) == 0 {
		return ""
	}
	left := -1 // no height yet: show them all
	if m.height > 0 {
		left = m.height - used - 2 // the blank row and the heading
	}
	width := 72
	if m.width > 0 {
		width = min(width, m.width-6)
	}
	var rows []string
	for i := len(m.entries) - 1; i >= max(len(m.entries)-shown, 0); i-- {
		e := m.entries[i]
		entry := []string{"  " + ui.MutedStyle.Render(fmt.Sprintf("%s · 第%d天", e.Date, e.Day))}
		for _, l := range ui.WrapDisplay(e.Text, width) {
			entry = append(entry, "    "+ui.ChineseStyle.Render(l))
		}
		if left >= 0 && len(rows)+len(entry) > left {
			break
		}
		rows = append(rows, entry...)
	}
	if len(rows) == 0 {
		return ""
	}
	return "\n" + ui.SubtitleStyle.Render("  往日 Earlier entries") + "\n" + strings.Join(rows, "\n") + "\n"
}

// muted renders English dimmed, two spaces in, wrapped to the window.
func (m Model) muted(text string) string {
	width := 76
	if m.width > 0 {
		width = min(width, m.width-4)
	}
	var b strings.Builder
	for _, l := range ui.WrapDisplay(text, width) {
		b.WriteString(ui.MutedStyle.Render("  "+l) + "\n")
	}
	return b.String()
}
