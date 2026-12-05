package rpg

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// timerMsg ticks a burning enemy's answer timer for question seq.
type timerMsg struct{ seq int }

func timerTick(seq int) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return timerMsg{seq} })
}

// applyAbilities puts the enemy's and the joined party's abilities in play.
func (m *Model) applyAbilities(cleared map[int]string) {
	if m.battle == nil {
		return
	}
	radical := ""
	if m.spirit != nil {
		radical = m.spirit.Radical
	}
	var err error
	m.abilities, err = fight.Abilities(m.store, m.battle, cleared, m.difficulty, m.accuracy, radical)
	if err != nil {
		m.loadErr = err
	}
}

func (m Model) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// askQuestion readies the current question and, against a burning enemy,
// starts its answer timer.
func (m Model) askQuestion() (Model, tea.Cmd) {
	m, cmd := m.prepareQuestion()
	limit := m.battle.Effects.TimeLimit
	if limit == 0 || m.battle.Question == nil {
		return m, cmd
	}
	m.qseq++
	m.deadline = m.clock().Add(limit)
	return m, tea.Batch(cmd, timerTick(m.qseq))
}

// onTimer counts down; when time runs out the question is answered wrong.
func (m Model) onTimer(msg timerMsg) (Model, tea.Cmd) {
	if msg.seq != m.qseq || m.state != stateFighting {
		return m, nil
	}
	if m.clock().Before(m.deadline) {
		return m, timerTick(msg.seq)
	}
	q := m.battle.Question
	dmg := m.battle.TimeOut()
	return m.afterAnswer(q, "(time ran out)", false, dmg)
}

// secondsLeft is the time left on a timed question, for display.
func (m Model) secondsLeft() int {
	return max(0, int(m.deadline.Sub(m.clock()).Round(time.Second)/time.Second))
}

// reveal uses Wukong's fiery eyes to strike out wrong answers.
func (m Model) reveal() Model {
	if m.battle.Reveal() {
		m.log = appendLog(m.log, logEntry{text: "孙悟空's fiery eyes see through two lies!", style: ui.SuccessStyle})
	}
	return m
}

// renderAbilities lists the abilities in play for the intro.
func (m Model) renderAbilities() string {
	out := ""
	for _, a := range m.abilities {
		w := []string{a} // a window of unknown width isn't wrapped
		if m.width > 0 {
			w = ui.WrapDisplay(a, min(72, max(m.width-5, 16)))
		}
		out += ui.MutedStyle.Render("  · "+strings.Join(w, "\n    ")) + "\n"
	}
	if out != "" {
		out += "\n"
	}
	return out
}

// renderTimer shows the countdown against a burning enemy.
func (m Model) renderTimer() string {
	if m.battle.Effects.TimeLimit == 0 || m.state != stateFighting {
		return ""
	}
	return ui.WarningStyle.Render(fmt.Sprintf("  ⏳ %ds", m.secondsLeft())) + "\n"
}
