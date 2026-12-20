package app

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// startJourney begins playing the journey chosen on the title screen: the
// milestones seen so far are those of that journey, so loading one doesn't
// celebrate what it had already reached.
func (m Model) startJourney() (tea.Model, tea.Cmd) {
	if st, err := journey.Calculate(m.store); err == nil {
		m.prevRank, m.prevLevel, m.prevOpenStage = st.Rank.Level, st.Level.N, openStage(st)
		m.prevBossCount = 0
		for _, b := range st.Bosses {
			if b.Defeated {
				m.prevBossCount++
			}
		}
	}
	m.world = m.world.NewJourney()
	return m, ui.SwitchTo(ui.ViewMap)
}

// enterTown opens a town the pilgrim walked into.
func (m Model) enterTown(id string) (tea.Model, tea.Cmd) {
	m.currentView = ui.ViewWorld
	m.world = m.world.Refresh().OpenTown(id)
	return m, nil
}

// Leave keeps the answers given so far on a screen left, or the game quit,
// before its session ends.
func (m Model) Leave() Model {
	m.tts.Stop()
	audio.StopClip()
	audio.StopShadow() // a recording under way closes the microphone and is deleted
	m.review, m.drill = m.review.Leave(), m.drill.Leave()
	switch m.currentView {
	case ui.ViewBattle:
		m.battle = m.battle.Leave()
	case ui.ViewAssess:
		m.assess = m.assess.Leave()
	case ui.ViewForge:
		m.forge = m.forge.Leave()
	case ui.ViewParty:
		m.party = m.party.Leave()
	case ui.ViewDiary:
		m.diary = m.diary.Leave()
	case ui.ViewStats:
		m.stats = m.stats.Leave()
	case ui.ViewMap:
		m.roam = m.roam.Leave()
	case ui.ViewTheatre:
		m.theatre = m.theatre.Leave()
	}
	return m
}

// Quit leaves the screen the game stopped on, as Leave does, and reports
// what couldn't be saved in the drill, review, battle, assessment, party
// duel, forge or theatre it was in, so it can be told after the window closes.
func (m Model) Quit() error {
	m = m.Leave()
	errs := []error{m.drill.SaveErr(), m.review.SaveErr()}
	switch m.currentView {
	case ui.ViewBattle:
		errs = append(errs, m.battle.SaveErr())
	case ui.ViewAssess:
		errs = append(errs, m.assess.SaveErr())
	case ui.ViewForge:
		errs = append(errs, m.forge.SaveErr())
	case ui.ViewParty:
		errs = append(errs, m.party.SaveErr())
	case ui.ViewDiary:
		errs = append(errs, m.diary.SaveErr())
	case ui.ViewStats:
		errs = append(errs, m.stats.SaveErr())
	case ui.ViewMap:
		errs = append(errs, m.roam.SaveErr())
	case ui.ViewTheatre:
		errs = append(errs, m.theatre.SaveErr())
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("could not save progress: %w", err)
	}
	return nil
}

// leftUnsaved is what the drill, review, assessment or party duel just
// left couldn't save, or nil.
func (m Model) leftUnsaved(left ui.View) error {
	switch left {
	case ui.ViewDrill:
		return m.drill.SaveErr()
	case ui.ViewReview:
		return m.review.SaveErr()
	case ui.ViewAssess:
		return m.assess.SaveErr()
	case ui.ViewParty:
		return m.party.SaveErr()
	}
	return nil
}

// isInputComposing checks if the current view's input is in Chinese composition mode.
func (m Model) isInputComposing() bool {
	switch m.currentView {
	case ui.ViewDrill:
		return m.drill.InputComposing()
	case ui.ViewChat:
		return m.chat.InputComposing()
	case ui.ViewReview:
		return m.review.InputComposing()
	case ui.ViewBattle:
		return m.battle.InputComposing()
	}
	return false
}

// resize passes the terminal's size to every screen.
func (m Model) resize(w, h int) Model {
	m.width = w
	m.height = h
	m.dashboard = m.dashboard.SetSize(w, h)
	m.drill = m.drill.SetSize(w, h)
	m.browser = m.browser.SetSize(w, h)
	m.chat = m.chat.SetSize(w, h)
	m.review = m.review.SetSize(w, h)
	m.stats = m.stats.SetSize(w, h)
	m.journey = m.journey.SetSize(w, h)
	m.radicals = m.radicals.SetSize(w, h)
	m.shrine = m.shrine.SetSize(w, h)
	m.cards = m.cards.SetSize(w, h)
	m.party = m.party.SetSize(w, h)
	m.world = m.world.SetSize(w, h)
	m.title = m.title.SetSize(w, h)
	m.roam = m.roam.SetSize(w, h)
	m.theatre = m.theatre.SetSize(w, h)
	m.forge = m.forge.SetSize(w, h)
	m.battle = m.battle.SetSize(w, h)
	m.reader = m.reader.SetSize(w, h)
	m.assess = m.assess.SetSize(w, h)
	m.festival = m.festival.SetSize(w, h)
	m.diary = m.diary.SetSize(w, h)
	m.settings = m.settings.SetSize(w, h)
	return m
}
