package main

import (
	"errors"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/app"
)

// play runs the game until it is quit, its window is closed or it is told to
// stop, then keeps the answers given so far on the screen it stopped on,
// and returns what of them couldn't be saved.
// After a crash it keeps nothing more: the screen can't be trusted.
func play(p *tea.Program) error {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)
	go func() {
		<-hup
		p.Quit()
	}()
	final, err := p.Run()
	if errors.Is(err, tea.ErrProgramPanic) {
		return err
	}
	var saveErr error
	if c, ok := final.(crashNoted); ok {
		final = c.Model
	}
	if m, ok := final.(app.Model); ok {
		saveErr = m.Quit()
	}
	if errors.Is(err, tea.ErrInterrupted) {
		err = nil // asked to stop, and it did
	}
	return errors.Join(err, saveErr)
}
