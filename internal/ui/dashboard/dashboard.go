package dashboard

import (
	"errors"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Model is the dashboard view model.
type Model struct {
	store        *wiki.Store
	tts          *audio.Client
	keys         ui.DashboardKeys
	gkeys        ui.GlobalKeys
	daily        wiki.DailyStats
	journeyState journey.State
	streak       int
	wallet       wiki.Wallet
	bounties     []wiki.BountyStatus
	shields      int                // streak shields held
	rest         wiki.RestDay       // this week's rest day (i burns incense)
	missed       int                // words missed this week, which wake the Inner Demon
	note         string             // what the last key did, when it did nothing
	unsaved      error              // what the screen just left couldn't save; shown until a key
	newWords     int                // frequency words that joined the reviews today
	refreshedOn  string             // the day of the last Refresh, so a new day starts its own count
	paused       string             // why new frequency words are waiting, or ""
	newToday     wiki.NewWordsToday // today's new words: allowed, learned, left (gentle start)
	assessed     bool               // the level check has been taken
	letter       *wiki.Letter       // Guanyin's latest letter, or nil (letter.go)
	reading      bool               // the letter is open
	writer       GazetteWriter      // Claude writing the court gazette, or nil (gazette.go)
	gazette      *wiki.Gazette      // the issue open, or nil
	gazetteOpen  bool               // the gazette is being read
	gazetteEN    bool               // its English is shown, when the window holds one at a time
	gazetteTop   int                // its first line shown, when scrolled
	gazetteAsks  int                // Claude asked to print, so a late reply is told apart
	printing     bool               // Claude is writing this week's issue
	now          func() time.Time   // the clock, fixed in tests
	due          int
	xp           int   // lifetime battle XP
	loadErr      error // why the wiki could not be read, shown under the header
	width        int
	height       int
}

// New creates a new dashboard model.
func New(store *wiki.Store, tts *audio.Client) Model {
	return Model{
		store: store,
		tts:   tts,
		keys:  ui.DefaultDashboardKeys(),
		gkeys: ui.DefaultGlobalKeys(),
		now:   time.Now,
	}
}

// Unsaved tells, at camp, what the screen just left couldn't save, until
// the next key.
func (m Model) Unsaved(err error) Model {
	m.unsaved = err
	return m
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		return refreshMsg{}
	}
}

