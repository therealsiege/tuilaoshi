package world

import (
	"context"
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
)

// Errands (任务对话, see town.Errand): a town offers one a day, a goal and
// a person to see, played by Claude, who checks off the goal's points as
// the learner gets them across.

// errandTalk is an errand under way, and whether the person is answering.
type errandTalk struct {
	*town.Errand
	waiting bool
}

// over reports whether the errand has ended, done or out of turns. One
// whose reward failed to save isn't over until it is paid.
func (e *errandTalk) over() bool {
	return e.Finished || (e.Turns >= journey.ErrandTurns && !e.waiting && !e.Owed())
}

type errandMsg struct {
	of    *errandTalk // the errand it answers
	reply string
	err   error
}

// openErrand starts the town's errand for today, unless it was taken.
func (m Model) openErrand() (Model, tea.Cmd) {
	if m.talker == nil {
		m.note = "Errands " + claude.NeedsKey + "."
		return m, nil
	}
	e, note, err := town.StartErrand(m.store, m.towns[m.town], m.now())
	switch {
	case err != nil:
		m.loadErr = err
		return m, nil
	case note != "":
		m.note = note
		return m, nil
	}
	m.errand = &errandTalk{Errand: e}
	m.screen, m.note = screenErrand, ""
	m.input.Reset()
	return m, m.input.Focus()
}

// updateErrand types what to say; enter says it. Once the errand is over,
// enter goes back to town; esc leaves at any time (the day's errand is
// spent).
func (m Model) updateErrand(k tea.KeyMsg, back bool) (Model, tea.Cmd) {
	e := m.errand
	switch {
	case back && !m.input.Composing():
		m.screen, m.note = screenTown, ""
		m.input.Blur()
		return m.Refresh(), nil
	case e.over():
		if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		return m, nil
	case e.waiting:
		return m, nil
	case e.Owed() && k.Type == tea.KeyEnter && !m.input.Composing():
		return m.settleErrand(), nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		said := strings.TrimSpace(m.input.Value())
		if said == "" {
			return m, nil
		}
		system, history := e.Say(said)
		e.waiting = true
		m.input.Reset()
		talker := m.talker
		return m, func() tea.Msg {
			reply, err := talker(context.Background(), system, history, said)
			return errandMsg{e, reply, err}
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// onErrand takes the person's reply and checks off the points done; when
// all are, it pays the reward once.
func (m Model) onErrand(msg errandMsg) Model {
	e := m.errand
	if e == nil || msg.of != e || !e.waiting {
		return m
	}
	e.waiting = false
	if msg.err != nil {
		e.Unsay() // a failed call costs nothing
		m.note = "Couldn't reach Claude: " + msg.err.Error()
		return m
	}
	if err := e.Hear(m.store, msg.reply, m.now()); errors.Is(err, claude.ErrNoReply) {
		m.note = "Couldn't hear them: " + err.Error()
	} else if err != nil {
		return m.errandUnpaid(err)
	}
	if e.over() {
		m.input.Blur()
	}
	return m
}

// settleErrand tries again to pay a reward that failed to save.
func (m Model) settleErrand() Model {
	if err := m.errand.Settle(m.store, m.now()); err != nil {
		return m.errandUnpaid(err)
	}
	m.loadErr, m.note = nil, ""
	if m.errand.over() {
		m.input.Blur()
	}
	return m
}

// errandUnpaid shows why the errand's reward wasn't saved; while it is
// owed, enter tries again.
func (m Model) errandUnpaid(err error) Model {
	m.loadErr = err
	if m.errand.Owed() {
		m.note = "The reward couldn't be saved: enter tries again."
	}
	return m
}
