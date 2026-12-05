package world

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// Lantern riddles (灯谜): a town hangs one character riddle a day, three at
// the Lantern Festival (元宵节), when they pay double. Type the character;
// after three wrong guesses the answer is shown and the riddle is done. The
// misses are saved, so leaving the riddle and coming back gives no new tries.

// feast reports whether today is the Lantern Festival.
func (m Model) feast() bool { return town.Feast(m.now()) }

// openRiddle shows the town's next riddle today, if any is left.
func (m Model) openRiddle() (Model, tea.Cmd) {
	r, note, err := town.NextRiddle(m.store, m.towns[m.town], m.now())
	if err != nil {
		m.loadErr = err
		return m, nil
	}
	if note != "" {
		m.note = note
		return m, nil
	}
	misses, err := m.store.RiddleMisses(m.towns[m.town].ID, m.now())
	if err != nil {
		m.loadErr = err
		return m, nil
	}
	m.riddle = r
	m.screen, m.tries, m.answered, m.note = screenRiddle, misses, -1, ""
	m.input.Reset()
	if m.tries >= journey.RiddleTries { // its last miss was saved, its end wasn't
		return m.finishRiddle(0), nil
	}
	if left := journey.RiddleTries - m.tries; m.tries > 0 {
		m.note = fmt.Sprintf("Back at the lantern: %d more %s.", left, plural(left, "try", "tries"))
	}
	return m, m.input.Focus()
}

// updateRiddle types a guess; enter tries it.
func (m Model) updateRiddle(k tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case m.answered >= 0:
		if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
			m.screen = screenTown
		}
		return m, nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		guess := m.input.Value()
		if strings.TrimSpace(guess) == "" {
			return m, nil
		}
		if m.riddle.Solves(guess) {
			return m.finishRiddle(1), nil
		}
		misses, err := m.store.MissRiddle(m.towns[m.town].ID, m.now())
		if err != nil {
			m.loadErr = err // not counted: guess again
			return m, nil
		}
		m.tries, m.loadErr = misses, nil
		if m.tries >= journey.RiddleTries {
			return m.finishRiddle(0), nil
		}
		m.note = fmt.Sprintf("Not %s. %d more %s.", strings.TrimSpace(guess), journey.RiddleTries-m.tries, plural(journey.RiddleTries-m.tries, "try", "tries"))
		m.input.Reset()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// finishRiddle ends the riddle: solved (1) pays, given up (0) doesn't.
func (m Model) finishRiddle(solved int) Model {
	ok, err := town.FinishRiddle(m.store, m.towns[m.town], m.now(), solved > 0)
	if err != nil {
		m.loadErr = err // not saved: guess again
		return m
	}
	if !ok {
		solved = 0 // out of tries: it ends unpaid
	}
	m.answered, m.note, m.loadErr = solved, "", nil
	m.input.Blur()
	return m
}

func (m Model) riddleView() string {
	r := m.riddle
	var b strings.Builder
	title := "灯谜 A lantern riddle in " + m.towns[m.town].Name
	if m.feast() {
		title = "元宵灯会 The Lantern Festival fair in " + m.towns[m.town].Name
	}
	b.WriteString(ui.TitleStyle.MarginBottom(0).Render(title) + "\n\n")
	b.WriteString(m.lines(ui.MutedStyle, "A paper lantern sways, a riddle on it. 猜一个字: guess the character.", "  ", 76) + "\n")
	b.WriteString("      " + ui.ChineseStyle.Render("谜面："+r.Riddle) + "\n\n")
	if m.answered < 0 {
		b.WriteString("  " + m.input.View() + "\n\n")
		b.WriteString(ui.HelpStyle.Render("  type the character · enter guess · esc leave"))
		return b.String()
	}
	b.WriteString("      " + ui.ChineseStyle.Render("谜底："+r.Answer) + " " + ui.Pinyin(r.Pinyin) + "\n")
	b.WriteString(m.lines(ui.MutedStyle, r.English, "  ", 76))
	b.WriteString(m.lines(ui.MutedStyle, r.Explain, "  ", 76) + "\n")
	if m.answered > 0 {
		b.WriteString(m.lines(ui.SuccessStyle, fmt.Sprintf("猜中了！The lantern keeper pays you %d 铜钱.", town.RiddlePay(m.now())), "  ", 76))
	} else {
		b.WriteString(m.lines(ui.WarningStyle, "The lantern keeper smiles and tells you the answer.", "  ", 76))
	}
	b.WriteString("\n" + ui.HelpStyle.Render("  enter back to town"))
	return b.String()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
