package stats

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Leaving mid walk, as when the game quits, keeps the words rated so far
// as a review session, as esc does.
func TestLeavingMidWalkKeepsItsSession(t *testing.T) {
	m := webModel(t, 80, 24)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // start walking
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // show the first word
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if !m.Walking() || len(m.spider.walk.items) != 1 {
		t.Fatalf("walking %v with %d rated, want one word rated mid walk", m.Walking(), len(m.spider.walk.items))
	}
	m = m.Leave()
	if m.Walking() {
		t.Error("still walking after leaving")
	}
	files, err := filepath.Glob(filepath.Join(m.store.Dir, "sessions", "*.md"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d sessions written on leaving (%v), want the walk's 1", len(files), err)
	}
	if m.SaveErr() != nil {
		t.Errorf("SaveErr %v after a good save", m.SaveErr())
	}
}

// A walk left whose session can't be saved says why, for the game to tell
// after it quits.
func TestLeavingMidWalkReportsAFailedSave(t *testing.T) {
	m := webModel(t, 80, 24)
	if err := os.WriteFile(filepath.Join(m.store.Dir, "sessions"), []byte("not a folder"), 0644); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if m = m.Leave(); m.SaveErr() == nil {
		t.Error("a session that couldn't be saved isn't reported")
	}
}
