package party

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

const listWidth = 34

func (m Model) View() string {
	switch {
	case m.duel != nil:
		return m.duelView()
	case m.talk != nil:
		return m.talkView()
	case m.reading:
		return m.sceneView()
	}
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("师徒 Party & Bonds") + "\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Bonds grow by talking in Chinese (t) and when a companion's assist helps you win with fresh words.", m.width)) + "\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	list, detail := m.listView(), m.detailView()
	if m.width == 0 || m.width >= listWidth+50 {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, list, "    ", detail))
	} else {
		b.WriteString(list + "\n\n" + detail)
	}
	b.WriteString("\n\n")
	if m.note != "" {
		b.WriteString(ui.WarningStyle.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	b.WriteString(ui.HelpStyle.Render(ui.WrapIndent("↑↓ companion · t talk in Chinese · i idiom-chain duel · 1-4 read a bond scene · esc back", m.width)))
	return b.String()
}

func (m Model) listView() string {
	rows := make([]string, 0, len(m.members))
	for i, b := range m.members {
		status := ui.MutedStyle.Render(fmt.Sprintf("joins at %d", b.Stage))
		if b.Unlocked {
			status = ui.ChineseStyle.Render(journey.BondRanks[b.Rank()].Name)
		}
		label := b.Name + " " + b.English
		row := label + strings.Repeat(" ", max(listWidth-2-lipgloss.Width(label)-lipgloss.Width(status), 1)) + status
		if i == m.cursor {
			rows = append(rows, ui.SelectedStyle.UnsetPadding().UnsetMargins().Render("▸ ")+row)
		} else {
			rows = append(rows, "  "+row)
		}
	}
	return lipgloss.NewStyle().MarginLeft(2).Render(strings.Join(rows, "\n"))
}

// detailView shows the selected bond: rank, progress, assist and scenes.
func (m Model) detailView() string {
	if len(m.members) == 0 {
		return ""
	}
	b := m.members[m.cursor]
	r := b.Rank()
	var s strings.Builder
	s.WriteString(ui.SubtitleStyle.Render(b.Name+"  "+b.English) + "\n")
	s.WriteString(ui.MutedStyle.Render(b.Ability+": "+b.AbilityDesc) + "\n\n")
	rank := journey.BondRanks[r]
	fmt.Fprintf(&s, "Bond %s %s · %d points", ui.ChineseStyle.Render(rank.Name), rank.English, b.Points)
	if r+1 < len(journey.BondRanks) {
		next := journey.BondRanks[r+1]
		s.WriteString(ui.MutedStyle.Render(fmt.Sprintf(" · %d more to %s", next.Points-b.Points, next.Name)))
	}
	s.WriteString("\n")
	upgrade := journey.BondRanks[journey.BondUpgradeRank]
	if r >= journey.BondUpgradeRank {
		s.WriteString(ui.SuccessStyle.Render("Upgraded assist: "+b.Bond.UpgradeDesc) + "\n\n")
	} else {
		s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("At %s: %s", upgrade.Name, b.Bond.UpgradeDesc)) + "\n\n")
	}
	for i, sc := range b.Bond.Scenes {
		line := fmt.Sprintf("%d  %s %s", i+1, sc.Title, sc.EnglishTitle)
		if r >= i+1 && b.Unlocked {
			s.WriteString(line + "\n")
		} else {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("%d  ？？？  opens at %s", i+1, journey.BondRanks[i+1].Name)) + "\n")
		}
	}
	w := 48
	if m.width > 0 {
		w = min(w, m.width-2) // stacked under the list in a narrow window
	}
	return lipgloss.NewStyle().Width(w).Render(s.String())
}

// sceneView shows the scene, wrapped to the window, with the translation
// under it when asked for; the scene gives up the rows the translation takes.
func (m Model) sceneView() string {
	english := ""
	if m.showEnglish {
		english = ui.MutedStyle.Render(ui.WrapIndent(strings.TrimSpace(m.sceneOf.English), m.width)) + "\n"
	}
	scene := m.scene
	if m.height > 0 && english != "" {
		scene = scene.SetSize(m.width, max(m.height-lipgloss.Height(english)-1, 8))
	}
	help := ui.WrapIndent("←→ word · ↑↓ line · e translation · esc close", m.width)
	if english == "" {
		return scene.TextView(help)
	}
	return scene.TextView("") + "\n" + english + "\n" + ui.HelpStyle.Render(help)
}
