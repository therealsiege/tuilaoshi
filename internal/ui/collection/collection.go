// Package collection is the card collection (图鉴): every enemy beaten and
// every character mastered is a card, grouped into sets by region and by
// radical family. A completed set pays its reward once, when claimed.
package collection

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	rules "github.com/therealsiege/tuilaoshi/internal/collection"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

type tab = rules.Tab

const (
	tabEnemies    = rules.Enemies
	tabCharacters = rules.Characters
)

// Model is the collection view model.
type Model struct {
	store   *wiki.Store
	gkeys   ui.GlobalKeys
	tab     tab
	book    rules.Book // the sets, what is collected and what is claimed
	cursor  [2]int
	offset  [2]int
	note    string
	noteErr bool
	width   int
	height  int
	loadErr error
}

// New creates a collection model.
func New(store *wiki.Store) Model {
	return Model{store: store, gkeys: ui.DefaultGlobalKeys()}
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	for t := range m.offset {
		m.follow(tab(t))
	}
	return m
}

// Refresh reloads the enemies beaten and the characters mastered.
func (m Model) Refresh() Model {
	m.book, m.loadErr = rules.Load(m.store)
	for t := range m.cursor {
		m.cursor[t] = min(m.cursor[t], max(len(m.book.Sets[t])-1, 0)) // the list may have shrunk
		m.follow(tab(t))
	}
	m.note = ""
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(k, m.gkeys.Back):
		return m, ui.SwitchTo(ui.ViewDashboard)
	case key.Matches(k, m.gkeys.Tab) || key.Matches(k, m.gkeys.Left) || key.Matches(k, m.gkeys.Right):
		m.tab = 1 - m.tab
		m.note = ""
	case key.Matches(k, m.gkeys.Up):
		m.move(-1)
	case key.Matches(k, m.gkeys.Down):
		m.move(1)
	case k.Type == tea.KeyPgUp:
		m.move(-m.listRows())
	case k.Type == tea.KeyPgDown:
		m.move(m.listRows())
	case key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace:
		return m.claim(), nil
	}
	return m, nil
}

func (m *Model) move(by int) {
	t := m.tab
	if len(m.book.Sets[t]) == 0 {
		return
	}
	m.cursor[t] = min(max(m.cursor[t]+by, 0), len(m.book.Sets[t])-1)
	m.follow(t)
}

// follow scrolls tab t's list just enough that its cursor is drawn, after
// the cursor moved, the list changed or the window was resized.
func (m *Model) follow(t tab) {
	rows := m.listRows()
	if m.cursor[t] < m.offset[t] {
		m.offset[t] = m.cursor[t]
	} else if m.cursor[t] >= m.offset[t]+rows {
		m.offset[t] = m.cursor[t] - rows + 1
	}
}

// claim pays the selected set's reward once it is complete.
func (m Model) claim() Model {
	if len(m.book.Sets[m.tab]) == 0 {
		return m
	}
	note, isErr, paid := rules.Claim(m.store, m.book, m.tab, m.cursor[m.tab])
	if paid {
		ui.Cue(audio.Coins)
		m = m.Refresh()
	}
	m.note, m.noteErr = note, isErr
	return m
}

// status counts what set s has, and whether it is complete and claimed.
func (m Model) status(t tab, s journey.CardSet) (have int, complete, claimed bool) {
	return m.book.Status(t, s)
}
