// Package party shows the bonds with the four disciples (Persona-style
// social links): each bond's rank, what raises it, the upgraded assist at
// 信任, and the scenes each rank opens, read word by word in the reader.
// The rules are internal/bonds'; this is the screen.
package party

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/ui/reader"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// member is a disciple with their bond.
type member = bonds.Member

// Model is the party view model.
type Model struct {
	store   *wiki.Store
	gkeys   ui.GlobalKeys
	members []member
	cursor  int

	// The scene being read, if any.
	reading     bool
	scene       reader.Model
	sceneOf     journey.BondScene
	showEnglish bool

	// An open conversation, if any (see talk.go).
	talk   *talk
	talker Talker
	duel   *duel // an idiom-chain duel, if one is open (see duel.go)
	mover  IdiomMover
	input  input.Model

	note          string
	width, height int
	loadErr       error
	leftErr       error // what the duel last left (Leave) couldn't save
}

// New creates a party model; with no Claude client, talking is off.
func New(store *wiki.Store, client *claude.Client, dict *input.Dict) Model {
	in := input.NewWithDict(dict)
	in.SetPlaceholder("reply in Chinese: type pinyin, then pick characters")
	in.SetCharLimit(200)
	m := Model{store: store, gkeys: ui.DefaultGlobalKeys(), input: in}
	if client != nil {
		m.talker, m.mover = client.ChatAs, client.IdiomMove
	}
	return m
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	m.scene = m.scene.SetSize(w, h)
	// On the real input, not a copy at draw time: its scrolling is kept as
	// keys are typed, so a long line stays inside the window.
	m.input.SetWidth(max(m.talkWidth()-4, 10))
	return m
}

// Busy reports whether a scene or conversation is open, so esc closes it
// rather than leaving the screen.
func (m Model) Busy() bool { return m.reading || m.talk != nil || m.duel != nil }

// Refresh reloads the party and bond points.
func (m Model) Refresh() Model {
	m.members, m.loadErr = bonds.Members(m.store)
	m.cursor = max(min(m.cursor, len(m.members)-1), 0)
	m.reading, m.note = false, ""
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if r, ok := msg.(talkReplyMsg); ok {
		return m.onReply(r), nil
	}
	if d, ok := msg.(duelMsg); ok {
		return m.onDuel(d), nil
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch {
	case m.duel != nil:
		return m.updateDuel(k)
	case m.talk != nil:
		return m.updateTalk(k)
	case m.reading:
		return m.updateScene(k)
	case k.String() == "t":
		return m.startTalk()
	case k.String() == "i":
		return m.startDuel()
	}
	switch {
	case key.Matches(k, m.gkeys.Back):
		return m, ui.SwitchTo(ui.ViewDashboard)
	case key.Matches(k, m.gkeys.Up):
		m.cursor = max(m.cursor-1, 0)
		m.note = ""
	case key.Matches(k, m.gkeys.Down):
		m.cursor = max(min(m.cursor+1, len(m.members)-1), 0)
		m.note = ""
	default:
		if s := k.String(); len(s) == 1 && s[0] >= '1' && s[0] <= '4' {
			return m.openScene(int(s[0] - '1')), nil
		}
	}
	return m, nil
}

// openScene opens the selected member's scene n (0-based) if its rank is reached.
func (m Model) openScene(n int) Model {
	if len(m.members) == 0 {
		return m
	}
	b := m.members[m.cursor]
	if ok, why := bonds.SceneOpen(b, n); !ok {
		if why != "" {
			m.note = why
		}
		return m
	}
	sc := b.Bond.Scenes[n]
	m.sceneOf, m.showEnglish, m.reading = sc, false, true
	m.scene = reader.New(m.store).SetSize(m.width, m.height).Refresh().OpenText(sc.Title+"  "+sc.EnglishTitle,
		strings.Split(strings.TrimSpace(sc.Text), "\n"), journey.StoryGlossary())
	return m
}

// updateScene reads a scene word by word; e shows the translation, esc or
// tab closes it.
func (m Model) updateScene(k tea.KeyMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(k, m.gkeys.Back) || k.String() == "tab":
		m.reading = false
		return m, nil
	case k.String() == "e":
		m.showEnglish = !m.showEnglish
		return m, nil
	}
	var cmd tea.Cmd
	m.scene, cmd = m.scene.Update(k)
	return m, cmd
}
