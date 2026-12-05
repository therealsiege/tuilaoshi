package audio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Shadowing records the learner saying a line back and transcribes it on
// this Mac with whisper.cpp (whisper-cli), so nothing leaves the machine.
// Recording uses ffmpeg from the default microphone; macOS asks once for
// microphone access for the terminal.

// WhisperModelEnv names a whisper.cpp model file to use instead of the
// first ggml-*.bin found in ~/.local/share/whisper.
const WhisperModelEnv = "TUILAOSHI_WHISPER_MODEL"

// whisperPrompt steers transcription to simplified Mandarin.
const whisperPrompt = "以下是普通话的句子。"

// WhisperModel returns the whisper.cpp model to use, or "" when none is
// installed. Larger models are preferred: they hear Mandarin far better.
// English-only models (ggml-medium.en.bin) are skipped: they ignore the
// language and write what they hear as English.
func WhisperModel() string {
	if m := os.Getenv(WhisperModelEnv); m != "" {
		return m
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	all, err := filepath.Glob(filepath.Join(home, ".local", "share", "whisper", "ggml-*.bin"))
	if err != nil {
		return ""
	}
	var found []string
	for _, p := range all {
		if !strings.Contains(filepath.Base(p), ".en") { // English only: can't hear Mandarin
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		return ""
	}
	rank := func(p string) int {
		for i, size := range []string{"large", "medium", "small", "base", "tiny"} {
			if strings.Contains(filepath.Base(p), size) {
				return i
			}
		}
		return 5
	}
	sort.Slice(found, func(i, j int) bool { return rank(found[i]) < rank(found[j]) })
	return found[0]
}

// ShadowReady says what shadowing still needs, or "" when it can run.
func ShadowReady() string {
	switch {
	case !onPath("ffmpeg"):
		return "Shadowing needs ffmpeg to record (brew install ffmpeg)."
	case !onPath("whisper-cli"):
		return "Shadowing needs whisper.cpp to listen (brew install whisper-cpp)."
	case WhisperModel() == "":
		return "Shadowing needs a whisper.cpp model in ~/.local/share/whisper (e.g. ggml-large-v3-turbo-q5_0.bin)."
	}
	return ""
}

func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// Record records d of audio from the default microphone to a 16 kHz mono
// WAV file at path, as whisper.cpp wants it.
func Record(path string, d time.Duration) error { return record(context.Background(), path, d) }

func record(ctx context.Context, path string, d time.Duration) error {
	cmd := recordCommand(ctx, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "avfoundation", "-i", ":default", "-t", fmt.Sprintf("%.2f", d.Seconds()),
		"-ar", "16000", "-ac", "1", path)
	cmd.WaitDelay = time.Second // stopped, don't wait on a child holding the pipe
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return errShadowStopped
	}
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "Input/output error") {
			msg = "no microphone: allow the terminal in System Settings, Privacy & Security, Microphone"
		}
		return fmt.Errorf("recording: %s", msg)
	}
	return nil
}

// Transcribe returns the Mandarin heard in a WAV file.
func Transcribe(path string) (string, error) { return transcribe(context.Background(), path) }

func transcribe(ctx context.Context, path string) (string, error) {
	model := WhisperModel()
	if model == "" {
		return "", errors.New("no whisper.cpp model installed")
	}
	out, err := exec.CommandContext(ctx, "whisper-cli", "-m", model, "-l", "zh", "-nt", "-np",
		"--prompt", whisperPrompt, "-f", path).Output()
	if err != nil {
		return "", fmt.Errorf("whisper: %w", err)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), "\n", "")), nil
}

// Shadow records d from the microphone and returns what was heard,
// keeping the recording only while it is transcribed.
// StopShadow stops it, closing the microphone and deleting the recording.
func Shadow(d time.Duration) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	shadowing.mu.Lock()
	shadowing.cancel, shadowing.done = cancel, done
	shadowing.mu.Unlock()
	defer func() {
		cancel()
		close(done)
	}()
	dir, err := os.MkdirTemp("", "tuilaoshi-shadow-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a temp folder; nothing to do if it lingers
	path := filepath.Join(dir, "say.wav")
	if err := record(ctx, path, d); err != nil {
		return "", err
	}
	heard, err := transcribe(ctx, path)
	if ctx.Err() != nil {
		return "", errShadowStopped
	}
	return heard, err
}

// errShadowStopped is a recording stopped before it was heard.
var errShadowStopped = errors.New("recording stopped")

// shadowing is the recording under way, for StopShadow.
var shadowing struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

// recordCommand runs ffmpeg with args; tests replace it.
var recordCommand = func(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "ffmpeg", args...)
}

// StopShadow stops a recording under way (shadowing left, the game
// quitting), waiting a moment until its recording is deleted.
func StopShadow() {
	shadowing.mu.Lock()
	cancel, done := shadowing.cancel, shadowing.done
	shadowing.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}
