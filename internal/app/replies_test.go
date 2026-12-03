package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/audio"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/ui/chat"
	"github.com/therealsiege/tuilaoshi/internal/ui/dashboard"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/ui/world"
)

// failing is a Claude whose every call fails at once.
func failing(t *testing.T) *claude.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no", http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)
	return claude.NewServer(srv.URL, "tok", nil)
}

func update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func typed(m Model, s string) Model {
	m, _ = update(m, tea.KeyMsg{Type: tea.KeyCtrlAt}) // English: no candidates to pick
	for _, r := range s {
		m, _ = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func TestAnAnswerReachesAChatThatWasLeft(t *testing.T) {
	store := uitest.Wiki(t, nil)
	m := Model{store: store, keys: ui.DefaultGlobalKeys(), chat: chat.New(failing(t), nil, nil), dashboard: dashboard.New(store, audio.New())}
	m, cmd := update(m, ui.SwitchViewMsg{Target: ui.ViewChat})
	m, _ = update(m, cmd())
	m = typed(m, "hello")
	m, cmd = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !strings.Contains(m.chat.SetSize(100, 40).View(), "Claude is thinking") {
		t.Fatal("not sent")
	}
	m, _ = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.currentView != ui.ViewDashboard {
		t.Fatalf("esc went to %v", m.currentView)
	}
	m, after := update(m, cmd())
	if strings.Contains(m.chat.SetSize(100, 40).View(), "Claude is thinking") {
		t.Error("the chat is still waiting for an answer that came")
	}
	if after != nil {
		t.Error("a chat that was left set something off")
	}
}

func TestAGradeReachesATownThatWasLeft(t *testing.T) {
	store := uitest.Wiki(t, nil)
	m := Model{store: store, keys: ui.DefaultGlobalKeys(), currentView: ui.ViewWorld, world: world.New(store, failing(t), nil)}
	m.world = m.world.SetSize(100, 50).Refresh().OpenTown("changan")
	for i := 0; !m.world.Typing(); i++ { // the first writing request
		if i > 9 {
			t.Fatal("no writing request")
		}
		m.world = m.world.OpenTown("changan")
		for range i {
			m, _ = update(m, tea.KeyMsg{Type: tea.KeyDown})
		}
		m, _ = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	m = typed(m, "hello")
	m, cmd := update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || !strings.Contains(m.world.View(), "reads it") {
		t.Fatalf("not sent:\n%s", m.world.View())
	}
	m.currentView = ui.ViewDashboard
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		m, _ = update(m, msg)
	case <-time.After(20 * time.Second):
		t.Fatal("the call never came back")
	}
	if strings.Contains(m.world.View(), "reads it") {
		t.Errorf("still being read:\n%s", m.world.View())
	}
}
