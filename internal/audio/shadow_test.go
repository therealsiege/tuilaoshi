package audio

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The largest model that can hear Mandarin is chosen; an English-only model
// is passed over, however large.
func TestWhisperModelSkipsEnglishOnlyModels(t *testing.T) {
	t.Setenv(WhisperModelEnv, "")
	for _, tt := range []struct {
		installed []string
		want      string
	}{
		{[]string{"ggml-medium.en.bin", "ggml-small.bin", "ggml-tiny.bin"}, "ggml-small.bin"},
		{[]string{"ggml-base.bin", "ggml-large-v3-turbo-q5_0.bin"}, "ggml-large-v3-turbo-q5_0.bin"},
		{[]string{"ggml-small.en.bin"}, ""},
	} {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, ".local", "share", "whisper")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range tt.installed {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := WhisperModel()
		if got != "" {
			got = filepath.Base(got)
		}
		if got != tt.want {
			t.Errorf("%v: chose %q, want %q", tt.installed, got, tt.want)
		}
	}
}

// A recording can be stopped (shadowing left, the game quitting): the
// microphone closes at once and the recording is deleted, not left in the
// temp folder (#749).
func TestAShadowRecordingStopsAndLeavesNothing(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	defer func(c func(context.Context, ...string) *exec.Cmd) { recordCommand = c }(recordCommand)
	recordCommand = func(ctx context.Context, args ...string) *exec.Cmd {
		path := args[len(args)-1]
		return exec.CommandContext(ctx, "sh", "-c", "echo wav > '"+path+"'; sleep 30")
	}
	done := make(chan error, 1)
	go func() { _, err := Shadow(10 * time.Second); done <- err }()
	for i := 0; i < 200; i++ { // until the microphone is open
		if m, err := filepath.Glob(filepath.Join(tmp, "tuilaoshi-shadow-*", "say.wav")); err == nil && len(m) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	StopShadow()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a stopped recording reported something heard")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the recording ran on after StopShadow")
	}
	if left, err := filepath.Glob(filepath.Join(tmp, "tuilaoshi-shadow-*")); err != nil || len(left) > 0 {
		t.Errorf("the recording was left behind: %v (%v)", left, err)
	}
}
