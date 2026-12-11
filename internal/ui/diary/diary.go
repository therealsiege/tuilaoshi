// Package diary is the travel diary (日记) kept at camp: once a day, a few
// sentences in Chinese about the day on the road, graded by Claude. A
// passing entry is kept in the diary and lifts the party's spirits on the
// trail; one that doesn't pass can be revised and sent again.
package diary

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Grader grades Chinese written for a task against criteria, 0-2, with feedback.
type Grader = camp.Grader

type gradeMsg struct {
	text     string // the entry that was graded
	score    int
	feedback string
	err      error
}

// Model is the travel diary screen.
type Model struct {
	store  *wiki.Store
	gkeys  ui.GlobalKeys
	grader Grader
	input  input.Model
	now    func() time.Time

	entries  []wiki.DiaryEntry
	day      int  // the day on the trail
	written  bool // today's entry is in the diary
	grading  bool
	feedback string
	passed   int              // the grade of the entry written on this visit, 0 until it passes
	unsaved  *wiki.DiaryEntry // graded and passing, but not saved yet: enter tries again

	note          string
	width, height int
	loadErr       error
	saveErr       error // why the entry in unsaved couldn't be saved
}

// New creates the diary; with no Claude client, entries can't be graded.
func New(store *wiki.Store, client *claude.Client, dict *input.Dict) Model {
	in := input.NewWithDict(dict)
	in.SetPlaceholder("写今天的日记: type pinyin, then pick characters")
	in.SetCharLimit(300)
	m := Model{store: store, gkeys: ui.DefaultGlobalKeys(), input: in, now: time.Now}
	if client != nil {
		m.grader = client.GradeWriting
	}
	return m
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// Typing reports whether the entry box has the keyboard.
func (m Model) Typing() bool { return !m.written }

// Composing reports whether a pinyin is being turned into characters.
func (m Model) Composing() bool { return m.input.Composing() }

// Refresh reloads the diary and the day on the trail, and opens today's
// entry when it isn't written yet.
func (m Model) Refresh() (Model, tea.Cmd) {
	m.note, m.feedback, m.passed, m.grading = "", "", 0, false
	if m.unsaved != nil && m.unsaved.Date != m.now().Format("2006-01-02") {
		m.unsaved = nil // a day old: write today's
	}
	if m.unsaved == nil {
		m.saveErr = nil
	}
	entries, err := m.store.Diary()
	cleared, clearErr := m.store.ClearedStages()
	t, _, trailErr := journey.LoadTrail(m.store, cleared)
	m.entries, m.day, m.loadErr = entries, t.Day, firstErr(err, clearErr, trailErr)
	m.written = wiki.DiaryWritten(entries, m.now())
	if m.written {
		m.unsaved, m.saveErr = nil, nil
		m.input.Blur()
		return m, nil
	}
	m.input.Reset()
	m.input.SetMode(ui.AnswerMode()) // as Settings → Typing has it now
	if m.unsaved != nil {
		m.input.SetValue(m.unsaved.Text)
		m.feedback, m.note = m.unsaved.Feedback, unsavedNote
	}
	return m, m.input.Focus()
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if g, ok := msg.(gradeMsg); ok {
		return m.onGrade(g), nil
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(k, m.gkeys.Back) && !m.input.Composing():
		return m, ui.SwitchTo(ui.ViewDashboard)
	case m.written:
		return m, nil
	case m.unsaved != nil && k.Type == tea.KeyEnter && !m.input.Composing() &&
		strings.TrimSpace(m.input.Value()) == m.unsaved.Text: // edited, it is graded again
		return m.keep(*m.unsaved), nil
	case k.Type == tea.KeyEnter && !m.input.Composing():
		return m.submit()
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	return m, cmd
}

// submit sends the entry for grading.
func (m Model) submit() (Model, tea.Cmd) {
	text := strings.TrimSpace(m.input.Value())
	if text == "" || m.grading {
		return m, nil
	}
	if m.grader == nil {
		m.note = "The diary needs ANTHROPIC_API_KEY (in ~/.config/tuilaoshi/env) to read your entry."
		return m, nil
	}
	m.grading, m.feedback, m.note = true, "", ""
	grader, prompt := m.grader, camp.DiaryTask(m.day)
	return m, func() tea.Msg {
		score, fb, err := grader(context.Background(), prompt, camp.DiaryCriteria, text)
		return gradeMsg{text, score, fb, err}
	}
}

// onGrade keeps a passing entry and lifts the party's spirits; one that
// doesn't pass stays open to revise. A grade that comes back once today's
// entry is kept (sent again after leaving and reopening the diary) is dropped.
func (m Model) onGrade(msg gradeMsg) Model {
	if m.written {
		return m
	}
	m.grading = false
	if msg.err != nil {
		m.note = "Couldn't reach Claude: " + msg.err.Error()
		return m
	}
	m.feedback = msg.feedback
	if msg.score == 0 {
		return m
	}
	e := wiki.DiaryEntry{Date: m.now().Format("2006-01-02"), Day: m.day, Text: msg.text, Score: msg.score, Feedback: msg.feedback}
	return m.keep(e)
}

// unsavedNote says how to keep a graded entry that couldn't be saved.
const unsavedNote = "The entry couldn't be saved: enter saves it again."

// keep saves a passing entry with its morale; if that fails, nothing is
// kept and the entry waits on the screen for enter to try again.
func (m Model) keep(e wiki.DiaryEntry) Model {
	if err := camp.KeepDiaryEntry(m.store, e); err != nil {
		m.saveErr, m.unsaved, m.note = err, &e, unsavedNote
		return m
	}
	m.entries = append(m.entries, e)
	m.written, m.passed, m.unsaved, m.saveErr, m.note = true, e.Score, nil, nil, ""
	m.feedback = e.Feedback
	m.input.Blur()
	return m
}

// Leave saves again, as the diary is left, an entry graded but not saved.
func (m Model) Leave() Model {
	if m.unsaved != nil {
		return m.keep(*m.unsaved)
	}
	return m
}

// SaveErr is why a graded entry still isn't saved, or nil.
func (m Model) SaveErr() error {
	if m.unsaved != nil {
		return m.loadErr
	}
	return nil
}

// Hear is the diary's Chinese, to read aloud: today's entry once written,
// else the day's prompt.
func (m Model) Hear() string {
	if m.written && len(m.entries) > 0 {
		return m.entries[len(m.entries)-1].Text
	}
	return "今天走到了哪里？遇到了什么？心情怎么样？"
}
