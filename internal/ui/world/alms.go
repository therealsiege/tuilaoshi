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

// Asking for alms (化缘): a townsperson and three things to say. Choosing
// the fitting, polite request brings 斋饭 and lifts the party's spirits;
// either way, the town gives once a day. Trading swaps a material from the
// pack for 斋饭 at the store.

// openAlms meets a townsperson, unless alms were asked here today.
func (m Model) openAlms() Model {
	rng := rand.New(rand.NewSource(m.now().UnixNano()))
	a, order, note, err := town.OpenAlms(m.store, m.towns[m.town], m.now(), rng)
	if err != nil {
		m.loadErr = err
		return m
	}
	if note != "" {
		m.note = note
		return m
	}
	m.alms, m.almsOrder = a, order
	m.screen, m.answered, m.note = screenAlms, -1, ""
	return m
}

// updateAlms takes 1-3 for what to say; after answering, enter returns.
func (m Model) updateAlms(k tea.KeyMsg) Model {
	if m.answered >= 0 {
		if key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace {
			m.screen = screenTown
		}
		return m
	}
	s := k.String()
	if len(s) != 1 || s[0] < '1' || int(s[0]-'1') >= len(m.almsOrder) {
		return m
	}
	n := int(s[0] - '1')
	if err := town.AskAlms(m.store, m.towns[m.town], m.now(), m.almsOrder[n] == 0); err != nil {
		m.loadErr = err
		return m
	}
	m.answered, m.loadErr = n, nil
	return m
}

func (m Model) almsView() string {
	a := m.alms
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("化缘 Asking for alms in "+m.towns[m.town].Name) + "\n\n")
	b.WriteString(m.lines(ui.ChineseStyle, a.Text, "  ", 76))
	if m.answered >= 0 {
		b.WriteString(m.lines(ui.MutedStyle, a.English, "  ", 76))
	}
	b.WriteString("\n  " + ui.SubtitleStyle.Render("你说：") + "\n")
	for i, j := range m.almsOrder {
		line := fmt.Sprintf("  %d  %s", i+1, a.Choices[j])
		switch {
		case m.answered >= 0 && j == 0:
			line = ui.SuccessStyle.Render(line + "  ✓")
		case m.answered == i:
			line = ui.ErrorStyle.Render(line + "  ✗")
		}
		b.WriteString(line + "\n")
		if m.answered >= 0 {
			b.WriteString(m.lines(ui.MutedStyle, a.EnglishChoices[j], "     ", 76))
		}
	}
	if m.answered < 0 {
		b.WriteString("\n" + ui.HelpStyle.Render("  1-3 say it · esc back"))
		return b.String()
	}
	b.WriteString("\n")
	if m.almsOrder[m.answered] == 0 {
		b.WriteString(m.lines(ui.ChineseStyle, a.Thanks, "  ", 76))
		b.WriteString(m.lines(ui.MutedStyle, a.ThanksEnglish, "  ", 76))
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  +%d 斋饭, and the party's spirits lift.", journey.AlmsFood)) + "\n")
	} else {
		b.WriteString(ui.WarningStyle.Render("  They frown and turn away. A monk asks humbly; try again tomorrow.") + "\n")
	}
	b.WriteString("\n" + ui.HelpStyle.Render("  enter back to town"))
	return b.String()
}

// trade swaps one of the material held most for 斋饭.
func (m Model) trade() Model { return m.noted(town.Trade(m.store)) }

// withTrail loads the party's trail, changes it and saves it.
func (m *Model) withTrail(change func(*journey.Trail, []string)) {
	if err := town.WithTrail(m.store, change); err != nil {
		m.loadErr = err
	}
}

// Hear is the Chinese open in town, to read aloud: a notice, a townsperson
// met for alms (and their thanks once asked well), or the town itself.
func (m Model) Hear() string {
	t := m.towns[m.town]
	switch m.screen {
	case screenEyes:
		return m.eyesHear()
	case screenRiddle:
		return m.riddle.Riddle
	case screenHaggle:
		return m.haggle.Lines[len(m.haggle.Lines)-1].Zh
	case screenErrand:
		return m.errand.LastWords()
	case screenGate:
		if m.gateQ < len(m.gate.Questions) {
			return m.gate.Questions[m.gateQ].Ask
		}
		return m.gate.Greeting
	case screenQuest:
		return t.Quests[m.quest].Text
	case screenAlms:
		if m.answered >= 0 && m.almsOrder[m.answered] == 0 {
			return m.alms.Text + "\n" + m.alms.Thanks
		}
		return m.alms.Text
	case screenTown:
		return t.Desc
	}
	return ""
}
