package audio

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// playing stands in for ffplay with a clip that plays until it is stopped.
func playing(t *testing.T) {
	t.Helper()
	was := clipCommand
	clipCommand = func(ctx context.Context, _ string, _, _ time.Duration) (*exec.Cmd, error) {
		return exec.CommandContext(ctx, "sleep", "30"), nil
	}
	t.Cleanup(func() { clipCommand = was })
}

// play starts a clip and reports when PlayClip returns.
func play() <-chan error {
	done := make(chan error, 1)
	go func() { done <- PlayClip("ep.mp3", 0, time.Second) }()
	return done
}

func ended(t *testing.T, done <-chan error, what string) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("%s: a stopped clip is no error, got %v", what, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: the clip is still playing", what)
	}
}

// Leaving a screen, or quitting, stops the clip that is playing.
func TestStopClipStopsTheClip(t *testing.T) {
	playing(t)
	done := play()
	time.Sleep(100 * time.Millisecond)
	StopClip()
	ended(t, done, "StopClip")
}

// Replaying a line, or playing the next, stops the one before instead of
// playing over it.
func TestANewClipStopsTheOneBefore(t *testing.T) {
	playing(t)
	first := play()
	time.Sleep(100 * time.Millisecond)
	second := play()
	ended(t, first, "the first clip")
	StopClip()
	ended(t, second, "the second clip")
}

// With nothing playing, StopClip does nothing.
func TestStopClipWithNothingPlaying(t *testing.T) {
	StopClip()
}