type refreshMsg struct{}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case refreshMsg:
		return m.Refresh(), nil

	case gazetteMsg:
		return m.onGazette(msg), nil

	case tea.KeyMsg:
		m.unsaved = nil
		if m.gazetteOpen {
			return m.updateGazette(msg), nil
		}
		if m.reading {
			if key.Matches(msg, m.gkeys.Back) || key.Matches(msg, m.gkeys.Enter) {
				m.reading = false
			}
			return m, nil
		}
		switch {
		case key.Matches(msg, m.keys.Letter) && m.letter == nil:
			m.note = "No letter yet: Guanyin writes each Monday after a week with reviews."
			return m, nil
		case key.Matches(msg, m.keys.Letter):
			m.reading = true
			if !m.letter.Read { // read only once saved, so a failed save is tried at the next opening
				l := *m.letter
				l.Read = true
				if err := m.store.SaveLetter(l); err != nil {
					m.loadErr = err
				} else {
					m.letter.Read = true
				}
			}
			return m, nil
		case key.Matches(msg, m.keys.Gazette):
			return m.openGazette()
		case key.Matches(msg, m.gkeys.Back):
			return m, ui.SwitchTo(ui.ViewMap) // back on the road
		case msg.String() == "T":
			return m, ui.SwitchTo(ui.ViewTitle) // switch journeys
		case msg.String() == "i": // burn incense: today is the week's rest day
			if err := m.store.BurnIncense(m.now()); err != nil {
				m = m.Refresh()
				m.note = err.Error()
				return m, nil
			}
			return m.Refresh(), nil
		case msg.String() == "+": // study ahead: more new words today
			if err := m.store.StudyAhead(wiki.StudyAheadStep, m.now()); err != nil {
				m.loadErr = err
				return m, nil
			}
			return m.Refresh(), nil
		case key.Matches(msg, m.keys.Drill):
			return m, ui.SwitchTo(ui.ViewDrill)
		case key.Matches(msg, m.keys.Browse):
			return m, ui.SwitchTo(ui.ViewBrowser)
		case key.Matches(msg, m.keys.Chat):
			return m, ui.SwitchTo(ui.ViewChat)
		case key.Matches(msg, m.keys.Review):
			return m, ui.SwitchTo(ui.ViewReview)
		case key.Matches(msg, m.keys.Voice):
			return m, ui.SwitchTo(ui.ViewVoicePicker)
		case key.Matches(msg, m.keys.Stats):
			return m, ui.SwitchTo(ui.ViewStats)
		case key.Matches(msg, m.keys.Journey):
			return m, ui.SwitchTo(ui.ViewJourney)
		case key.Matches(msg, m.keys.Radicals):
			return m, ui.SwitchTo(ui.ViewRadicals)
		case key.Matches(msg, m.keys.Battle):
			return m, ui.SwitchTo(ui.ViewBattle)
		case key.Matches(msg, m.keys.Shrine):
			return m, ui.SwitchTo(ui.ViewShrine)
		case key.Matches(msg, m.keys.Cards):
			return m, ui.SwitchTo(ui.ViewCollection)
		case key.Matches(msg, m.keys.Party):
			return m, ui.SwitchTo(ui.ViewParty)
		case key.Matches(msg, m.keys.Episodes):
			return m, ui.SwitchTo(ui.ViewTheatre)
		case key.Matches(msg, m.keys.Forge):
			return m, ui.SwitchTo(ui.ViewForge)
		case key.Matches(msg, m.keys.Festival):
			return m, ui.SwitchTo(ui.ViewFestival)
		case key.Matches(msg, m.keys.Settings):
			return m, ui.SwitchTo(ui.ViewSettings)
		case key.Matches(msg, m.keys.Diary):
			return m, ui.SwitchTo(ui.ViewDiary)
		case key.Matches(msg, m.keys.Inner):
			if m.missed < journey.InnerDemonWakes {
				m.note = fmt.Sprintf("The Inner Demon sleeps: it wakes when %d missed words gather this week (%d so far).", journey.InnerDemonWakes, m.missed)
				return m, nil
			}
			return m, func() tea.Msg { return ui.InnerDemonMsg{} }
		case key.Matches(msg, m.keys.Reading):
			return m, ui.SwitchTo(ui.ViewReading)
		case key.Matches(msg, m.keys.Assess):
			return m, ui.SwitchTo(ui.ViewAssess)
		case key.Matches(msg, m.keys.Search):
			return m, ui.SwitchTo(ui.ViewSearch)
		}
	}
	return m, nil
}

// SetSize updates the terminal dimensions.
func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	return m
}

// Refresh reloads data from the wiki store.
func (m Model) Refresh() Model {
	var dueErr, journeyErr, walletErr, bountyErr, introErr error
	if day := m.now().Format("2006-01-02"); day != m.refreshedOn {
		m.refreshedOn, m.newWords, m.paused = day, 0, ""
	}
	// The day's frequency words first, so today's counts include them.
	if n, err := m.store.IntroduceFrequency(ui.Prefs.NewWords, m.now()); err != nil {
		introErr = err
	} else if n > 0 {
		m.newWords = n
	}
	due, dueErr := wiki.DueItems(m.store, m.now())
	m.due = len(due)
	var newErr error
	m.newToday, newErr = m.store.NewToday(m.now())
	dueErr = errors.Join(dueErr, newErr)
	m.daily = m.store.TodayStats(m.now())
	m.streak = m.store.Streak(m.now())
	m.xp = m.store.TotalXP()
	m.wallet, walletErr = m.store.Wallet()
	m.bounties, m.shields, bountyErr = m.store.Bounties(m.now())
	var restErr error
	m.rest, restErr = m.store.RestThisWeek(m.now())
	bountyErr = errors.Join(bountyErr, restErr)
	if ui.Prefs.NewWords > 0 && m.newWords == 0 {
		why, err := m.store.NewWordsPaused(ui.Prefs.NewWords, m.now())
		m.paused, bountyErr = why, errors.Join(bountyErr, err)
	}
	assessed, assessErr := m.store.Assessed()
	m.assessed, bountyErr = assessed, errors.Join(bountyErr, assessErr)
	missed, missErr := fight.MissedThisWeek(m.store, m.now())
	m.missed, m.note = len(missed), ""
	bountyErr = errors.Join(bountyErr, missErr)
	m.printing = false // an issue being written when camp was left is lost; u asks again
	letter, letterErr := m.loadLetter()
	m.letter, bountyErr = letter, errors.Join(bountyErr, letterErr)
	m.journeyState, journeyErr = journey.Calculate(m.store)
	m.loadErr = errors.Join(introErr, dueErr, journeyErr, walletErr, bountyErr)
	return m
}
