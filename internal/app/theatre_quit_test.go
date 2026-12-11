package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Quitting the game mid listening drill keeps the lines already answered,
// as esc does: the drill's session is written and pays.
func TestQuitMidListeningDrillKeepsItsAnswers(t *testing.T) {
	store := uitest.Wiki(t, nil)
	dir := filepath.Join(store.Dir, wiki.PrivateEpisodesDir, "Show 01 Title1")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	var zh, en strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&zh, "%d\n00:00:%02d,000 --> 00:00:%02d,800\n第%d句台词很长\n\n", i+1, i, i, i)
		fmt.Fprintf(&en, "%d\n00:00:%02d,000 --> 00:00:%02d,800\nLine %d.\n\n", i+1, i, i, i)
	}
	for name, body := range map[string]string{"zh.srt": zh.String(), "en.srt": en.String(), "audio.mp3": "fake"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	m, err := New(store.Dir)
	if err != nil {
		t.Fatal(err)
	}
	m = step(t, m, ui.SwitchTo(ui.ViewTheatre)())
	m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})                          // open the episode
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")}) // start the drill
	m = next.(Model)
	if m.theatre.Typing() {
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("第")})
		m = step(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	} else {
		m = step(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	}
	if !strings.Contains(m.View(), "enter next line") {
		t.Fatalf("the line wasn't answered:\n%s", m.View())
	}

	if err := m.Quit(); err != nil {
		t.Fatalf("quit: %v", err)
	}
	files, err := filepath.Glob(filepath.Join(store.Dir, "sessions", "*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("%d sessions written on quit (%v), want the listening drill's 1", len(files), err)
	}
}
