// Package assessment is the Assess screen: a short adaptive diagnostic per
// skill whose results update the assessment table in wiki/overview.md.
package assessment

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/assess"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

type phase int

const (
	phaseIntro phase = iota
	phaseAsking
	phaseResults
	phaseMockPick // choosing HSK4 or HSK5 for a mock test
	phaseMock     // sitting a mock test section
	phaseMockDone // a mock test's scores
)

// Model is the Assess screen.
type Model struct {
	store *wiki.Store
	gkeys ui.GlobalKeys
	phase phase

	skills   []assess.Skill
	check    *assess.Check // the level check being taken (assess.Check holds its rules)
	selected int

	results          []assess.Result
	known            []model.Card // characters and words at or below the levels found, to mark known
	marked           int          // how many were marked known, once done (-1 before)
	loadErr, saveErr error
	markErr          error // marking the words known failed
	width, height    int

	tts    speaker
	grader grader
	now    func() time.Time // the clock, for tests; nil is the real one
	rng    *rand.Rand       // for tests; nil is seeded from the time
	mock   mockState
}

// New creates the Assess screen.
func New(store *wiki.Store) Model {
	return Model{store: store, gkeys: ui.DefaultGlobalKeys()}
}

// Init satisfies the Bubble Tea model interface.
func (m Model) Init() tea.Cmd { return nil }

// SetSize updates terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// Refresh loads the skills to assess and returns to the intro.
func (m Model) Refresh() Model {
	m.skills, m.loadErr = assess.LoadSkills(m.store)
	m.phase, m.results, m.saveErr, m.markErr, m.check = phaseIntro, nil, nil, nil, nil
	return m
}

// Leave saves again, as the screen is left, the results it shows that
// couldn't be saved: a finished mock sitting, or the level check's.
func (m Model) Leave() Model {
	switch {
	case m.phase == phaseMockDone:
		m = m.saveSitting()
	case m.phase == phaseResults && m.saveErr != nil:
		m.saveErr = m.check.Save(m.store, time.Now())
	}
	return m
}

// SaveErr is why the results on screen still aren't saved, or nil.
func (m Model) SaveErr() error {
	switch {
	case m.phase == phaseMockDone && m.mock.unsaved != nil:
		return m.mock.saveErr
	case m.phase == phaseResults:
		return m.saveErr
	}
	return nil
}

// canStart reports whether a check has anything to ask: the skills loaded
// and at least one has the cards for a level.
func (m Model) canStart() bool {
	if m.loadErr != nil {
		return false
	}
	for _, s := range m.skills {
		if len(s.Levels()) > 0 {
			return true
		}
	}
	return false
}

// start begins a fresh diagnostic, when there is anything to ask.
func (m Model) start() Model {
	if !m.canStart() {
		return m
	}
	m.check, m.phase, m.selected = assess.NewCheck(m.skills, nil), phaseAsking, 0
	return m.after()
}

// answer scores the selected choice.
func (m Model) answer() Model {
	m.check.Answer(m.selected)
	m.selected = 0
	return m.after()
}

// after shows the next question, or saves the results once the check is done.
func (m Model) after() Model {
	if !m.check.Done() {
		return m
	}
	m.phase, m.results = phaseResults, m.check.Results
	m.saveErr = m.check.Save(m.store, time.Now())
	m.known, m.marked, m.markErr = m.check.Known(), -1, nil
	return m
}

// Update handles keys, and the clock and replies during a mock test.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if m.phase >= phaseMockPick {
		return m.updateMock(msg)
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch m.phase {
	case phaseIntro:
		switch {
		case key.Matches(k, m.gkeys.Enter):
			return m.start(), nil
		case k.String() == "m":
			return m.openMock(), nil
		}
	case phaseAsking:
		n := len(m.check.Question.Choices)
		switch {
		case key.Matches(k, m.gkeys.Up) && m.selected > 0:
			m.selected--
		case key.Matches(k, m.gkeys.Down) && m.selected < n-1:
			m.selected++
		case key.Matches(k, m.gkeys.Enter):
			return m.answer(), nil
		default:
			if s := k.String(); len(s) == 1 && s[0] >= '1' && int(s[0]-'1') < n {
				m.selected = int(s[0] - '1')
				return m.answer(), nil
			}
		}
	case phaseResults:
		if m.saveErr != nil && (key.Matches(k, m.gkeys.Enter) || k.String() == "m") {
			// Results that couldn't be saved are saved before going on, and
			// kept here while they still can't be (as a mock sitting's are).
			if m.saveErr = m.check.Save(m.store, time.Now()); m.saveErr != nil {
				return m, nil
			}
		}
		switch {
		case key.Matches(k, m.gkeys.Enter):
			return m, ui.SwitchTo(ui.ViewDashboard)
		case k.String() == "m":
			return m.openMock(), nil
		case k.String() == "s" && m.saveErr != nil:
			m.saveErr = m.check.Save(m.store, time.Now())
		case k.String() == "k" && m.marked < 0 && len(m.known) > 0:
			var n int
			if n, m.markErr = m.store.MarkKnown(m.known, time.Now()); m.markErr == nil {
				m.marked = n
			}
		}
	}
	return m, nil
}

