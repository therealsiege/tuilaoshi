package party

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// An idiom-chain duel (成语接龙) with a companion, by bonds.Duel's rules:
// Claude referees and plays the companion.

// IdiomMover plays the companion's side of a duel.
type IdiomMover func(ctx context.Context, companion string, chain []string, attempt string, hint bool) (claude.IdiomTurn, error)

type duel struct {
	*bonds.Duel
	waiting bool
	saveErr error // the last save that failed; esc tries it again
}

type duelMsg struct {
	of      *duel // the duel it answers
	turn    claude.IdiomTurn
	attempt string
	hint    bool
	err     error
}

// startDuel opens a duel with the selected companion. The Monkey King duels
// before joining, as he talks over his episodes.
func (m Model) startDuel() (Model, tea.Cmd) {
	if len(m.members) == 0 {
		return m, nil
	}
	b := m.members[m.cursor]
	switch {
	case m.mover == nil:
		m.note = "Idiom duels need ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env)."
		return m, nil
	case bonds.DuelRefusal(b) != "":
		m.note = bonds.DuelRefusal(b)
		return m, nil
	}
	m.duel = &duel{Duel: bonds.NewDuel(b, time.Now())}
	m.input.Reset()
	m.note = ""
	return m, tea.Batch(m.move("", false), m.input.Focus())
}

// move asks the referee for the companion's next move.
func (m *Model) move(attempt string, hint bool) tea.Cmd {
	d := m.duel
	d.waiting = true
	mover, name, chain := m.mover, d.With.Name, append([]string(nil), d.Chain...)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		turn, err := mover(ctx, name, chain, attempt, hint)
		return duelMsg{d, turn, attempt, hint, err}
	}
}

// onDuel applies the referee's answer.
func (m Model) onDuel(msg duelMsg) Model {
	d := m.duel
	if d == nil || msg.of != d {
		return m // that duel was left while the referee thought
	}
	d.waiting = false
	if msg.err != nil {
		d.Note = "Couldn't reach Claude: " + msg.err.Error()
		if len(d.Chain) == 0 {
			// The opener failed: end the duel, as a talk ends, or the
			// learner's first idiom would be taken for the opener.
			m.note, m.duel = d.Note, nil
		} else if !msg.hint && m.input.Value() == "" {
			// Give the idiom back to send again (#639).
			m.input.SetValue(msg.attempt)
		}
		return m
	}
	d.saveErr = d.Apply(m.store, msg.turn, msg.attempt, msg.hint, time.Now())
	return m
}

// updateDuel types and sends idioms; tab asks for a hint, esc ends the duel.
func (m Model) updateDuel(k tea.KeyMsg) (Model, tea.Cmd) {
	d := m.duel
	switch {
	case k.Type == tea.KeyEsc && !m.input.Composing():
		var err error
		if !d.Over || d.saveErr != nil {
			err = d.Finish(m.store, time.Now()) // saves only what isn't yet
		}
		m.duel = nil
		m = m.Refresh()
		if err != nil {
			m.note = "Could not save the duel: " + err.Error()
		}
		return m, nil
	case d.Over || d.waiting:
		return m, nil
	case k.Type == tea.KeyTab: // not ctrl+h: some terminals send it for backspace
		return m, m.move("", true)
	case k.Type == tea.KeyEnter && !m.input.Composing():
		attempt, why := bonds.Attempt(m.input.Value())
		if why != "" {
			d.Note = why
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
	wrap := func(s string) string { return ui.WrapIndent(s, m.width) }
	var b strings.Builder
	b.WriteString(m.title("成语接龙 Idiom chain with "+d.With.Name+" "+d.With.English) + "\n")
	b.WriteString(ui.MutedStyle.Render(wrap(fmt.Sprintf("lives %s · links %d/%d · answer with an idiom that starts where theirs ends",
		strings.Repeat("♥", d.Lives)+strings.Repeat("·", bonds.DuelLives-d.Lives), d.Links, bonds.DuelLinks))) + "\n\n")
	if len(d.Chain) > 1 {
		b.WriteString(ui.MutedStyle.Render("  "+m.chainLine(d.Chain[:len(d.Chain)-1])) + "\n")
	}
	if d.Last.Text != "" {
		fmt.Fprintf(&b, "  %s  %s\n%s\n\n", ui.ChineseStyle.Bold(true).Render(d.Last.Text), ui.Pinyin(d.Last.Pinyin), ui.MutedStyle.Render(wrap(d.Last.Meaning)))
	}
	if h := d.Hint; h != nil {
		r := []rune(h.Text)
		fmt.Fprintf(&b, "  %s %s  %s\n%s\n\n", ui.WarningStyle.Render("Hint:"), ui.ChineseStyle.Render(string(r[:1])+strings.Repeat("□", max(len(r)-1, 0))),
			ui.MutedStyle.Render(h.Pinyin), ui.MutedStyle.Render(wrap(h.Meaning)))
	}
	switch {
	case d.waiting:
		b.WriteString(ui.MutedStyle.Render(wrap(d.With.Name+" thinks…")) + "\n")
	case d.Over && d.Won:
		b.WriteString(ui.SuccessStyle.Render(wrap(fmt.Sprintf("You win the duel! +%d 铜钱. Every idiom met joins your reviews.", bonds.DuelWinPay))) + "\n")
	case d.Over:
		b.WriteString(ui.WarningStyle.Render(wrap("Out of lives. Every idiom met joins your reviews; try again tomorrow or now.")) + "\n")
	default:
		b.WriteString("  " + m.input.View() + "\n")
	}
	if d.Note != "" {
		b.WriteString(ui.MutedStyle.Render(wrap(d.Note)) + "\n")
	}
	if d.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent("Could not save the duel: "+d.saveErr.Error()+" (esc tries again)", m.width)) + "\n")
	}
	b.WriteString("\n" + ui.HelpStyle.Render(wrap("enter play · tab hint (no copper or bond for that idiom) · esc end")))
	return b.String()
}

// Leave closes an open duel when the screen is left another way than esc,
// or the game quits, saving what it hasn't yet, as esc does: its answers,
// the idioms it taught and a win's pay, each once.
func (m Model) Leave() Model {
	m.leftErr = nil
	if d := m.duel; d != nil {
		if !d.Over || d.saveErr != nil {
			m.leftErr = d.Finish(m.store, time.Now())
		}
		m.duel = nil
	}
	return m
}

// SaveErr is what the duel last left couldn't save, or nil.
func (m Model) SaveErr() error { return m.leftErr }

// chainLine joins the idioms played so far; when they are wider than the
// window, the earliest give way to "…", so the latest links stay in view.
func (m Model) chainLine(chain []string) string {
	line := strings.Join(chain, " → ") + " →"
	for i := 1; m.width > 0 && lipgloss.Width(line) > m.width-4 && i < len(chain); i++ {
		line = "… → " + strings.Join(chain[i:], " → ") + " →"
	}
	return line
}

// title renders a screen title, wrapped to the window.
func (m Model) title(s string) string {
	st := ui.TitleStyle.MarginBottom(0)
	if m.width > 0 && lipgloss.Width(s) > m.width {
		st = st.Width(m.width)
	}
	return st.Render(s)
}
