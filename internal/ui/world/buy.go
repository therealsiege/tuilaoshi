package world

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// Buying in Chinese (量词, see town.Purchase): the measure word is the
// learner's to choose, and a wrong one costs a fifth more.

// purchase is a purchase being asked for, and the choice made.
type purchase struct {
	town.Purchase
	picked int  // -1 until chosen
	short  bool // the purse was short: nothing was sold
}

// openBuy asks for 斋饭 (or the party's sandals), measure word to choose.
func (m Model) openBuy(sandals bool) Model {
	members := 0
	if sandals {
		m.withTrail(func(_ *journey.Trail, ms []string) { members = len(ms) })
	}
	rng := rand.New(rand.NewSource(m.now().UnixNano()))
	m.buying, m.screen, m.note = purchase{Purchase: town.NewPurchase(sandals, members, rng), picked: -1}, screenBuy, ""
	return m
}

// updateBuy takes 1-4 for the measure word; after buying, enter returns.
func (m Model) updateBuy(k tea.KeyMsg) Model {
	p := &m.buying
	if p.picked >= 0 {
		if key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace {
			m.screen = screenTown
		}
		return m
	}
	s := k.String()
	if len(s) != 1 || s[0] < '1' || int(s[0]-'1') >= len(p.Choices) {
		return m
	}
	p.picked = int(s[0] - '1')
	note, sold, err := p.Buy(m.store, m.towns[m.town], p.Choices[p.picked])
	m = m.noted(note, err)
	if m.loadErr != nil {
		m.buying.picked = -1 // nothing was bought: ask again
	}
	m.buying.short = err == nil && !sold
	return m
}

func (m Model) buyView() string {
	p := m.buying
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("杂货铺 The store in "+m.towns[m.town].Name) + "\n\n")
	b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("The shopkeeper looks up: 要什么？ Say it with the right measure word.", m.width)) + "\n\n")
	b.WriteString("  " + ui.ChineseStyle.Render(p.Asked("___")) + "\n\n")
	for i, c := range p.Choices {
		line := fmt.Sprintf("  %d  %s", i+1, c)
		switch {
		case p.picked >= 0 && c == p.Right:
			line = ui.SuccessStyle.Render(line + "  ✓")
		case i == p.picked:
			line = ui.ErrorStyle.Render(line + "  ✗")
		}
		b.WriteString(line + "\n")
	}
	if p.picked < 0 {
		b.WriteString("\n" + ui.HelpStyle.Render("  1-4 choose · esc leave"))
		return b.String()
	}
	b.WriteString("\n")
	switch {
	case p.Choices[p.picked] != p.Right:
		zh, en := p.Laugh()
		b.WriteString("  " + ui.ChineseStyle.Render(zh) + "\n")
		b.WriteString(m.lines(ui.MutedStyle, en, "  ", 76))
	case !p.short:
		b.WriteString("  " + ui.ChineseStyle.Render("老板：好嘞！") + "\n")
	}
	if p.short {
		b.WriteString("  " + ui.ChineseStyle.Render("老板摇摇头：“钱不够啊。”") + "\n")
		b.WriteString(m.lines(ui.MutedStyle, "The shopkeeper shakes his head: that isn't enough money.", "  ", 76))
	}
	b.WriteString("\n" + ui.HelpStyle.Render("  enter back to town"))
	return b.String()
}
