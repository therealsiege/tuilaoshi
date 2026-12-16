package journey

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/imgview"
)

// renderBestiary renders the demon catalog view (tab 7).
func (m Model) renderBestiary() string {
	var b strings.Builder

	b.WriteString(ui.TitleStyle.Render("  妖怪图鉴 Demon Bestiary"))
	b.WriteString("\n\n")

	entries := journey.Bestiary()
	if len(entries) == 0 {
		b.WriteString(ui.MutedStyle.Render("  No demons cataloged..."))
		b.WriteString(m.tabFooter())
		return b.String()
	}

	// Build a set of defeated boss names for quick lookup.
	defeated := make(map[string]bool)
	for _, boss := range m.state.Bosses {
		if boss.Defeated {
			defeated[boss.Name] = true
		}
	}

	// Clamp cursor.
	cursor := m.bestiaryCursor
	if cursor >= len(entries) {
		cursor = len(entries) - 1
	}
	if cursor < 0 {
		cursor = 0
	}

	// LEFT pane: scrollable demon name list.
	var left strings.Builder
	for i, entry := range entries {
		mark := "·"
		if defeated[entry.Name] {
			mark = ui.SuccessStyle.Render("✓")
		}

		name := fmt.Sprintf("%s %s  %s", mark, entry.Name, entry.English)
		if i == cursor { // marked ▸, which the app keeps in view in a short window
			left.WriteString(ui.SelectedStyle.Render(" ▸ " + name))
		} else {
			left.WriteString("   " + name)
		}
		left.WriteString("\n")
	}

	// RIGHT pane: detail panel for the selected demon.
	selected := entries[cursor]
	var right strings.Builder

	// Demon image: try terminal image first, fall back to ASCII art.
	rendered := imgview.RenderWithFallback(selected.ImagePath, 30, 15, selected.Art)
	if rendered != "" {
		for _, line := range strings.Split(rendered, "\n") {
			right.WriteString("  " + line + "\n")
		}
		right.WriteString("\n")
	}

	// Title / epithet
	// The detail text fits what the window leaves beside the list: the
	// list's column, the separator and two spaces in (44 at most).
	textW := 44
	if m.width > 0 {
		textW = min(textW, max(m.width-bestiaryListWidth-3-2-1, 16))
	}

	right.WriteString("  ")
	right.WriteString(ui.ChineseStyle.Render(selected.Title))
	if lipgloss.Width(selected.Title+"  "+selected.TitleEng) <= textW {
		right.WriteString("  " + ui.MutedStyle.Render(selected.TitleEng))
	} else { // the epithet under the name when they don't fit side by side
		for _, l := range ui.WrapDisplay(selected.TitleEng, textW) {
			right.WriteString("\n  " + ui.MutedStyle.Render(l))
		}
	}
	right.WriteString("\n\n")

	// Origin
	right.WriteString(ui.SubtitleStyle.Render("  Origin"))
	right.WriteString("\n")
	right.WriteString(indentLines(ui.MutedStyle.Render(ui.WrapText(selected.Origin, textW))))
	right.WriteString("\n\n")

	// Powers
	right.WriteString(ui.SubtitleStyle.Render("  Powers"))
	right.WriteString("\n")
	right.WriteString(indentLines(ui.MutedStyle.Render(ui.WrapText(selected.Powers, textW))))
	right.WriteString("\n\n")

	// Weakness
	right.WriteString(ui.SubtitleStyle.Render("  Weakness"))
	right.WriteString("\n")
	right.WriteString(indentLines(ui.MutedStyle.Render(ui.WrapText(selected.Weakness, textW))))
	right.WriteString("\n\n")

	// Chapter
	right.WriteString(ui.SubtitleStyle.Render("  Chapter"))
	right.WriteString("\n")
	right.WriteString("  " + ui.MutedStyle.Render(selected.Chapter))
	right.WriteString("\n")

	// Compose the two-pane layout side by side.
	leftLines := strings.Split(strings.TrimRight(left.String(), "\n"), "\n")
	rightLines := strings.Split(strings.TrimRight(right.String(), "\n"), "\n")

	// Fixed left column width for alignment.
	leftWidth := bestiaryListWidth

	maxLines := len(leftLines)
	if len(rightLines) > maxLines {
		maxLines = len(rightLines)
	}

	sep := ui.MutedStyle.Render(" │ ")
	for i := 0; i < maxLines; i++ {
		lc := ""
		if i < len(leftLines) {
			lc = leftLines[i]
		}
		rc := ""
		if i < len(rightLines) {
			rc = rightLines[i]
		}
		// Pad the left column to a fixed width (using rune count for CJK).
		padded := padToWidth(lc, leftWidth)
		b.WriteString(padded)
		b.WriteString(sep)
		b.WriteString(rc)
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render(ui.WrapIndent("↑↓/jk: scroll demons | tab/←→: switch tabs | esc: dashboard", m.width)))

	return b.String()
}

// renderStageWords shows how much of the current stage's vocabulary theme is
// learned, as a line ending in a newline (empty once the journey is done).
func (m Model) renderStageWords() string {
	s := m.state.Stage
	if s == nil {
		return ""
	}
	w := m.state.StageWords
	return ui.MutedStyle.Render(fmt.Sprintf("  Words: %s · %d/%d learned", s.Words.Name, w.Learned, w.Total)) + "\n"
}

// bestiaryListWidth is how wide the bestiary's list of demons is.
const bestiaryListWidth = 36

// padToWidth pads styled s with spaces to take width columns, cutting it
// with an ellipsis when it is wider: escapes take none, and a Chinese
// character two.
func padToWidth(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(width-lipgloss.Width(s), 0))
}

// indentLines puts every line of text two spaces in.
func indentLines(text string) string {
	return "  " + strings.ReplaceAll(text, "\n", "\n  ")
}
