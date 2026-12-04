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
	// Header (3) + spacing (2) + footer (3) = 8 lines of chrome
	available := m.height - 8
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

	leftBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorMuted).
		Padding(0, 1).
		Width(28).
		Render(leftPane)

	rightBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.ColorSecondary).
		Padding(1, 2).
		Width(38).
		Render(rightPane)

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, leftBox, "  ", rightBox))
	b.WriteString("\n\n")

	// Footer
	b.WriteString(ui.Divider(40))
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render("  ↑↓ select radical | esc dashboard | ? help"))

	return b.String()
}

// renderList renders the scrollable radical list on the left.
func (m Model) renderList() string {
	var b strings.Builder

	visible := m.visibleRows()
	end := m.scrollOff + visible
	if end > len(m.groups) {
		end = len(m.groups)
	}

	for i := m.scrollOff; i < end; i++ {
		g := m.groups[i]
		label := fmt.Sprintf("%s %s", g.Radical, g.Name)
		if i == m.cursor {
			b.WriteString(ui.SelectedStyle.Render("▸ " + label))
		} else {
			b.WriteString(ui.UnselectedStyle.Render("  " + label))
		}
		b.WriteString("\n")
	}

	// Scroll indicators
	if m.scrollOff > 0 {
		b.WriteString(ui.MutedStyle.Render("  ↑ more"))
		b.WriteString("\n")
	}
	if end < len(m.groups) {
		b.WriteString(ui.MutedStyle.Render("  ↓ more"))
		b.WriteString("\n")
	}

	return b.String()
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
	b.WriteString("\n")

	return b.String()
}

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	return m
}

// Refresh reloads data (no-op for hardcoded data, kept for interface consistency).
func (m Model) Refresh() Model {
	return m
}
