package journey

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// tabFooter returns the shared footer for all tab views.
func (m Model) tabFooter() string {
	return "\n" + ui.Divider(40) + "\n" + ui.HelpStyle.Render("  tab/←→: switch tabs | esc: dashboard")
}

// renderTabBar renders the tab navigation bar.
func (m Model) renderTabBar() string {
	tabs := []string{"journey", "party", "bosses", "artifacts", "quests", "achievements", "lore", "bestiary"}
	var rendered []string

	for i, tab := range tabs {
		if i == m.tab {
			rendered = append(rendered, ui.ActiveTabStyle.Render(tab))
		} else {
			rendered = append(rendered, ui.TabStyle.Render(tab))
		}
	}

	// Break between tabs when the bar is wider than the window.
	var lines []string
	line := ""
	for _, r := range rendered {
		next := r
		if line != "" {
			next = line + " | " + r
		}
		if line != "" && m.width > 0 && lipgloss.Width("  "+next) > m.width {
			lines = append(lines, "  "+line)
			next = r
		}
		line = next
	}
	return strings.Join(append(lines, "  "+line), "\n")
}

// hang wraps text to the window, indent spaces in on every line, for the
// tabs' indented detail lines; a window of unknown width isn't wrapped.
func (m Model) hang(text string, indent int) string {
	pad := strings.Repeat(" ", indent)
	if m.width <= 0 {
		return pad + text
	}
	return pad + strings.Join(ui.WrapDisplay(text, max(m.width-indent-1, 16)), "\n"+pad)
}
