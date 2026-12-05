package title

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

var banner = []string{
	`        /\          /\/\                     /\`,
	`   /\  /  \   /\   /    \      ~~~~     /\  /  \  /\`,
	`  /  \/    \_/  \_/      \___ ~~~~ ___/  \/    \/  \___`,
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("\n")
	for _, l := range banner {
		b.WriteString(ui.MutedStyle.Render("  "+l) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("      西 行 · 推 老 师") + "\n")
	b.WriteString(ui.MutedStyle.Render("      TuīLǎoShī · a Mandarin journey to the West") + "\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	if !claude.KeyPresent() {
		for _, s := range []string{
			"No Claude key: reviews, flashcards, battles and the road work offline;",
			"chat, talks, duels, writing and the diary need ANTHROPIC_API_KEY in ~/.config/tuilaoshi/env.",
		} {
			b.WriteString(styleLines(ui.MutedStyle, m.wrapUnder(s, indent, indent)) + "\n")
		}
		b.WriteString("\n")
	}
	switch m.screen {
	case screenName:
		b.WriteString(ui.SubtitleStyle.Render("      Name your journey") + "\n\n")
		b.WriteString("      " + m.name.View() + "\n\n")
		b.WriteString(ui.HelpStyle.Render("      enter begin · ctrl+space pinyin/English · esc back"))
	case screenLoad:
		b.WriteString(m.loadView())
	default:
		b.WriteString(m.menuView())
	}
	return b.String()
}

func (m Model) menuView() string {
	var b strings.Builder
	for i, c := range m.menu {
		label := map[choice]string{choiceContinue: "Continue", choiceNew: "New journey", choiceLoad: "Load journey", choiceQuit: "Quit"}[c]
		detail := ""
		switch c {
		case choiceContinue:
			detail = ansi.Truncate(m.saves[0].Name, nameWidth, "…") + " · " + describe(m.saves[0], m.now())
		case choiceLoad:
			detail = fmt.Sprintf("%d saved", len(m.saves))
		case choiceNew:
			detail = "your words and reviews come with you"
		}
		line := fmt.Sprintf("%-14s", label)
		if i == m.cursor {
			line = ui.SelectedStyle.UnsetPadding().UnsetMargins().Render("▸ " + line)
		} else {
			line = "  " + line
		}
		line += "  " + styleLines(ui.MutedStyle, m.wrapUnder(detail, 0, menuDetailCol))
		b.WriteString("      " + line + "\n")
	}
	b.WriteString("\n" + ui.HelpStyle.Render("      ↑↓ choose · enter select · q quit"))
	return b.String()
}

func (m Model) loadView() string {
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render("      Saved journeys") + "\n\n")
	for i, s := range m.saves {
		line := nameCell(s.Name) + "  " + styleLines(ui.MutedStyle, m.wrapUnder(describe(s, m.now()), 0, loadDetailCol))
		if i == m.pick {
			line = ui.SelectedStyle.UnsetPadding().UnsetMargins().Render("▸ ") + line
		} else {
			line = "  " + line
		}
		b.WriteString("      " + line + "\n")
	}
	b.WriteString("\n")
	if m.confirm {
		ask := fmt.Sprintf("Press d again to delete %q. Your study progress stays.", m.saves[m.pick].Name)
		b.WriteString(styleLines(ui.WarningStyle, m.wrapUnder(ask, indent, indent)) + "\n")
	}
	b.WriteString(ui.HelpStyle.Render("      ↑↓ choose · enter load · d delete · esc back"))
	return b.String()
}

// describe summarises a save: how far it has come and when it was played.
func describe(s wiki.SaveInfo, now time.Time) string {
	return fmt.Sprintf("%d/81 tribulations · %d 铜钱 · played %s", s.Cleared, s.Coins.Tongqian, ago(s.Played, now))
}

// ago says how long ago t was, roughly.
func ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case t.IsZero():
		return "never"
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	}
	return t.Format("2 Jan")
}

// nameWidth is the columns a journey's name takes in the saved list.
const nameWidth = 24

// nameCell is a journey's name in nameWidth columns, cut with an ellipsis
// when it is wider (a Chinese character takes two), so every save is one
// line.
func nameCell(name string) string {
	name = ansi.Truncate(name, nameWidth, "…")
	return name + strings.Repeat(" ", max(nameWidth-lipgloss.Width(name), 0))
}

// Columns where the title's text starts: its left margin, and the detail
// beside a menu choice ("▸ " and a 14-column label) or a saved journey
// ("▸ " and its name).
const (
	indent        = 6
	menuDetailCol = indent + 2 + 14 + 2
	loadDetailCol = indent + 2 + nameWidth + 2
)

// wrapUnder wraps text to the window's columns right of col, the first line
// lead spaces in and the rest col spaces in, so a long line goes on under
// itself instead of running past the window (whose terminal would wrap it at
// the left edge). A window not yet sized doesn't wrap.
func (m Model) wrapUnder(text string, lead, col int) string {
	w := 0
	if m.width > 0 {
		w = max(m.width-col, 1)
	}
	return strings.Repeat(" ", lead) + strings.Join(ui.WrapDisplay(text, w), "\n"+strings.Repeat(" ", col))
}

// styleLines styles each line of text on its own: styling the block would
// pad every line to the widest, pushing a wrapped first line past the window.
func styleLines(st lipgloss.Style, text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = st.Render(l)
	}
	return strings.Join(lines, "\n")
}
