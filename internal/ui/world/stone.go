package world

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// A town's stone is a secret: its inscription gives a 成语's meaning, a clue
// and the first character, and typing the whole idiom from memory opens it.
// Opened unaided it pays a silver ingot; after asking for the pinyin, copper.

// openStone shows the town's stone, unless already opened.
func (m Model) openStone() (Model, tea.Cmd) {
	t := m.towns[m.town]
	if t.Stone == nil {
		return m, nil
	}
	if slices.Contains(m.stones, t.ID) {
		m.note = "The stone already stands open: " + t.Stone.Idiom + " " + t.Stone.Pinyin
		return m, nil
	}
	m.screen, m.hinted, m.answered, m.note = screenStone, false, -1, ""
	m.input.Reset()
	return m, m.input.Focus()
}

// updateStone types the idiom; h shows the pinyin, enter tries the answer.
func (m Model) updateStone(k tea.KeyMsg) (Model, tea.Cmd) {
	t := m.towns[m.town]
	switch {
	case m.answered > 0:
		if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
			m.screen = screenTown
			return m.Refresh(), nil
		}
		return m, nil
	case k.Type == tea.KeyTab: // not ctrl+h: some terminals send it for backspace
		m.hinted = true
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		if !t.Stone.Opens(m.input.Value()) {
			m.note = "The stone stays shut. (tab shows the pinyin.)"
			return m, nil
		}
		if err := town.OpenStone(m.store, t, m.hinted); err != nil {
			m.loadErr = err // not saved: try again
			return m, nil
		}
		m.answered, m.note, m.loadErr = 1, "", nil
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

func (m Model) stoneView() string {
	t := m.towns[m.town]
	s := t.Stone
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("石碑 A stone by the road in "+t.Name) + "\n\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Moss covers most of the inscription. You can make out:", m.width)) + "\n\n")
	b.WriteString("      " + ui.ChineseStyle.Render(s.Inscription()) + "\n\n")
	b.WriteString(ui.WrapIndent(s.Meaning, m.width) + "\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent(s.Clue, m.width)) + "\n")
	if m.hinted || m.answered > 0 {
		b.WriteString("  " + ui.Pinyin(s.Pinyin) + "\n")
	}
	b.WriteString("\n  " + m.input.View() + "\n\n")
	if m.answered > 0 {
		reward := "a silver ingot (1 元宝)"
		if m.hinted {
			reward = fmt.Sprintf("%d 铜钱", town.StoneHintPay)
		}
		b.WriteString(ui.SuccessStyle.Render(ui.WrapIndent(fmt.Sprintf("%s! The stone slides open; behind it lies %s.", s.Idiom, reward), m.width)) + "\n")
		b.WriteString("\n" + ui.HelpStyle.Render("  enter back to town"))
		return b.String()
	}
	help := "type the whole idiom · enter try · tab pinyin (pays copper instead of an ingot) · esc leave"
	b.WriteString(ui.HelpStyle.Render(ui.WrapIndent(help, m.width)))
	return b.String()
}

// noted shows what a town rule said, keeping any error for the status line.
func (m Model) noted(note string, err error) Model {
	m.loadErr = err
	if note != "" {
		m.note = note
	}
	return m
}

// rest spends a night at the town's inn: the pilgrim's wounds heal, and
// the party's health, spirits and water are restored.
func (m Model) rest() Model { return m.noted(town.Rest(m.store, m.towns[m.town])) }

// offer makes a temple offering, once a day in each town: the party's
// spirits lift.
func (m Model) offer() Model { return m.noted(town.Offer(m.store, m.towns[m.town], m.now())) }
