package audio

import (
	"os"
	"path/filepath"
	"testing"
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
