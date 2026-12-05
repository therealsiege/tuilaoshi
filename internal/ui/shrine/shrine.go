// Package shrine is the Earth God's shrine (土地庙): a shop where coins earned
// by studying buy gear, and a character sheet showing what is worn. Gear
// changes how battles play and never touches review schedules.
package shrine

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	rules "github.com/therealsiege/tuilaoshi/internal/shrine"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Model is the shrine view model.
type Model struct {
	store   *wiki.Store
	gkeys   ui.GlobalKeys
	items   []journey.Gear // every item, in slot order
	shelf   rules.Shelf    // the purse, the kit, the materials and the stages cleared
	cursor  int
	note    string // what the last action did
	noteErr bool
	width   int
	height  int
	loadErr error
}

// New creates a shrine model.
func New(store *wiki.Store) Model {
	return Model{store: store, gkeys: ui.DefaultGlobalKeys(), items: rules.Items()}
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// Refresh reloads the purse, the gear and the stages that stock the shelves.
func (m Model) Refresh() Model {
	m.shelf, m.loadErr = rules.Load(m.store)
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
	case key.Matches(k, m.gkeys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(k, m.gkeys.Down):
		m.cursor = min(m.cursor+1, len(m.items)-1)
	case key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace:
		return m.act(), nil
	}
	return m, nil
}

// act buys the selected item, or puts it on or takes it off once owned.
func (m Model) act() Model {
	note, isErr, coins := rules.Act(m.store, m.shelf, m.items[m.cursor])
	if !isErr || coins { // coins spent: the purse and shelf changed even if wearing it failed
		m = m.Refresh()
	}
	if coins {
		ui.Cue(audio.Coins)
	}
	return m.say(isErr, note)
}

func (m Model) say(isErr bool, s string) Model {
	m.note, m.noteErr = s, isErr
	return m
}

func (m Model) owns(id string) bool { return m.shelf.Owns(id) }
