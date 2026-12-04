package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestStderrIsKeptInTheCrashLog(t *testing.T) {
	dir := t.TempDir()
	stop := logStderr(dir)
	stop()
	if _, err := os.Stat(filepath.Join(dir, crashLog)); !os.IsNotExist(err) {
		t.Fatalf("a run with nothing on stderr made a crash log: %v", err)
	}
	stop = logStderr(dir)
	fmt.Fprintln(os.Stderr, "Caught panic: boom")
	stop()
	data, err := os.ReadFile(filepath.Join(dir, crashLog))
	if err != nil || !strings.Contains(string(data), "Caught panic: boom") {
		t.Errorf("crash log %q %v", data, err)
	}
}

// panicky is a screen whose view panics.
type panicky struct{}

func (panicky) Init() tea.Cmd                         { return nil }
func (p panicky) Update(tea.Msg) (tea.Model, tea.Cmd) { return p, nil }
func (panicky) View() string                          { panic("makeslice: cap out of range") }

// Bubble Tea prints a panic's message to stdout and only its stack to
// stderr, so the game notes the message on stderr too: the crash log then
// says what went wrong, not only where.
func TestACrashLogSaysWhatPanicked(t *testing.T) {
	dir := t.TempDir()
	stop := logStderr(dir)
	_, err := tea.NewProgram(crashNoted{panicky{}}, tea.WithInput(nil), tea.WithOutput(io.Discard)).Run()
	stop()
	if !errors.Is(err, tea.ErrProgramPanic) {
		t.Fatalf("run: %v, want a panic", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, crashLog))
	if err != nil || !strings.Contains(string(data), "panic: makeslice: cap out of range") || !strings.Contains(string(data), "panicky.View") {
		t.Errorf("crash log %q %v", data, err)
	}
}
