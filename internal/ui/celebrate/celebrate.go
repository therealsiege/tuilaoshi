package celebrate

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/therealsiege/tuilaoshi/internal/milestone"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/imgview"
)

// Event types for celebrations: the milestones' (internal/milestone), and
// the Mac's own.
const (
	RankUp       = milestone.RankUp
	BossDefeated = milestone.BossDefeated
	StreakMile   = milestone.StreakMile
	LevelUp      = milestone.LevelUp
	Achievement  = "achievement"
	CompanionNew = "companion"
)

// boxWidth is the inner width of celebration boxes (between the border chars).
const boxWidth = 40

// Celebration holds the data for a celebration display.
type Celebration struct {
	Event     string
	Title     string
	Chinese   string
	Desc      string
	Art       string   // pre-composed ASCII art lines (no border)
	ImagePath string   // optional path to a celebration image
	Lines     []string // what the event brought, one per line, under the description
}

// From draws a milestone's moment: its words, with the event's art.
func From(m milestone.Moment) Celebration {
	c := Celebration{Event: m.Event, Title: m.Title, Chinese: m.Chinese, Desc: m.Desc, Lines: m.Lines}
	switch m.Event {
	case LevelUp:
		c.Art = strings.Join([]string{
			"          ^",
			"         ^^^",
			"        ^^^^^",
		}, "\n")
	case RankUp:
		c.Art = strings.Join([]string{
			"            /\\",
			"           /  \\",
			"          / ** \\",
			"         /      \\",
			"        /________\\",
		}, "\n")
		c.ImagePath = "assets/images/celebrations/rank_up.png"
	case BossDefeated:
		c.Art = strings.Join([]string{
			"            X",
			"           / \\",
			"          /   \\",
		}, "\n")
		c.ImagePath = "assets/images/celebrations/boss_defeat.png"
	case StreakMile:
		c.Art = streakArt(m.Days)
		c.ImagePath = "assets/images/celebrations/streak.png"
	}
	return c
}

// LevelUpCelebration announces a new level and what it brought.
func LevelUpCelebration(level int, brought []string) Celebration {
	return From(milestone.Level(level, brought))
}

// RankUpCelebration creates a rank-up celebration.
func RankUpCelebration(rankName, rankEnglish string) Celebration {
	return From(milestone.Rank(rankName, rankEnglish))
}

// BossDefeatCelebration creates a boss defeat celebration.
func BossDefeatCelebration(bossName, bossEnglish string) Celebration {
	return From(milestone.Boss(bossName, bossEnglish))
}

// StreakCelebration creates a streak milestone celebration.
func StreakCelebration(days int) Celebration { return From(milestone.Streak(days)) }

// streakArt is a fire that grows with the streak.
func streakArt(days int) string {
	switch {
	case days >= 100:
		return strings.Join([]string{
			"        ( ( (",
			"         ) ) )",
			"        ( ( (",
			"      .------.",
			"      |      |",
			"      '------'",
		}, "\n")
	case days >= 30:
		return strings.Join([]string{
			"         ) ) )",
			"        ( ( (",
			"      .------.",
			"      |      |",
			"      '------'",
		}, "\n")
	case days >= 7:
		return strings.Join([]string{
			"        ( ( (",
			"      .------.",
			"      |      |",
			"      '------'",
		}, "\n")
	default:
		return strings.Join([]string{
			"         ( (",
			"      .----.",
			"      |    |",
			"      '----'",
		}, "\n")
	}
}

// CompanionCelebration creates a new companion celebration.
func CompanionCelebration(name, english string) Celebration {
	art := strings.Join([]string{
		"            O",
		"           /|\\",
		"           / \\",
	}, "\n")

	return Celebration{
		Event:     CompanionNew,
		Title:     "NEW COMPANION",
		Chinese:   name,
		Desc:      name + " * " + english,
		Art:       art,
		ImagePath: fmt.Sprintf("assets/images/celebrations/companion_%s.png", name),
	}
}

// AchievementCelebration creates a generic achievement celebration.
func AchievementCelebration(title, chinese, desc string) Celebration {
	art := strings.Join([]string{
		"         .---.",
		"         | * |",
		"        /_____\\",
		"        |     |",
		"        '-----'",
	}, "\n")

	return Celebration{
		Event:     Achievement,
		Title:     title,
		Chinese:   chinese,
		Desc:      desc,
		Art:       art,
		ImagePath: "assets/images/celebrations/achievement.png",
	}
}

