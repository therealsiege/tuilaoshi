// Package world is a town on the road west, entered by walking into it on
// the region map: its notice board of townsfolk's requests, its inn and its
// stone. A reading request is a short notice or letter in Chinese with a
// question about it; answering right pays copper once, and a wrong answer
// closes it until tomorrow, so the reward follows reading rather than
// guessing.
package world

import (
	"errors"
	"math/rand"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/input"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

type screen int

const (
	screenTown screen = iota
	screenQuest
	screenStone    // a town's secret stone (see stone.go)
	screenAlms     // asking a townsperson for alms (see alms.go)
	screenRiddle   // a lantern riddle (see riddle.go)
	screenGate     // a kingdom's gate questions (see passport.go)
	screenPassport // the stamps collected
	screenHaggle   // bargaining with the merchant (see haggle.go)
	screenEyes     // a mystery: find the demon among villagers (see eyes.go)
	screenBuy      // asking for something at the store (see buy.go)
	screenErrand   // an errand done by talking (see errand.go)
)

// Model is the world map view model.
type Model struct {
	store  *wiki.Store
	gkeys  ui.GlobalKeys
	towns  []journey.Town
	states map[string]wiki.QuestState
	screen screen
	town   int // cursor on the map, and the town open
	quest  int // cursor on the notice board, and the quest open

	// The open quest's choices, shuffled, and the answer once given.
	choices  []string
	right    int
	answered int // -1 until answered
	now      func() time.Time

	// Writing requests: the answer box, and Claude's grade (see write.go).
	grader   town.Grader
	input    input.Model
	grading  bool
	since    int // the first of the calls made in this journey
	calls    int // calls made to Claude, to tell whose an answer is
	feedback string

	stones []string       // towns whose stone is open
	hunts  map[string]int // hunts accepted: id -> soldiers beaten
	hinted bool           // the open stone's pinyin has been shown

	alms      journey.Alms // the townsperson asked for alms
	almsOrder []int        // the alms choices' order on screen

	riddle journey.Riddle // the lantern riddle open
	tries  int            // wrong guesses at it

	stamps  []string     // kingdoms that stamped the rescript, by town
	cleared int          // tribulations cleared, to tell kingdoms passed from those ahead
	gate    journey.Gate // the gate being passed
	gateQ   int          // its question being asked
	misses  int          // wrong answers to it

	talker town.Talker // the merchant's voice; nil without Claude
	haggle *haggling   // the haggle open
	buying purchase    // the purchase being asked for

	eyes eyes // the town's Fiery Eyes mystery

	errand *errandTalk // the errand open

	note          string
	width, height int
	loadErr       error
}

// New creates a world map model; with no Claude client, writing requests
// can be read but not graded.
func New(store *wiki.Store, client *claude.Client, dict *input.Dict) Model {
	in := input.NewWithDict(dict)
	in.SetPlaceholder("write in Chinese: type pinyin, then pick characters")
	in.SetCharLimit(200)
	m := Model{store: store, gkeys: ui.DefaultGlobalKeys(), towns: journey.Towns(), now: time.Now, input: in}
	if client != nil {
		m.grader, m.talker = client.GradeWriting, client.ChatAs
		m.eyes.talker, m.eyes.keyed = client.ChatAs, client.Ready
	}
	return m
}

// Typing reports whether a writing request or a stone has the keyboard.
func (m Model) Typing() bool {
	return m.screen == screenStone || m.screen == screenRiddle || m.screen == screenGate || (m.screen == screenHaggle && !m.haggle.Bought) || (m.screen == screenEyes && m.eyes.asking) || (m.screen == screenErrand && !m.errand.over()) || (m.screen == screenQuest && m.towns[m.town].Quests[m.quest].Writing())
}

func (m Model) Init() tea.Cmd { return nil }

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// OpenTown shows a town walked into from the region map.
func (m Model) OpenTown(id string) Model {
	for i, t := range m.towns {
		if t.ID == id {
			m.town, m.quest, m.screen, m.note = i, 0, screenTown, ""
		}
	}
	return m
}

// NewJourney forgets what was under way in the journey played before: an
// answer still to come isn't for this one.
func (m Model) NewJourney() Model {
	m.calls++
	m.since, m.screen, m.grading = m.calls, screenTown, false
	m.haggle, m.errand, m.eyes = nil, nil, eyes{talker: m.eyes.talker, keyed: m.eyes.keyed}
	return m.Refresh()
}

// Refresh reloads the quests' states, the stones opened and the hunts.
func (m Model) Refresh() Model {
	states, questErr := m.store.Quests(m.now())
	stones, stoneErr := m.store.StonesOpened()
	hunts, huntErr := m.store.Hunts()
	stamps, stampErr := m.store.Stamps()
	cleared, clearErr := m.store.ClearedStages()
	m.loadErr = errors.Join(questErr, stoneErr, huntErr, stampErr, clearErr)
	m.stamps, m.cleared = stamps, len(cleared)
	m.hunts, m.stones, m.states = hunts, stones, states
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if g, ok := msg.(gradeMsg); ok {
		return m.onGrade(g), nil
	}
	if h, ok := msg.(haggleMsg); ok {
		return m.onHaggle(h), nil
	}
	if r, ok := msg.(eyesReplyMsg); ok {
		return m.onEyesReply(r), nil
	}
	if e, ok := msg.(errandMsg); ok {
		return m.onErrand(e), nil
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	back := key.Matches(k, m.gkeys.Back)
	switch m.screen {
	case screenBuy:
		if back && m.buying.picked < 0 {
			m.screen, m.note = screenTown, ""
			return m, nil
		}
		return m.updateBuy(k), nil
	case screenHaggle:
		if back && !m.input.Composing() {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		return m.updateHaggle(k)
	case screenPassport:
		if back {
			m.screen = screenTown
		}
		return m, nil
	case screenGate:
		if back && !m.input.Composing() {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		return m.updateGate(k)
	case screenEyes:
		return m.updateEyes(k, back)
	case screenErrand:
		return m.updateErrand(k, back)
	case screenRiddle:
		if back && !m.input.Composing() {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		return m.updateRiddle(k)
	case screenAlms:
		if back && m.answered < 0 {
			m.screen, m.note = screenTown, ""
			return m, nil
		}
		return m.updateAlms(k), nil
	case screenStone:
		if back && !m.input.Composing() {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		return m.updateStone(k)
	case screenQuest:
		if back && !m.input.Composing() {
			m.screen, m.note = screenTown, ""
			return m.Refresh(), nil
		}
		if m.Typing() {
			return m.updateWriting(k)
		}
		if m.towns[m.town].Quests[m.quest].Hunting() {
			return m.updateHunt(k)
		}
		return m.answer(k), nil
	case screenTown:
		switch {
		case back:
			return m, ui.SwitchTo(ui.ViewMap)
		case key.Matches(k, m.gkeys.Up):
			m.quest = max(m.quest-1, 0)
		case key.Matches(k, m.gkeys.Down):
			m.quest = min(m.quest+1, len(m.towns[m.town].Quests)-1)
		case key.Matches(k, m.gkeys.Enter):
			m = m.openQuest()
			if m.Typing() {
				return m, m.input.Focus()
			}
			return m, nil
		case k.String() == "g":
			return m, ui.SwitchTo(ui.ViewShrine)
		case k.String() == "s":
			return m.openStone()
		case k.String() == "r":
			return m.rest(), nil
		case k.String() == "b":
			return m.openBuy(false), nil
		case k.String() == "a":
			return m.openAlms(), nil
		case k.String() == "t":
			return m.trade(), nil
		case k.String() == "x":
			return m.openBuy(true), nil
		case k.String() == "o":
			return m.offer(), nil
		case k.String() == "l":
			return m.openRiddle()
		case k.String() == "p":
			return m.openPassport()
		case k.String() == "h":
			return m.openHaggle()
		case k.String() == "f":
			return m.openEyes()
		case k.String() == "e":
			return m.openErrand()
		}
		return m, nil
	}
	return m, nil
}

// openQuest opens the selected request, unless done or closed for today.
func (m Model) openQuest() Model {
	q := m.towns[m.town].Quests[m.quest]
	if note := town.Closed(q, m.states[q.ID]); note != "" {
		m.note = note
		return m
	}
	m.screen, m.answered, m.note, m.feedback = screenQuest, -1, "", ""
	m.grading = false
	m.calls++ // a grade still to come is for another visit
	if q.Hunting() {
		return m
	}
	if q.Writing() {
		m.input.Reset()
		return m
	}
	m.choices, m.right = town.Shuffle(q, rand.New(rand.NewSource(m.now().UnixNano())))
	return m
}

// answer takes 1-4 for a choice; after answering, any key returns.
func (m Model) answer(k tea.KeyMsg) Model {
	if m.answered >= 0 {
		if key.Matches(k, m.gkeys.Enter) || k.Type == tea.KeySpace {
			m.screen = screenTown
			return m.Refresh()
		}
		return m
	}
	s := k.String()
	if len(s) != 1 || s[0] < '1' || int(s[0]-'1') >= len(m.choices) {
		return m
	}
	m.answered = int(s[0] - '1')
	if err := town.Answer(m.store, m.towns[m.town].Quests[m.quest], m.answered == m.right, m.now()); err != nil {
		m.loadErr = err
		m.answered = -1 // not saved: answer again
		return m
	}
	m.loadErr = nil
	return m
}

// Claude's answers reach a town that was left (ui.Reply).
func (gradeMsg) ReplyTo() ui.View     { return ui.ViewWorld }
func (haggleMsg) ReplyTo() ui.View    { return ui.ViewWorld }
func (eyesReplyMsg) ReplyTo() ui.View { return ui.ViewWorld }
func (errandMsg) ReplyTo() ui.View    { return ui.ViewWorld }
