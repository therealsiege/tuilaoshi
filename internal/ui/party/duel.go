package party

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// An idiom-chain duel (成语接龙) with a companion; the rules are camp's
// (internal/camp/duel.go), shared with the phone's sparring.

// IdiomMover plays the companion's side of a duel.
type IdiomMover func(ctx context.Context, companion string, chain []string, attempt string, hint bool) (claude.IdiomTurn, error)

type duel struct {
	*camp.Duel
	with    member
	waiting bool
}

type duelMsg struct {
	turn    claude.IdiomTurn
	attempt string
	hint    bool
	err     error
}

// startDuel opens a duel with the selected companion.
func (m Model) startDuel() (Model, tea.Cmd) {
	if len(m.members) == 0 {
		return m, nil
	}
	b := m.members[m.cursor]
	if m.mover == nil {
		m.note = "Idiom duels need ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)."
		return m, nil
	}
	if err := camp.CanDuel(b.Name, b.Unlocked); err != nil {
		m.note = err.Error()
		return m, nil
	}
	m.duel = &duel{Duel: camp.NewDuel(b.Name, time.Now()), with: b}
	m.input.Reset()
	m.note = ""
	return m, tea.Batch(m.move("", false), m.input.Focus())
}

// move asks the referee for the companion's next move.
func (m *Model) move(attempt string, hint bool) tea.Cmd {
	d := m.duel
	d.waiting = true
	mover, name, chain := m.mover, d.With, append([]string(nil), d.Chain...)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		turn, err := mover(ctx, name, chain, attempt, hint)
		return duelMsg{turn, attempt, hint, err}
	}
}

// onDuel applies the referee's answer.
func (m Model) onDuel(msg duelMsg) Model {
	d := m.duel
	if d == nil {
		return m
	}
	d.waiting = false
	if msg.err != nil {
		d.Failed(msg.err)
		return m
	}
	if err := d.Apply(m.store, msg.turn, msg.attempt, msg.hint, time.Now()); err != nil {
		m.loadErr = err
	}
	return m
}

// updateDuel types and sends idioms; h asks for a hint, esc ends the duel.
func (m Model) updateDuel(k tea.KeyMsg) (Model, tea.Cmd) {
	d := m.duel
	switch {
	case k.Type == tea.KeyEsc && !m.input.Composing():
		if !d.Over {
			if err := d.Finish(m.store, time.Now()); err != nil {
				m.loadErr = err
			}
		}
		m.duel = nil
		return m.Refresh(), nil
	case d.Over || d.waiting:
		return m, nil
	case k.Type == tea.KeyCtrlH:
		return m, m.move("", true)
	case k.Type == tea.KeyEnter && !m.input.Composing():
		attempt, ok := camp.DuelAttempt(m.input.Value())
		if !ok {
			d.Note = camp.DuelFourNote
			return m, nil
		}
		m.input.Reset()
		return m, m.move(attempt, false)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

func (m Model) duelView() string {
	d := m.duel
	var b strings.Builder
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render("成语接龙 Idiom chain with "+d.with.Name+" "+d.with.English) + "\n")
	b.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  lives %s · links %d/%d · answer with an idiom that starts where theirs ends",
		strings.Repeat("♥", d.Lives)+strings.Repeat("·", camp.DuelLives-d.Lives), d.Links, camp.DuelLinks)) + "\n\n")
	if len(d.Chain) > 1 {
		b.WriteString(ui.MutedStyle.Render("  "+strings.Join(d.Chain[:len(d.Chain)-1], " → ")+" →") + "\n")
	}
	if d.Last.Text != "" {
		fmt.Fprintf(&b, "  %s  %s\n  %s\n\n", ui.ChineseStyle.Bold(true).Render(d.Last.Text), ui.Pinyin(d.Last.Pinyin), ui.MutedStyle.Render(d.Last.Meaning))
	}
	if h := d.Hint; h != nil {
		r := []rune(h.Text)
		fmt.Fprintf(&b, "  %s %s  %s\n\n", ui.WarningStyle.Render("Hint:"), ui.ChineseStyle.Render(string(r[:1])+strings.Repeat("□", max(len(r)-1, 0))), ui.MutedStyle.Render(h.Pinyin+" · "+h.Meaning))
	}
	switch {
	case d.waiting:
		b.WriteString(ui.MutedStyle.Render("  "+d.with.Name+" thinks…") + "\n")
	case d.Over && d.Won:
		b.WriteString(ui.SuccessStyle.Render(fmt.Sprintf("  You win the duel! +%d 铜钱. Every idiom met joins your reviews.", camp.DuelWinPay)) + "\n")
	case d.Over:
		b.WriteString(ui.WarningStyle.Render("  Out of lives. Every idiom met joins your reviews; try again tomorrow or now.") + "\n")
	default:
		b.WriteString("  " + m.input.View() + "\n")
	}
	if d.Note != "" {
		b.WriteString(ui.MutedStyle.Render("  "+ui.WrapText(d.Note, 72)) + "\n")
	}
	b.WriteString("\n" + ui.HelpStyle.Render("  enter play · ctrl+h hint (no bond for that idiom) · esc end"))
	return b.String()
}
