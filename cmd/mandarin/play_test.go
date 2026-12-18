package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/app"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Closing the window, or stopping the game, in the middle of a review keeps
// the answers given so far.
func TestStoppingMidReviewKeepsTheAnswers(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	t.Setenv("FISH_AUDIO_API_KEY", "")
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "characters"), 0o755); err != nil {
				t.Fatal(err)
			}
			for i := range 10 {
				page := filepath.Join(dir, "characters", fmt.Sprintf("shu%d.md", i))
				if err := os.WriteFile(page, []byte(uitest.OverdueCharacter), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			m, err := app.New(dir)
			if err != nil {
				t.Fatal(err)
			}
			ui.Prefs.Speech = false
			in, keep := io.Pipe()
			defer keep.Close() //nolint:errcheck // a pipe
			p := tea.NewProgram(crashNoted{m}, tea.WithInput(in), tea.WithOutput(io.Discard))
			done := make(chan error, 1)
			go func() { done <- play(p) }()

			store := wiki.NewStore(dir)
			p.Send(ui.SwitchViewMsg{Target: ui.ViewReview})
			deadline := time.Now().Add(20 * time.Second)
			for !answered(t, store) {
				if time.Now().After(deadline) {
					t.Fatal("no answer was recorded")
				}
				for _, k := range []string{"enter", "book", "enter", "3"} {
					msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
					if k == "enter" {
						msg = tea.KeyMsg{Type: tea.KeyEnter}
					}
					p.Send(msg)
				}
				time.Sleep(50 * time.Millisecond)
			}
			if got := store.TodayStats(time.Now()).CardsReviewed; got != 0 {
				t.Fatalf("%d answers were saved before the game stopped", got)
			}
			if err := syscall.Kill(syscall.Getpid(), sig); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("play: %v", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the game did not stop")
			}
			if store.TodayStats(time.Now()).CardsReviewed == 0 {
				t.Error("the answers given were lost")
			}
		})
	}
}

// A session that can't be saved when the game is quit is reported, not lost
// without a word.
func TestQuittingSaysWhenTheAnswersCouldNotBeSaved(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "") // graded locally
	t.Setenv("FISH_AUDIO_API_KEY", "")
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	for i := range 10 { // several, so the queue isn't finished (and saved) by an answer or two sent late
		name := fmt.Sprintf("shu%d.md", i+1)
		if err := os.WriteFile(filepath.Join(dir, "characters", name), []byte(uitest.OverdueCharacter), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := app.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	ui.Prefs.Speech = false
	in, keep := io.Pipe()
	defer keep.Close() //nolint:errcheck // a pipe
	p := tea.NewProgram(crashNoted{m}, tea.WithInput(in), tea.WithOutput(io.Discard))
	done := make(chan error, 1)
	go func() { done <- play(p) }()

	store := wiki.NewStore(dir)
	p.Send(ui.SwitchViewMsg{Target: ui.ViewReview})
	deadline := time.Now().Add(20 * time.Second)
	for !answered(t, store) {
		if time.Now().After(deadline) {
			t.Fatal("no answer was recorded")
		}
		for _, k := range []string{"enter", "book", "enter", "3"} {
			msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
			if k == "enter" {
				msg = tea.KeyMsg{Type: tea.KeyEnter}
			}
			p.Send(msg)
		}
		// Keys sent before the review has loaded are lost, so send again,
		// but only once the last ones have had a second to be answered.
		for wait := time.Now().Add(time.Second); time.Now().Before(wait) && !answered(t, store); {
			time.Sleep(50 * time.Millisecond)
		}
	}
	// The session's file can't be written: "sessions" is taken by a file.
	if err := os.WriteFile(filepath.Join(dir, "sessions"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	p.Quit()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "could not save progress") {
			t.Errorf("play: %v, want the failed save", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the game did not stop")
	}
}

// answered reports whether an answer's rating has been recorded.
func answered(t *testing.T, store *wiki.Store) bool {
	t.Helper()
	_, total, err := store.ReviewsBetween(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return total > 0
}
