package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
)

// deliver hands an answer to the screen that asked for it, which may have
// been left meanwhile and would otherwise wait for it for good. What an
// answer sets off (being read aloud) is only for a screen in view.
func (m Model) deliver(msg ui.Reply) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.ReplyTo() {
	case ui.ViewChat:
		m.chat, cmd = m.chat.Update(msg)
	case ui.ViewDiary:
		m.diary, cmd = m.diary.Update(msg)
	case ui.ViewWorld:
		m.world, cmd = m.world.Update(msg)
	}
	if msg.ReplyTo() != m.currentView {
		return m, nil
	}
	return m, cmd
}
