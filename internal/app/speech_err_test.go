package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// ctrl+r speech that fails on a screen without a voice of its own says
// why, until the next key (#751).
func TestAFailedReadAloudSaysWhy(t *testing.T) {
	store := uitest.Wiki(t, nil)
	if _, err := store.NewSave("test", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, v := range []ui.View{ui.ViewDashboard, ui.ViewMap, ui.ViewWorld, ui.ViewFestival, ui.ViewDiary, ui.ViewReading} {
		m, err := New(store.Dir)
		if err != nil {
			t.Fatal(err)
		}
		m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 40})
		m = step(t, m, ui.SwitchTo(v)())
		m.celebration = nil
		next, _ := m.Update(ui.SpeechDoneMsg{Err: errors.New("fish audio: 402 payment required")})
		m = next.(Model)
		if !strings.Contains(m.View(), "402 payment required") {
			t.Errorf("view %v: the failed speech isn't said", v)
		}
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		if strings.Contains(next.(Model).View(), "402 payment required") {
			t.Errorf("view %v: the failure stays after a key", v)
		}
	}
}
