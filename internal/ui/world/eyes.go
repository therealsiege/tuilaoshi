package world

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui/roam"
)

// 火眼金睛 Fiery Eyes (see town.Rumour): three villagers questioned in
// Chinese, one a demon in disguise. Unmasking it leads into a fight with
// one of the region's strongest soldiers, on the road.

// eyes is the state of a town's mystery on screen.
type eyes struct {
	talker town.Talker // nil without Claude
	keyed  func() bool // whether Claude has a key; nil counts as yes

	town.Rumour      // the mystery; its Town is empty when none is open
	who         int  // the villager being questioned
	asking      bool // the question box is open
	waiting     bool // a villager is answering
	call        int  // the question being answered, by number
	accusing    bool // choosing whom to accuse
	english     bool // show the English of facts and answers
}

// eyesReplyMsg is a villager's answer.
type eyesReplyMsg struct {
	call  int // the question it answers
	who   int
	reply string
	err   error
}

// openEyes follows the town's rumour: resumes the mystery under way here,
// or starts one unless today's is already settled.
func (m Model) openEyes() (Model, tea.Cmd) {
	t := m.towns[m.town]
	if m.eyes.talker == nil || (m.eyes.keyed != nil && !m.eyes.keyed()) {
		m.note = "Questioning villagers " + claude.NeedsKey + "."
		return m, nil
	}
	settled, err := m.store.MysterySettled(t.ID, m.now())
	if err != nil {
		m.loadErr = err
		return m, nil
	}
	if settled {
		m.note = "The rumour here is settled for today: come back tomorrow."
		return m, nil
	}
	m.screen, m.note = screenEyes, ""
	if m.eyes.Town == t.ID && m.eyes.Accused < 0 {
		return m, nil
	}
	r, _, err := town.OpenRumour(m.store, t, m.now(), rand.New(rand.NewSource(m.now().UnixNano())))
	if err != nil {
		m.loadErr = err
		return m, nil
	}
	m.eyes = eyes{talker: m.eyes.talker, keyed: m.eyes.keyed, Rumour: *r}
	return m, nil
}

// updateEyes handles the mystery's keys: 1-3 question a villager, a
// accuse, e the English, esc back out a step.
func (m Model) updateEyes(k tea.KeyMsg, back bool) (Model, tea.Cmd) {
	e := &m.eyes
	switch {
	case e.Accused >= 0:
		if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
			return m.leaveEyes()
		}
		return m, nil
	case e.asking:
		return m.updateAsking(k, back)
	case e.accusing:
		if back {
			e.accusing = false
			return m, nil
		}
		if n, ok := villagerKey(k, len(e.Mystery.Villagers)); ok {
			return m.accuse(n), nil
		}
		return m, nil
	case back:
		m.screen, m.note = screenTown, ""
		return m, nil
	}
	switch k.String() {
	case "e":
		e.english = !e.english
	case "a":
		e.accusing, m.note = true, ""
	default:
		if n, ok := villagerKey(k, len(e.Mystery.Villagers)); ok {
			e.who, m.note = n, ""
			if e.Asked >= journey.MysteryQuestions {
				m.note = "No questions left: time to accuse someone (a)."
				return m, nil
			}
			e.asking = true
			m.input.Reset()
			return m, m.input.Focus()
		}
	}
	return m, nil
}

// villagerKey reads 1-n as a villager's index.
func villagerKey(k tea.KeyMsg, n int) (int, bool) {
	s := k.String()
	if len(s) != 1 || s[0] < '1' || int(s[0]-'1') >= n {
		return 0, false
	}
	return int(s[0] - '1'), true
}

// updateAsking types a question; enter asks it, esc closes the box.
func (m Model) updateAsking(k tea.KeyMsg, back bool) (Model, tea.Cmd) {
	e := &m.eyes
	switch {
	case back && !m.input.Composing():
		e.asking = false
		m.input.Blur()
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		return m.ask()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// ask sends the typed question to the villager being questioned.
func (m Model) ask() (Model, tea.Cmd) {
	e := &m.eyes
	q := strings.TrimSpace(m.input.Value())
	if q == "" || e.waiting {
		return m, nil
	}
	system, history, err := e.Ask(e.who, q)
	if err != nil {
		return m, nil
	}
	e.waiting, m.note = true, ""
	m.calls++
	e.call = m.calls
	call, who, talk := e.call, e.who, e.talker
	m.input.Reset()
	return m, func() tea.Msg {
		reply, err := talk(context.Background(), system, history, q)
		return eyesReplyMsg{call, who, reply, err}
	}
}

// onEyesReply records a villager's answer; a failed call gives the
// question back.
func (m Model) onEyesReply(r eyesReplyMsg) Model {
	e := &m.eyes
	if r.call != e.call || !e.waiting {
		return m // another mystery has been opened since
	}
	e.waiting = false
	if r.err != nil {
		e.Unask(r.who)
		m.note = "Couldn't reach Claude: " + r.err.Error()
		return m
	}
	if err := e.Hear(r.who, r.reply); err != nil {
		m.note = "Couldn't hear the villager: " + err.Error()
		return m
	}
	if e.Asked >= journey.MysteryQuestions {
		e.asking = false
		m.input.Blur()
		m.note = "That was your last question: accuse someone (a)."
	}
	return m
}

// accuse names villager n the demon and settles the town's rumour today.
func (m Model) accuse(n int) Model {
	m.eyes.accusing = false
	if err := m.eyes.Accuse(m.store, n, m.now()); err != nil {
		m.loadErr = err
	}
	return m
}

// leaveEyes closes a settled mystery: into the fight with an unmasked
// demon, otherwise back to town.
func (m Model) leaveEyes() (Model, tea.Cmd) {
	foe := m.eyes.Foe
	m.eyes = eyes{talker: m.eyes.talker, keyed: m.eyes.keyed}
	m.screen = screenTown
	m = m.Refresh()
	if foe != nil {
		s := *foe
		return m, func() tea.Msg { return roam.EncounterMsg{Soldier: s} }
	}
	return m, nil
}

// eyesHear is the Chinese to read aloud: the last answer, or the rumour.
func (m Model) eyesHear() string { return m.eyes.LastWords(m.eyes.who) }

// eyesLine is the rumour's line in the town view.
func eyesLine() string {
	return fmt.Sprintf("火眼金睛 A strange rumour: one of three villagers is a demon. Question them and unmask it for %d 铜钱 (f)", journey.MysteryBounty)
}
