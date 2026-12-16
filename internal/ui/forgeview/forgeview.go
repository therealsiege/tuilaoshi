// Package forgeview is the character forge (字炉): a character still being
// learned is shown by its sound and meaning, and the learner picks its
// written parts out of a tray of look-alikes to forge it. The rules are
// forge.Round's; this is the screen, which asks Claude for new characters'
// parts.
package forgeview

import (
	"context"
	"math/rand"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/forge"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Decomposer asks for characters' written parts.
type Decomposer func(ctx context.Context, chars []string) (map[string][]string, error)

type state int

const (
	stateLoading state = iota // asking for decompositions
	stateForging
	stateResult
	stateEmpty
)

type decomposedMsg struct {
	of    int // the lookup it answers
	parts map[string][]string
	err   error
}

// Model is the forge screen.
type Model struct {
	store     *wiki.Store
	gkeys     ui.GlobalKeys
	decompose Decomposer
	now       func() time.Time
	rng       *rand.Rand

	round  forge.Round
	state  state
	lookup int // the lookup under way; a reply to an earlier one is dropped

	note          string
	width, height int
	loadErr       error
	saveErr       error // the last save of the session and materials
}

// New creates the forge; without a Claude client only characters already
// decomposed can be forged.
func New(store *wiki.Store, client *claude.Client) Model {
	m := Model{store: store, gkeys: ui.DefaultGlobalKeys(), now: time.Now, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
	if client != nil {
		m.decompose = client.DecomposeCharacters
	}
	return m
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// Refresh starts a round: pick characters, and ask for any parts not cached.
func (m Model) Refresh() (Model, tea.Cmd) {
	m.round, m.loadErr = forge.NewRound(m.store, m.rng, m.now(), nil)
	m.note = ""
	if missing := m.round.Missing; len(missing) > 0 && m.decompose != nil {
		m.state = stateLoading
		m.lookup++
		decompose, of := m.decompose, m.lookup
		return m, func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			parts, err := decompose(ctx, missing)
			return decomposedMsg{of, parts, err}
		}
	}
	return m.start(), nil
}

// start keeps the characters with usable parts and shows the first.
func (m Model) start() Model {
	m.state = stateForging
	if !m.round.Start() {
		m.state = stateEmpty
	}
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if d, ok := msg.(decomposedMsg); ok {
		if d.of != m.lookup || m.state != stateLoading {
			return m, nil // the forge was left, or opened again, since
		}
		if d.err != nil {
			m.note = "Couldn't reach Claude for new characters; forging the ones already known."
		} else if err := m.round.AddParts(m.store, d.parts); err != nil {
			m.loadErr = err
		}
		return m.start(), nil
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if key.Matches(k, m.gkeys.Back) {
		if m = m.end(); m.saveErr != nil {
			return m, nil // stays, saying why; esc tries again
		}
		return m, ui.SwitchTo(ui.ViewDashboard)
	}
	switch m.state {
	case stateResult:
		if key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace {
			if !m.round.Next() {
				if m = m.end(); m.saveErr != nil {
					return m, nil // the round stays, saying why; enter tries again
				}
				var cmd tea.Cmd
				m, cmd = m.Refresh()
				return m, cmd
			}
			m.state = stateForging
			return m, nil
		}
	case stateForging:
		return m.pick(k), nil
	}
	return m, nil
}

// pick toggles tray parts with 1-8; backspace undoes; enter forges.
func (m Model) pick(k tea.KeyMsg) Model {
	switch {
	case k.Type == tea.KeyBackspace:
		m.round.Undo()
	case key.Matches(k, m.gkeys.Enter) && len(m.round.Picked) > 0:
		m.round.Strike(m.store, m.now())
		m.state = stateResult
	default:
		if s := k.String(); len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
			m.round.Pick(int(s[0] - '1'))
		}
	}
	return m
}

// end saves the session (paying for fresh recall) and the materials earned.
func (m Model) end() Model {
	m.saveErr = m.round.End(m.store, m.now())
	return m
}

// Leave saves the characters struck so far when the forge is left another
// way than esc, as when the game quits.
func (m Model) Leave() Model { return m.end() }

// SaveErr is why the forge's session or materials couldn't be saved, or nil.
func (m Model) SaveErr() error { return m.saveErr }
