package world

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// Haggling (讨价还价) at the store (see town.Haggle): ctrl+y takes the
// price on offer.

// haggling is a haggle in progress, and whether the merchant is answering.
type haggling struct {
	*town.Haggle
	waiting bool
}

type haggleMsg struct {
	of    *haggling // the haggle it answers
	reply string
	err   error
}

// openHaggle meets the merchant, asking too much.
func (m Model) openHaggle() (Model, tea.Cmd) {
	if m.talker == nil {
		m.note = "Haggling " + claude.NeedsKey + "."
		return m, nil
	}
	m.haggle, m.screen, m.note = &haggling{Haggle: town.NewHaggle(m.towns[m.town])}, screenHaggle, ""
	m.input.Reset()
	return m, m.input.Focus()
}

// updateHaggle types an argument; enter says it, ctrl+y buys at the price.
func (m Model) updateHaggle(k tea.KeyMsg) (Model, tea.Cmd) {
	h := m.haggle
	switch {
	case h.Bought:
		if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
			m.screen = screenTown
		}
		return m, nil
	case k.Type == tea.KeyCtrlY:
		return m.buyHaggled(), nil
	case h.waiting:
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		said := strings.TrimSpace(m.input.Value())
		if said == "" {
			return m, nil
		}
		system, history, err := h.Say(said)
		if err != nil {
			m.note = "The merchant folds his arms: that is his last price. ctrl+y to buy, esc to leave."
			return m, nil
		}
		h.waiting = true
		m.input.Reset()
		talker := m.talker
		return m, func() tea.Msg {
			reply, err := talker(context.Background(), system, history, said)
			return haggleMsg{h, reply, err}
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// onHaggle takes the merchant's answer.
func (m Model) onHaggle(msg haggleMsg) Model {
	h := m.haggle
	if h == nil || msg.of != h || !h.waiting {
		return m // that haggle was left, or its answer already came
	}
	h.waiting = false
	if h.Bought {
		return m // bought at the price on offer before he answered
	}
	if msg.err != nil {
		h.Unsay() // a failed call costs nothing
		m.note = "Couldn't reach Claude: " + msg.err.Error()
		return m
	}
	if err := h.Hear(msg.reply); err != nil {
		m.note = "Couldn't hear the merchant: " + err.Error()
	}
	return m
}

// buyHaggled buys the sack at the price on offer.
func (m Model) buyHaggled() Model {
	m = m.noted(m.haggle.Buy(m.store, m.now()))
	if m.haggle.Bought {
		m.input.Blur()
	}
	return m
}

func (m Model) haggleView() string {
	h := m.haggle
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("讨价还价 Haggling at the store in "+m.towns[m.town].Name) + "  " +
		ui.WarningStyle.Render(fmt.Sprintf("price now: %d 铜钱 for %d 斋饭", h.Price, town.HaggleBundle)) + "\n\n")
	for _, l := range h.Lines[max(len(h.Lines)-8, 0):] {
		who, style := "你  ", ui.UnselectedStyle.UnsetPadding()
		if l.Them {
			who, style = "商人", ui.ChineseStyle
		}
		said := m.lines(style, l.Zh, "       ", 100)
		b.WriteString("  " + ui.SubtitleStyle.Render(who) + " " + strings.TrimPrefix(said, "       "))
		if l.En != "" {
			b.WriteString(m.lines(ui.MutedStyle, l.En, "       ", 100))
		}
	}
	b.WriteString("\n")
	switch {
	case h.Bought:
		b.WriteString(ui.SuccessStyle.Render("  The merchant ties up the sack: 慢走！") + "\n\n" + ui.HelpStyle.Render("  enter back to town"))
		return b.String()
	case h.waiting:
		b.WriteString(ui.MutedStyle.Render("  The merchant strokes his beard…") + "\n\n")
	default:
		b.WriteString("  " + m.input.View() + "\n\n")
	}
	b.WriteString(ui.HelpStyle.Render(fmt.Sprintf("  bargain in Chinese · enter say it (%d left) · ctrl+y buy at %d · esc leave", town.HaggleRounds-h.Rounds, h.Price)))
	return b.String()
}
