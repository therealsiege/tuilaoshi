package radicals

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/therealsiege/tuilaoshi/internal/radical"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// RadicalGroup holds a radical and its family of example characters.
type RadicalGroup = radical.Group

// Model is the radical decomposition view model.
type Model struct {
	keys      ui.GlobalKeys
	groups    []RadicalGroup
	cursor    int
	scrollOff int // scroll offset for the list
	width     int
	height    int
}

// New creates a new radicals view model.
func New() Model {
	return Model{
		keys:   ui.DefaultGlobalKeys(),
		groups: radical.Groups(),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.scrollOff {
					m.scrollOff = m.cursor
				}
			}
			return m, nil
		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.groups)-1 {
				m.cursor++
				visible := m.visibleRows()
				if m.cursor >= m.scrollOff+visible {
					m.scrollOff = m.cursor - visible + 1
				}
			}
			return m, nil
		case key.Matches(msg, m.keys.Back):
			return m, ui.SwitchTo(ui.ViewDashboard)
		}
	}
	return m, nil
}

// visibleRows returns how many list rows fit in the available height.
func (m Model) visibleRows() int {
	// Header (3), the blank lines around the boxes (2), the list box's
	// borders (2), the footer (divider, a blank line, help: 3), and room for
	// both "more" markers (2).
	available := m.height - 12
	if available < 5 {
		available = 5
	}
	return available
}

func (m Model) View() string {
	var b strings.Builder

	// Header
	b.WriteString(ui.Header("部首 Radical Families"))
	b.WriteString("\n\n")

	// Two-pane layout: list on the left, detail on the right
	leftPane := m.renderList()
	rightPane := m.renderDetail()
	listW, detailW := m.paneWidths()

	leftBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorMuted).
		Padding(0, 1).
		Width(listW).
		Render(leftPane)

	rightBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorSecondary).
		Padding(1, 2).
		Width(detailW).
		Render(rightPane)

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, leftBox, "  ", rightBox))
	b.WriteString("\n\n")

	// Footer
	b.WriteString(ui.Divider(40))
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render("  ↑↓ select radical | esc dashboard | ? help"))

	return b.String()
}

// paneWidths gives the list and detail boxes their widths inside their
// borders: 28 and 38 when the window has room (72 columns with borders and
// the gap), else the detail shrinks first, then the list, so both fit.
func (m Model) paneWidths() (list, detail int) {
	const chrome = 2 + 2 + 2 // each box's two borders, and the gap
	list, detail = 28, 38
	if m.width <= 0 {
		return list, detail
	}
	detail = min(max(m.width-chrome-list, 24), detail) // 24: five examples beside its padding
	list = min(max(m.width-chrome-detail, 16), list)
	return list, detail
}

// renderList renders the scrollable radical list on the left.
func (m Model) renderList() string {
	visible := m.visibleRows()
	end := min(m.scrollOff+visible, len(m.groups))

	rows := make([]string, 0, end-m.scrollOff+2)
	for i := m.scrollOff; i < end; i++ {
		g := m.groups[i]
		label := fmt.Sprintf("%s %s", g.Radical, g.Name)
		if i == m.cursor {
			rows = append(rows, ui.SelectedStyle.Render("▸ "+label))
		} else {
			rows = append(rows, ui.UnselectedStyle.Render("  "+label))
		}
	}

	// Scroll indicators
	if m.scrollOff > 0 {
		rows = append(rows, ui.MutedStyle.Render("  ↑ more"))
	}
	if end < len(m.groups) {
		rows = append(rows, ui.MutedStyle.Render("  ↓ more"))
	}

	return strings.Join(rows, "\n")
}

// renderDetail renders the detail panel for the selected radical.
func (m Model) renderDetail() string {
	if m.cursor < 0 || m.cursor >= len(m.groups) {
		return ui.MutedStyle.Render("No radical selected")
	}

	g := m.groups[m.cursor]
	var b strings.Builder

	// Radical character, large and prominent
	b.WriteString(ui.ChineseStyle.Render(g.Radical))
	b.WriteString("\n\n")

	// Name and Chinese name
	b.WriteString(ui.SubtitleStyle.Render(g.Name))
	b.WriteString("  ")
	b.WriteString(ui.MutedStyle.Render(g.Chinese))
	b.WriteString("\n\n")

	// Stroke count
	b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("Strokes: %d", g.Strokes)))
	b.WriteString("\n\n")

	// Example characters
	b.WriteString(ui.SubtitleStyle.Render("Examples"))
	b.WriteString("\n")
	for _, ch := range g.Examples {
		b.WriteString("  ")
		b.WriteString(ui.ChineseStyle.Render(ch))
	}

	return b.String()
}

// SetSize updates the terminal dimensions, keeping the selected radical in
// the list.
func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	visible := m.visibleRows()
	if m.cursor >= m.scrollOff+visible {
		m.scrollOff = m.cursor - visible + 1
	}
	m.scrollOff = max(0, min(m.scrollOff, len(m.groups)-visible)) // a taller window fills from the top
	return m
}

// Refresh reloads data (no-op for hardcoded data, kept for interface consistency).
func (m Model) Refresh() Model {
	return m
}
