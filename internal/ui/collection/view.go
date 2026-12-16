package collection

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	rules "github.com/therealsiege/tuilaoshi/internal/collection"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

const (
	listWidth = 40
	maxShown  = 160
)

// stacked reports whether the window is too narrow for the list and the
// set's cards side by side, so the cards go under the list.
func (m Model) stacked() bool { return m.width > 0 && m.width < listWidth+48 }

// listRows is how many sets fit in the list: the window's height less the
// header, the footer (a row kept for the note even without one) and, when
// stacked, the set's cards.
func (m Model) listRows() int {
	if m.height == 0 {
		return 20
	}
	used := lipgloss.Height(m.header()) - 1 + 1 + lipgloss.Height(m.footer())
	if m.note == "" {
		used++ // so a note doesn't push the cursor's row off
	}
	if m.stacked() {
		used += 1 + lipgloss.Height(m.detailView())
	}
	return max(m.height-used, 1)
}

func (m Model) View() string {
	var b strings.Builder
	b.WriteString(m.header())
	list, detail := m.listView(), m.detailView()
	if m.stacked() {
		b.WriteString(list + "\n\n" + detail)
	} else {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, list, "    ", detail))
	}
	b.WriteString("\n\n" + m.footer())
	return b.String()
}

// header is the title, the blurb, the tabs and any load error, each line
// ending in a newline.
func (m Model) header() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("图鉴 Collection") + "\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Every enemy beaten and every character mastered is a card. Complete a set to claim its reward.", m.width)) + "\n")
	b.WriteString(m.tabsLine() + "\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	return b.String()
}

// footer is the note, wrapped to the window, and the help line.
func (m Model) footer() string {
	var b strings.Builder
	if m.note != "" {
		style := ui.SuccessStyle
		if m.noteErr {
			style = ui.WarningStyle
		}
		b.WriteString(style.Render(ui.WrapIndent(m.note, m.width)) + "\n")
	}
	b.WriteString(ui.HelpStyle.Render(ui.WrapIndent("↑↓ choose a set · tab enemies / characters · enter claim · esc back", m.width)))
	return b.String()
}

func (m Model) tabsLine() string {
	names := []string{"妖怪 Enemies", "字 Characters"}
	for t := range names {
		total, done := len(m.book.Sets[t]), m.book.Done(tab(t))
		label := fmt.Sprintf("%s  %d/%d sets", names[t], done, total)
		if tab(t) == m.tab {
			names[t] = ui.ActiveTabStyle.Render(label)
		} else {
			names[t] = ui.MutedStyle.Render(label)
		}
	}
	return "  " + strings.Join(names, "   ")
}

// listView shows the visible sets with their progress.
func (m Model) listView() string {
	sets := m.book.Sets[m.tab]
	if len(sets) == 0 {
		return ui.MutedStyle.Render("  Nothing to collect yet.")
	}
	end := min(m.offset[m.tab]+m.listRows(), len(sets))
	rows := make([]string, 0, end-m.offset[m.tab])
	for i := m.offset[m.tab]; i < end; i++ {
		s := sets[i]
		have, complete, claimed := m.status(m.tab, s)
		mark := ui.MutedStyle.Render(fmt.Sprintf("%d/%d", have, len(s.Members)))
		switch owed := len(m.book.Owed(m.tab, s)); {
		case claimed && owed > 0:
			mark = ui.WarningStyle.Render(fmt.Sprintf("★ %d new", owed))
		case claimed:
			mark = ui.SuccessStyle.Render("✓ claimed")
		case complete:
			mark = ui.WarningStyle.Render("★ claim")
		}
		label := ansi.Truncate(s.Name, listWidth-lipgloss.Width(mark)-3, "…")
		row := label + strings.Repeat(" ", max(listWidth-2-lipgloss.Width(label)-lipgloss.Width(mark), 1)) + mark
		if i == m.cursor[m.tab] {
			rows = append(rows, ui.SelectedStyle.UnsetPadding().UnsetMargins().Render("▸ ")+row)
		} else {
			rows = append(rows, "  "+row)
		}
	}
	return lipgloss.NewStyle().MarginLeft(2).Render(strings.Join(rows, "\n"))
}

// detailView shows the selected set's cards: collected ones named, the rest hidden.
func (m Model) detailView() string {
	sets := m.book.Sets[m.tab]
	if len(sets) == 0 {
		return ""
	}
	s := sets[m.cursor[m.tab]]
	have, _, _ := m.status(m.tab, s)
	var b strings.Builder
	b.WriteString(ui.SubtitleStyle.Render(s.Name) + "\n")
	b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("%d of %d collected · reward %s", have, len(s.Members), priceText(s.Reward))) + "\n\n")
	if m.tab == tabEnemies {
		for _, name := range s.Members {
			e := journey.EnemyLookup(name)
			switch {
			case m.book.Got[m.tab][name] && e != nil:
				b.WriteString(ui.ChineseStyle.Render(name) + "  " + e.English + "\n")
			default:
				b.WriteString(ui.MutedStyle.Render("？？？  not yet met in battle") + "\n")
			}
		}
		return lipgloss.NewStyle().Width(44).Render(b.String())
	}
	var chars []string
	for i, ch := range s.Members {
		if i == maxShown {
			chars = append(chars, ui.MutedStyle.Render(fmt.Sprintf("…and %d more", len(s.Members)-maxShown)))
			break
		}
		if m.book.Got[m.tab][ch] {
			chars = append(chars, ui.ChineseStyle.Render(ch))
		} else {
			chars = append(chars, ui.MutedStyle.Render(ch))
		}
	}
	b.WriteString(strings.Join(chars, " ") + "\n\n")
	b.WriteString(ui.MutedStyle.Render("Bright characters are mastered; review the dim ones to complete the family."))
	return lipgloss.NewStyle().Width(44).Render(b.String())
}

func priceText(p journey.Price) string { return rules.PriceText(p) }
