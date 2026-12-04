// Package festival is the festivals screen (节日): the Chinese festival on
// now, or the next one with a countdown. While one is on, its story can be
// read (e for English), its two reading questions answered (pay once a
// year; a miss locks until tomorrow; both answered pays a silver ingot),
// and its words join the reviews.
package festival

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/festivals"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Rewards, by the festivals' rules.
const (
	QuestionPay    = festivals.QuestionPay
	FestivalPay    = festivals.FestivalPay
	FestivalIngots = festivals.FestivalIngots
)

// Model is the festivals screen.
type Model struct {
	store *wiki.Store
	gkeys ui.GlobalKeys
	now   func() time.Time

	festivals.Visit

	english  bool
	asking   int // the question open, or -1
	choices  []string
	right    int
	answered int // -1 until answered

	note          string
	width, height int
	loadErr       error
}

// New creates the festivals screen.
func New(store *wiki.Store) Model {
	return Model{store: store, gkeys: ui.DefaultGlobalKeys(), now: time.Now, asking: -1}
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// Busy reports whether a question is open, so esc closes it first.
func (m Model) Busy() bool { return m.asking >= 0 }

// Refresh finds the festival on now (or next), and while one is on adds
// its words to the reviews.
func (m Model) Refresh() Model {
	m.Visit, m.loadErr = festivals.Open(m.store, m.now())
	m.asking, m.note = -1, ""
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if m.asking >= 0 {
		return m.updateQuestion(k), nil
	}
	switch {
	case key.Matches(k, m.gkeys.Back):
		return m, ui.SwitchTo(ui.ViewDashboard)
	case k.String() == "e":
		m.english = !m.english
	case m.On && len(k.String()) == 1 && k.String()[0] >= '1' && int(k.String()[0]-'1') < len(m.Occ.Questions):
		return m.open(int(k.String()[0] - '1')), nil
	}
	return m, nil
}

// open shows a question unless answered or closed for today.
func (m Model) open(i int) Model {
	if why := m.Refusal(i); why != "" {
		m.note = why
		return m
	}
	m.choices, m.right = m.Shuffle(i, m.now().UnixNano())
	m.asking, m.answered, m.note = i, -1, ""
	return m
}

func (m Model) updateQuestion(k tea.KeyMsg) Model {
	leave := key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace || key.Matches(k, m.gkeys.Back)
	if m.answered >= 0 || key.Matches(k, m.gkeys.Back) {
		if !leave {
			return m
		}
		note := m.note
		m = m.Refresh()
		m.note = note
		return m
	}
	s := k.String()
	if len(s) != 1 || s[0] < '1' || int(s[0]-'1') >= len(m.choices) {
		return m
	}
	m.answered = int(s[0] - '1')
	note, err := m.Answer(m.store, m.asking, m.answered == m.right, m.now())
	if err != nil {
		m.loadErr = err
	} else if note != "" {
		m.note = note
	}
	return m
}

// Hear is the festival's Chinese, to read aloud: the question open, or its
// story.
func (m Model) Hear() string {
	if !m.OK {
		return ""
	}
	if m.asking >= 0 {
		return m.Occ.Questions[m.asking].Question
	}
	return m.Occ.Text
}
