package festival

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("节日 Festivals") + "\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if !m.ok {
		b.WriteString(ui.MutedStyle.Render("  No festival dates ahead: the calendar in festivals.yaml needs extending.") + "\n")
		return b.String()
	}
	o := m.occ
	if !m.on {
		days := o.DaysUntil(m.now())
		m.para(&b, plain, fmt.Sprintf("Next: %s %s, %s · in %d %s", ui.ChineseStyle.Render(o.Name), o.English, o.Date.Format("2 Jan 2006"), days, plural(days, "day", "days")))
		b.WriteString("\n")
		m.para(&b, plain, o.Desc)
		b.WriteString("\n")
		var words []string
		for _, w := range o.Words {
			words = append(words, w.Chinese)
		}
		m.para(&b, ui.MutedStyle, "Its words: "+strings.Join(words, " "))
		m.para(&b, ui.MutedStyle, "When it comes, its story, two questions and a 元宝 will be here, and its words join your reviews.")
		b.WriteString("\n")
		m.help(&b, "esc back")
		return strings.TrimSuffix(b.String(), "\n")
	}
	m.para(&b, plain, ui.WarningStyle.Render("Today:")+" "+ui.ChineseStyle.Bold(true).Render(o.Name+"快乐！")+" "+o.English)
	if m.added > 0 {
		m.para(&b, ui.SuccessStyle, fmt.Sprintf("%d festival words joined your reviews.", m.added))
	}
	b.WriteString("\n")
	if m.asking >= 0 {
		b.WriteString(m.questionView())
		return b.String()
	}
	day := b.String()
	if v := m.dayView(day, true); m.height <= 0 || lipgloss.Height(v) <= m.height {
		return v
	}
	return m.dayView(day, false) // the words are in the reviews already
}

// dayView writes the festival day under head: its story, the English when
// shown, the questions, its words if words is set, the note and the help.
func (m Model) dayView(head string, words bool) string {
	o := m.occ
	var b strings.Builder
	b.WriteString(head)
	for _, line := range strings.Split(strings.TrimSpace(o.Text), "\n") {
		m.para(&b, ui.ChineseStyle, line)
	}
	if m.english {
		b.WriteString("\n")
		m.para(&b, ui.MutedStyle, strings.TrimSpace(o.TextEnglish))
	}
	b.WriteString("\n")
	m.hang(&b, ui.SubtitleStyle.Render("Questions")+"  ", ui.MutedStyle, fmt.Sprintf("%d 铜钱 each; both: +%d 铜钱 +%d 元宝", QuestionPay, FestivalPay, FestivalIngots))
	for i, q := range o.Questions {
		status := ""
		switch m.states[m.questID(i)] {
		case wiki.QuestDone:
			status = ui.SuccessStyle.Render("  ✓")
		case wiki.QuestLocked:
			status = ui.MutedStyle.Render("  tomorrow")
		}
		m.hang(&b, fmt.Sprintf("%d  ", i+1), plain, q.Question+status)
	}
	if words {
		var ws []string
		for _, w := range o.Words {
			ws = append(ws, w.Chinese+" "+ui.MutedStyle.Render(w.Pinyin))
		}
		b.WriteString("\n")
		m.para(&b, plain, ui.MutedStyle.Render("Words:")+" "+strings.Join(ws, " · "))
	}
	if m.note != "" {
		b.WriteString("\n")
		m.para(&b, m.noteStyle(), m.note)
	}
	b.WriteString("\n")
	m.help(&b, "1-2 answer a question · e English · esc back")
	return strings.TrimSuffix(b.String(), "\n")
}

func (m Model) questionView() string {
	q := m.occ.Questions[m.asking]
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(m.occ.Text), "\n") {
		m.para(&b, ui.MutedStyle, line)
	}
	b.WriteString("\n")
	m.para(&b, ui.SubtitleStyle, q.Question)
	for i, c := range m.choices {
		line, style := c, plain
		switch {
		case m.answered >= 0 && i == m.right:
			line, style = line+"  ✓", ui.SuccessStyle
		case m.answered == i:
			line, style = line+"  ✗", ui.ErrorStyle
		}
		m.hang(&b, fmt.Sprintf("%d  ", i+1), style, line)
	}
	b.WriteString("\n")
	switch {
	case m.answered < 0:
		m.help(&b, "1-4 answer · esc back")
	case m.answered == m.right:
		m.para(&b, ui.SuccessStyle, fmt.Sprintf("Right! +%d 铜钱", QuestionPay))
		m.help(&b, "enter back")
	default:
		m.para(&b, ui.WarningStyle, "Not quite. Read it again and try tomorrow.")
		m.help(&b, "enter back")
	}
	if m.note != "" {
		b.WriteString("\n")
		m.para(&b, m.noteStyle(), m.note)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// plain is the style of a line whose parts carry their own.
var plain = lipgloss.NewStyle()

// para writes text wrapped to the window, two columns in, each line in style.
func (m Model) para(b *strings.Builder, style lipgloss.Style, text string) {
	m.hang(b, "", style, text)
}

// hang writes lead, then text in style wrapped to the window, its later
// lines indented under the first.
func (m Model) hang(b *strings.Builder, lead string, style lipgloss.Style, text string) {
	indent := strings.Repeat(" ", lipgloss.Width(lead))
	w := 76
	if m.width > 0 {
		w = min(w, m.width-4)
	}
	for i, line := range ui.WrapDisplay(text, max(w-len(indent), 1)) {
		if i > 0 {
			lead = indent
		}
		b.WriteString("  " + lead + style.Render(line) + "\n")
	}
}

// help writes a help line after a blank line, as ui.HelpStyle's margin does.
func (m Model) help(b *strings.Builder, text string) {
	b.WriteString("\n")
	m.para(b, ui.HelpStyle.UnsetMarginTop(), text)
}

// noteStyle colours the note: good news, or a warning.
func (m Model) noteStyle() lipgloss.Style {
	if m.noteGood {
		return ui.SuccessStyle
	}
	return ui.WarningStyle
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
