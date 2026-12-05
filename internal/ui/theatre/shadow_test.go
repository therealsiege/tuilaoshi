package theatre

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestShadowingALine(t *testing.T) {
	m := theatreWith(t, 0)
	defer func(r func() string) { shadowReady = r }(shadowReady)
	defer func(l func(time.Duration) (string, error)) { shadowListen = l }(shadowListen)
	playClip = func(string, time.Duration, time.Duration) error { return nil }

	shadowReady = func() string { return "Shadowing needs whisper.cpp to listen." }
	m, _ = m.Update(enter)
	if m, _ = m.Update(press("s")); m.screen == screenShadow || !strings.Contains(m.note, "whisper") {
		t.Fatalf("shadowing started without whisper: %q", m.note)
	}

	shadowReady = func() string { return "" }
	var asked time.Duration
	shadowListen = func(d time.Duration) (string, error) {
		asked = d
		return "第一集第三句台词", nil // a few characters missed
	}
	m, _ = m.Update(press("s"))
	if m.screen != screenShadow {
		t.Fatalf("screen %d, note %q", m.screen, m.note)
	}
	m.shadow.line = 3 // 第1集第3句台词很长
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.shadow.phase != shadowRecording || !strings.Contains(m.View(), "Listening") {
		t.Fatalf("not recording:\n%s", m.View())
	}
	m, _ = m.Update(cmd())
	if asked < time.Second || m.shadow.phase != shadowHeard || m.shadow.result.Percent >= 100 || m.shadow.result.Percent == 0 {
		t.Fatalf("recorded %s, phase %d, %d%%", asked, m.shadow.phase, m.shadow.result.Percent)
	}
	uitest.Golden(t, "shadow", m.View())

	shadowListen = func(time.Duration) (string, error) { return "", errors.New("recording: no microphone") }
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m, _ = m.Update(cmd()); m.shadow.phase != shadowReadyToSay || !strings.Contains(m.View(), "no microphone") {
		t.Errorf("a failed recording should say why:\n%s", m.View())
	}
	if m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}); m.screen != screenEpisode || !strings.Contains(m.note, "best") {
		t.Errorf("esc back: screen %d note %q", m.screen, m.note)
	}
}

// A recording still running when shadowing is left is dropped when it
// ends: it isn't scored against another episode's line.
func TestARecordingLeftBehindIsDropped(t *testing.T) {
	m := theatreWith(t, 1) // both episodes open
	defer func(r func() string) { shadowReady = r }(shadowReady)
	defer func(l func(time.Duration) (string, error)) { shadowListen = l }(shadowListen)
	playClip = func(string, time.Duration, time.Duration) error { return nil }
	shadowReady = func() string { return "" }
	shadowListen = func(time.Duration) (string, error) { return "第一集第二十九句台词很长", nil }

	m, _ = m.Update(enter)
	m, _ = m.Update(press("s"))
	m.shadow.line = 29
	m, late := m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // leave shadowing mid-recording
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // and the episode
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(enter) // open the other episode
	m.eps[1].Lines = m.eps[1].Lines[:5]
	m, _ = m.Update(press("s"))
	m, _ = m.Update(late()) // the first recording ends
	if m.shadow.phase != shadowReadyToSay || m.shadow.tries != 0 {
		t.Errorf("a recording from another line was scored: phase %d, tries %d", m.shadow.phase, m.shadow.tries)
	}
}

// Recording waits for no clip: the line still playing is stopped before
// the microphone opens, or it would hear the native speaker and score
// them, and esc stops it too (#747).
func TestShadowingStopsTheClipBeforeListening(t *testing.T) {
	m := theatreWith(t, 0)
	defer func(r func() string) { shadowReady = r }(shadowReady)
	defer func(l func(time.Duration) (string, error)) { shadowListen = l }(shadowListen)
	defer func(s func()) { stopClip = s }(stopClip)
	playing := false
	playClip = func(string, time.Duration, time.Duration) error { playing = true; return nil }
	stopClip = func() { playing = false }
	shadowReady = func() string { return "" }
	heardPlaying := false
	shadowListen = func(time.Duration) (string, error) { heardPlaying = playing; return "第一集", nil }

	m, _ = m.Update(enter)
	m, cmd := m.Update(press("s"))
	runAll(cmd) // the line starts playing
	if !playing {
		t.Fatal("the line didn't play")
	}
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	cmd()
	if heardPlaying {
		t.Error("the microphone opened while the line was still playing")
	}
	m, cmd = m.Update(press("n")) // the next line plays
	runAll(cmd)
	if _, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}); playing {
		t.Error("esc left the line playing")
	}
}

// Esc while recording stops the recording: the microphone closes at once
// rather than listening on for the rest of the take (#749).
func TestEscStopsAShadowRecording(t *testing.T) {
	m := theatreWith(t, 0)
	defer func(r func() string) { shadowReady = r }(shadowReady)
	defer func(s func()) { stopShadow = s }(stopShadow)
	playClip = func(string, time.Duration, time.Duration) error { return nil }
	shadowReady = func() string { return "" }
	stopped := false
	stopShadow = func() { stopped = true }
	m, _ = m.Update(enter)
	m, _ = m.Update(press("s"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.shadow.phase != shadowRecording {
		t.Fatal("not recording")
	}
	if m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}); !stopped || m.screen == screenShadow {
		t.Errorf("esc while recording: stopped %v, screen %d", stopped, m.screen)
	}
}
