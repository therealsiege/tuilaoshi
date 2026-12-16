package reader

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// A chapter told while the learner reads an older one doesn't move the
// shelf's cursor: back on the shelf, it is on the chapter just read.
func TestAChapterToldWhileReadingKeepsTheShelfCursor(t *testing.T) {
	var asked []int
	m := storyteller(t, &asked)
	m, _ = typeKey(m, "s")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(cmd())
	m = press(m, tea.KeyEsc)
	m = m.Refresh().openShelf()
	m.now = func() time.Time { return time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local) }
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("the next day's chapter wasn't asked for")
	}
	m = press(m, tea.KeyDown)
	m = press(m, tea.KeyEnter) // reads chapter 1 while chapter 2 is told
	reading := m.shelfChapter(m.shelfCursor).Number
	m, _ = m.Update(cmd())
	m = press(m, tea.KeyEsc)
	if got := m.shelfChapter(m.shelfCursor).Number; got != reading {
		t.Errorf("back on the shelf at chapter %d, was reading %d", got, reading)
	}
}