// View renders the intro, a question, the results or the mock test.
func (m Model) View() string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Assess 测"))
	b.WriteString("\n\n")
	b.WriteString(ui.LoadError(m.loadErr))
	switch m.phase {
	case phaseIntro:
		b.WriteString(ui.WrapIndent(fmt.Sprintf("A short diagnostic: for each skill it starts at HSK3, moves up a level after %d of %d right and down otherwise, and finds where you are.", assess.PassMark, assess.PerLevel), m.width) + "\n")
		b.WriteString(ui.WrapIndent("Results replace the assessment table in wiki/overview.md.", m.width) + "\n\n")
		for _, s := range m.skills {
			levels := s.Levels()
			if len(levels) == 0 {
				fmt.Fprintf(&b, "  %-24s %s\n", s.Name, ui.MutedStyle.Render("not enough cards"))
				continue
			}
			fmt.Fprintf(&b, "  %-24s %s\n", s.Name, ui.MutedStyle.Render(fmt.Sprintf("HSK%d–%d", levels[0], levels[len(levels)-1])))
		}
		// "m" then the text, its later lines hanging under the text.
		room := m.width // 0: a window of unknown width
		if room > 0 {
			room -= 3 // the "m " in front
		}
		mock := ui.WrapIndent("Mock test 模拟考: a timed HSK4 or HSK5 paper, about 15 minutes.", room)
		mock = strings.ReplaceAll(strings.TrimPrefix(mock, "  "), "\n  ", "\n     ")
		b.WriteString("\n  " + ui.ChineseStyle.Render("m") + "  " + mock + "\n\n")
		if !m.canStart() {
			b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("Nothing to assess yet: no skill has enough cards to ask about.", m.width)) + "\n")
			b.WriteString(ui.HelpStyle.Render("  m mock test · esc back"))
			break
		}
		b.WriteString(ui.HelpStyle.Render("  enter start · m mock test · esc back"))
	case phaseAsking:
		b.WriteString(m.viewQuestion())
	case phaseResults:
		b.WriteString(m.viewResults())
	default:
		b.WriteString(m.viewMock())
	}
	return b.String()
}

func (m Model) viewQuestion() string {
	var b strings.Builder
	c := m.check
	s := c.Skills[c.Skill]
	// Everything wraps to the window (#857); the level goes under the
	// skill when they don't fit side by side.
	head := fmt.Sprintf("%s · skill %d of %d", s.Name, c.Skill+1, len(c.Skills))
	level := fmt.Sprintf("HSK%d", c.Stairs[c.Skill].Level())
	if line := "  " + head + "  " + level; m.width <= 0 || lipgloss.Width(line) <= m.width {
		fmt.Fprintf(&b, "  %s  %s\n\n", ui.SubtitleStyle.Render(head), ui.MutedStyle.Render(level))
	} else {
		fmt.Fprintf(&b, "%s\n  %s\n\n", ui.SubtitleStyle.Render(ui.WrapIndent(head, m.width)), ui.MutedStyle.Render(level))
	}
	b.WriteString(ui.SubtitleStyle.Render(m.fitLine(c.Question.Prompt)))
	b.WriteString("\n\n")
	b.WriteString(m.viewChoices(c.Question.Choices, m.selected))
	if m.check.Last != "" {
		b.WriteString("\n" + ui.MutedStyle.Render(m.fitLine("last: "+m.check.Last)) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render(m.fitLine("↑↓ choose · enter/1-4 answer · esc stop (nothing saved)")))
	return b.String()
}

func (m Model) viewResults() string {
	var b strings.Builder
	for _, r := range m.results {
		conf := ""
		if r.Asked > 0 {
			conf = ui.MutedStyle.Render(fmt.Sprintf("  %d/%d right", r.Right, r.Asked))
		}
		fmt.Fprintf(&b, "  %-24s %s%s\n", r.Skill, ui.ChineseStyle.Render(r.Label()), conf)
	}
	b.WriteString("\n")
	help := "  m mock test · enter dashboard"
	if m.saveErr != nil {
		b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent(fmt.Sprintf("Could not update overview.md: %v", m.saveErr), m.width)))
		help = "  s save again · m mock test · enter dashboard"
	} else {
		b.WriteString(ui.SuccessStyle.Render("  Saved to wiki/overview.md (Current Level Assessment)."))
	}
	b.WriteString("\n\n")
	switch {
	case m.marked >= 0:
		b.WriteString(ui.SuccessStyle.Render(ui.WrapIndent(fmt.Sprintf("%d words marked known: they leave today's reviews and come back over the next two months.", m.marked), m.width)) + "\n\n")
	case len(m.known) > 0:
		fmt.Fprintf(&b, "  %s  Mark the %d characters and words at or below your level as known.\n", ui.ChineseStyle.Render("k"), len(m.known))
		b.WriteString(ui.MutedStyle.Render(ui.WrapIndent("They leave today's reviews and come back spread over the next two months, "+
			"so they stay fresh while you work on the rest. Words you've reviewed keep their schedule.", m.width)) + "\n\n")
		if m.markErr != nil {
			b.WriteString(ui.ErrorStyle.Render(ui.WrapIndent(fmt.Sprintf("Could not mark them known: %v", m.markErr), m.width)) + "\n\n")
		}
		help = "  k mark them known ·" + help[1:]
	}
	b.WriteString(ui.HelpStyle.Render(help))
	return b.String()
}

// fitLine indents a line by two columns, wrapping it only when it is wider
// than the window, so wide windows look as before (#857).
func (m Model) fitLine(text string) string {
	if line := "  " + text; m.width <= 0 || lipgloss.Width(line) <= m.width {
		return line
	}
	return ui.WrapIndent(text, m.width)
}
