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
// stop, then keeps the answers given so far on the screen it stopped on.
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
	if m, ok := final.(app.Model); ok {
		m.Leave()
	}
	if errors.Is(err, tea.ErrInterrupted) {
		return nil // asked to stop, and it did
	}
	return err
}
