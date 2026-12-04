package journey

import (
	"fmt"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// renderAchievements renders the achievements view (tab 5).
func (m Model) renderAchievements() string {
	var b strings.Builder

	b.WriteString(ui.SubtitleStyle.Render("  成就 Achievements"))
	b.WriteString("\n\n")

	achievements := m.achievements
	earned := journey.EarnedCount(achievements)
	total := len(achievements)

	// Summary line
	fmt.Fprintf(&b, "  %d / %d earned", earned, total)
	b.WriteString("\n\n")

	// Group by category and render each group
	categories := []struct {
		key   string
		label string
	}{
		{"literacy", "Literacy"},
		{"dedication", "Dedication"},
		{"mastery", "Mastery"},
		{"journey", "Journey"},
	}

	for _, cat := range categories {
		var group []journey.Achievement
		for _, a := range achievements {
			if a.Category == cat.key {
				group = append(group, a)
			}
		}
		if len(group) == 0 {
			continue
		}

		catEarned := 0
		for _, a := range group {
			if a.Earned {
				catEarned++
			}
		}
		header := fmt.Sprintf("  -- %s (%d/%d) --", cat.label, catEarned, len(group))
		b.WriteString(ui.SubtitleStyle.Render(header))
		b.WriteString("\n\n")

		for _, a := range group {
			b.WriteString("  ")
			if a.Earned {
				b.WriteString(ui.SuccessStyle.Render("✓ "))
				b.WriteString(ui.ChineseStyle.Render(a.Chinese))
				b.WriteString(" · " + a.Name)
				b.WriteString("\n")
				b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("     %s", a.Desc)))
			} else if a.Hidden {
				b.WriteString(ui.MutedStyle.Render("? "))
				b.WriteString(ui.MutedStyle.Render("??? — ???"))
			} else {
				b.WriteString(ui.MutedStyle.Render("· "))
				b.WriteString(ui.MutedStyle.Render(a.Chinese + " · " + a.Name))
				b.WriteString("\n")
				b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("     %s", a.Desc)))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Hidden achievements remaining count
	hiddenRemaining := journey.HiddenUnearnedCount(achievements)
	if hiddenRemaining > 0 {
		b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  %d hidden achievements remaining", hiddenRemaining)))
		b.WriteString("\n\n")
	}

	b.WriteString(m.tabFooter())

	return b.String()
}
