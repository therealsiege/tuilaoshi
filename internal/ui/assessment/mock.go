package assessment

import (
	"context"
	"errors"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/assess"
	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// gradeTimeout bounds how long Claude may take over the written sentence.
const gradeTimeout = 30 * time.Second

// composePoints are what the sentence Claude grades is worth (its 0-2 grade).
const composePoints = assess.ComposePoints

// speaker says Chinese aloud; *audio.Client is one.
type speaker interface {
	Available() bool
	Speak(text, lang string) error
}

// grader grades a written sentence 0-2; *claude.Client is one.
type grader interface {
	GradeWriting(ctx context.Context, task, criteria, answer string) (int, string, error)
}

// mockState is a mock test in progress or just finished: the sitting
// (assess.Sitting holds its rules) and the screen's own state.
type mockState struct {
	assess.Sitting
	selected int
	input    textinput.Model
	grading  bool
	timer    int // which timer is running; older ticks are ignored
	audioErr error
	sittings []wiki.MockSitting
	saveErr  error
	unsaved  *wiki.MockSitting // a finished sitting whose save failed, to save again
}

// saveMock saves a finished sitting; a test makes it fail.
var saveMock = (*wiki.Store).SaveMockSitting

// tickMsg is the mock test's clock ticking for timer number gen.
type tickMsg struct{ gen int }

// gradedMsg is Claude's grade for the written sentence of a section's item.
type gradedMsg struct {
	section, item, score int
	feedback             string
	err                  error
}

// WithTools gives the screen a voice for the listening section and Claude
// for grading the written sentence; either may be missing.
func (m Model) WithTools(tts *audio.Client, ai *claude.Client) Model {
	if tts != nil {
		m.tts = tts
	}
	if ai.Ready() {
		m.grader = ai
	}
	return m
}

func (m Model) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

// audible reports whether the listening section can be heard.
func (m Model) audible() bool { return m.tts != nil && m.tts.Available() && ui.Prefs.Speech }

// openMock shows the level choice and past sittings.
func (m Model) openMock() Model {
	m.phase = phaseMockPick
	m.mock = mockState{}
	m.mock.sittings, m.mock.saveErr = m.store.MockSittings()
	return m
}

// startMock builds a paper at level and starts its first section.
func (m Model) startMock(level int) (Model, tea.Cmd) {
	pages, pagesErr := m.store.ListPages()
	cards, cardsErr := m.store.DrillableCards()
	m.loadErr = errors.Join(pagesErr, cardsErr)
	rng := m.rng
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	sitting := assess.NewSitting(assess.BuildMock(level, pages, cards, rng), m.grader != nil, m.audible(), m.clock())
	m.mock = mockState{Sitting: *sitting, sittings: m.mock.sittings}
	m.mock.input = textinput.New()
	m.mock.input.CharLimit = 60
	m.mock.input.Placeholder = "写一个句子"
	m.phase = phaseMock
	return m.sectionStarted()
}

// sectionStarted starts the timer of the section just begun, or finishes
// the test after the last.
func (m Model) sectionStarted() (Model, tea.Cmd) {
	t := &m.mock
	if t.Done {
		return m.finishMock(), nil
	}
	t.selected, t.grading = 0, false
	t.timer++
	cmd := m.itemCmd() // before m is returned: it may focus the sentence box
	return m, tea.Batch(tick(t.timer), cmd)
}

func tick(gen int) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{gen: gen} })
}

// current is the item being answered.
func (m Model) current() assess.Item { return m.mock.Current() }

// itemCmd speaks a listening item, or focuses the box for a sentence.
func (m *Model) itemCmd() tea.Cmd {
	it := m.current()
	switch {
	case it.Audio != "" && m.audible():
		tts := m.tts
		return func() tea.Msg { return ui.SpeechDoneMsg{Err: tts.Speak(it.Audio, "zh")} }
	case it.Kind == assess.Compose:
		return m.mock.input.Focus()
	}
	return nil
}

// answered moves on once the sitting has taken an answer: to the next
// item, or to a new section with its own timer.
func (m Model) answered(section int) (Model, tea.Cmd) {
	t := &m.mock
	t.selected = 0
	if t.Done || t.Section != section {
		return m.sectionStarted()
	}
	cmd := m.itemCmd()
	return m, cmd
}

// choose answers a multiple-choice item.
func (m Model) choose(i int) (Model, tea.Cmd) {
	section := m.mock.Section
	m.mock.Choose(i, m.clock())
	return m.answered(section)
}

// place puts tile i next in the sentence, judging it once all are placed.
func (m Model) place(i int) (Model, tea.Cmd) {
	section, item := m.mock.Section, m.mock.Item
	m.mock.Place(i, m.clock())
	if !m.mock.Done && m.mock.Section == section && m.mock.Item == item {
		return m, nil // the sentence isn't finished
	}
	return m.answered(section)
}

