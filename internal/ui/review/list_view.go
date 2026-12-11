package review

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// listView is the queue of due cards under above, the lines View has
// already drawn, scrolled to fit the window around the cursor.
func (m Model) listView(above string) string {
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render(fmt.Sprintf("  %d items due for review", len(m.items))))
	b.WriteString("\n\n")

	// The list gets the rows the lines above it (errors included), the
	// two "…" lines and the help leave (#837).
	help := ui.HelpStyle.Render("  ↑↓ navigate · enter start drill · esc back")
	used := lipgloss.Height(above+b.String()) - 1 + 2 + lipgloss.Height(help)
	first, last := 0, len(m.items)
	if room := m.height - used; m.height > 0 && room < len(m.items) {
		room = min(max(room, 3), len(m.items))
		first = min(max(m.cursor-room/2, 0), len(m.items)-room)
		last = first + room
	}
	if first > 0 {
		b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("    … %d above", first)) + "\n")
	}
	for i := first; i < last; i++ {
		card := m.items[i]
		line := fmt.Sprintf("  %s  %s",
			card.Chinese,
			ui.MutedStyle.Render(fmt.Sprintf("[%s]", card.Type)),
		)
		if en := card.English; en != "" {
			if m.width > 0 {
				if room := m.width - lipgloss.Width(line) - 6; room > 3 && lipgloss.Width(en) > room {
					en = ui.WrapDisplay(en, room-1)[0] + "…"
				}
			}
			line += "  " + ui.MutedStyle.Render(en)
		}
		if i == m.cursor {
			b.WriteString(ui.SelectedStyle.Render("▸ " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	if last < len(m.items) {
		b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("    … %d below", len(m.items)-last)) + "\n")
	}
	b.WriteString(help)
	return b.String()
}