// Render formats a celebration for terminal display with lipgloss colors.
func (c Celebration) Render() string {
	var b strings.Builder

	// Select styles based on event type.
	titleStyle := ui.SubtitleStyle
	accentStyle := ui.SuccessStyle
	borderStyle := ui.MutedStyle

	switch c.Event {
	case BossDefeated:
		accentStyle = ui.WarningStyle
		titleStyle = ui.WarningStyle.Bold(true)
	case RankUp, LevelUp:
		accentStyle = ui.SuccessStyle
		titleStyle = ui.SuccessStyle.Bold(true)
	case StreakMile:
		accentStyle = ui.SubtitleStyle
		titleStyle = ui.SubtitleStyle.Bold(true)
	case CompanionNew:
		accentStyle = ui.ChineseStyle
		titleStyle = ui.ChineseStyle.Bold(true)
	case Achievement:
		accentStyle = ui.SuccessStyle
		titleStyle = ui.SuccessStyle.Bold(true)
	}

	// Build the decorative header symbol per event.
	var headerDecor string
	switch c.Event {
	case RankUp:
		headerDecor = "**"
	case BossDefeated:
		headerDecor = "X"
	case StreakMile:
		headerDecor = "~"
	case CompanionNew:
		headerDecor = "*"
	default:
		headerDecor = "*"
	}

	// Top border.
	top := borderStyle.Render("    " + "\u2554" + strings.Repeat("\u2550", boxWidth) + "\u2557")
	b.WriteString(top)
	b.WriteString("\n")

	// Title line.
	titleText := fmt.Sprintf(" %s %s %s ", headerDecor, c.Title, headerDecor)
	titleRendered := titleStyle.Render(titleText)
	b.WriteString(boxLine(borderStyle, titleRendered, boxWidth))
	b.WriteString("\n")

	// Empty line.
	b.WriteString(boxLine(borderStyle, "", boxWidth))
	b.WriteString("\n")

	// Art lines — use terminal image if available, fall back to ASCII art.
	artContent := imgview.RenderWithFallback(c.ImagePath, 30, 12, c.Art)
	for _, line := range strings.Split(artContent, "\n") {
		if line == "" {
			continue
		}
		artRendered := accentStyle.Render(line)
		b.WriteString(boxLine(borderStyle, artRendered, boxWidth))
		b.WriteString("\n")
	}

	// Empty line after art.
	b.WriteString(boxLine(borderStyle, "", boxWidth))
	b.WriteString("\n")

	// Chinese text line.
	chineseRendered := ui.ChineseStyle.Render("    " + c.Chinese)
	b.WriteString(boxLine(borderStyle, chineseRendered, boxWidth))
	b.WriteString("\n")

	// Description line.
	descRendered := accentStyle.Render("    " + c.Desc)
	b.WriteString(boxLine(borderStyle, descRendered, boxWidth))
	b.WriteString("\n")
	for _, line := range c.Lines {
		b.WriteString(boxLine(borderStyle, ui.MutedStyle.Render("    "+line), boxWidth))
		b.WriteString("\n")
	}

	// Bottom border.
	bot := borderStyle.Render("    " + "\u255A" + strings.Repeat("\u2550", boxWidth) + "\u255D")
	b.WriteString(bot)
	b.WriteString("\n")

	return b.String()
}

// boxLine renders a single line inside the celebration box.
// content is already styled; rawWidth is the inner width between borders.
func boxLine(borderStyle lipgloss.Style, content string, rawWidth int) string {
	left := borderStyle.Render("    \u2551")
	right := borderStyle.Render("\u2551")

	if content == "" {
		return left + strings.Repeat(" ", rawWidth) + right
	}

	// Pad to rawWidth using the visible (unstyled) length of content.
	vis := visibleLen(content)
	pad := rawWidth - vis
	if pad < 0 {
		pad = 0
	}
	return left + content + strings.Repeat(" ", pad) + right
}

// visibleLen estimates the visible character count of a styled string by
// stripping ANSI escape sequences. Counts each rune as 1 for simplicity;
// good enough for box alignment with ASCII art.
func visibleLen(s string) int {
	inEsc := false
	n := 0
	for _, r := range s {
		if r == '\033' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		n++
	}
	return n
}