// submit sends the written sentence to Claude.
func (m Model) submit() (Model, tea.Cmd) {
	answer := strings.TrimSpace(m.mock.input.Value())
	if answer == "" || m.mock.grading {
		return m, nil
	}
	m.mock.grading = true
	it, g, section, item := m.current(), m.grader, m.mock.Section, m.mock.Item
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), gradeTimeout)
		defer cancel()
		score, feedback, err := g.GradeWriting(ctx, it.Prompt, assess.ComposeCriteria(it), answer)
		return gradedMsg{section: section, item: item, score: score, feedback: feedback, err: err}
	}
}

// finishMock scores the sitting, compares it with the level check and
// saves it.
func (m Model) finishMock() Model {
	t := &m.mock
	m.phase = phaseMockDone
	estimate := assess.Estimate(m.results)
	if estimate == assess.NoEstimate {
		estimate = assess.SavedEstimate(m.store)
	}
	sitting, ok := t.Finish(estimate, m.clock())
	if !ok {
		return m // nothing was sat, so nothing is saved
	}
	t.unsaved = &sitting
	return m.saveSitting()
}

// saveSitting saves the finished sitting not yet saved; one that fails
// stays, for s on the results to save again.
func (m Model) saveSitting() Model {
	t := &m.mock
	if t.unsaved == nil {
		return m
	}
	if t.saveErr = saveMock(m.store, *t.unsaved); t.saveErr == nil {
		t.sittings = append(t.sittings, *t.unsaved)
		t.unsaved = nil
	}
	return m
}

// updateMock handles keys and clock ticks during a mock test.
func (m Model) updateMock(msg tea.Msg) (Model, tea.Cmd) {
	t := &m.mock
	switch msg := msg.(type) {
	case tickMsg:
		if m.phase != phaseMock || msg.gen != t.timer {
			return m, nil
		}
		if t.Tick(m.clock()) {
			return m.sectionStarted() // time is up: what's unanswered scores nothing
		}
		return m, tick(t.timer)
	case ui.SpeechDoneMsg:
		t.audioErr = msg.Err
		return m, nil
	case gradedMsg:
		if m.phase != phaseMock || msg.section != t.Section || msg.item != t.Item {
			return m, nil
		}
		t.grading = false
		t.input.Reset()
		t.Graded(msg.score, msg.feedback, msg.err, m.clock()) // an error is not held against you
		return m.answered(msg.section)
	case tea.KeyMsg:
		return m.mockKey(msg)
	}
	return m, nil
}

// mockKey handles a key in the level choice, a section or the results.
func (m Model) mockKey(k tea.KeyMsg) (Model, tea.Cmd) {
	t := &m.mock
	switch m.phase {
	case phaseMockPick:
		switch k.String() {
		case "4", "5":
			return m.startMock(int(k.String()[0] - '0'))
		}
		return m, nil
	case phaseMockDone:
		if k.String() == "s" || k.String() == "m" || key.Matches(k, m.gkeys.Enter) {
			// A sitting that couldn't be saved is saved before going on,
			// and kept here while it still can't be.
			if m = m.saveSitting(); m.mock.unsaved != nil {
				return m, nil
			}
		}
		switch {
		case k.String() == "m":
			return m.openMock(), nil
		case key.Matches(k, m.gkeys.Enter):
			return m, ui.SwitchTo(ui.ViewDashboard)
		}
		return m, nil
	}
	it := m.current()
	switch it.Kind {
	case assess.Compose:
		if t.grading {
			return m, nil
		}
		if key.Matches(k, m.gkeys.Enter) {
			return m.submit()
		}
		var cmd tea.Cmd
		t.input, cmd = t.input.Update(k)
		return m, cmd
	case assess.Tiles:
		switch s := k.String(); {
		case k.Type == tea.KeyBackspace:
			t.Undo()
		case len(s) == 1 && s[0] >= '1' && int(s[0]-'1') < len(it.Tiles):
			return m.place(int(s[0] - '1'))
		}
		return m, nil
	}
	n := len(it.Choices)
	switch s := k.String(); {
	case k.Type == tea.KeyTab && it.Audio != "":
		cmd := m.itemCmd()
		return m, cmd
	case key.Matches(k, m.gkeys.Up) && t.selected > 0:
		t.selected--
	case key.Matches(k, m.gkeys.Down) && t.selected < n-1:
		t.selected++
	case key.Matches(k, m.gkeys.Enter):
		return m.choose(t.selected)
	case len(s) == 1 && s[0] >= '1' && int(s[0]-'1') < n:
		return m.choose(int(s[0] - '1'))
	}
	return m, nil
}

// Typing reports whether the mock test's sentence box has the keyboard, so
// the app lets ? be typed.
func (m Model) Typing() bool { return m.phase == phaseMock && m.mock.input.Focused() }
