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

// Reading aloud while a line's clip plays stops the clip instead of
// talking over it.
func TestSpeechStopsAPlayingClip(t *testing.T) {
	playing(t)
	done := play()
	time.Sleep(100 * time.Millisecond)
	c, _ := slowSay(t)
	if err := c.Speak("quick", "zh"); err != nil {
		t.Fatal(err)
	}
	ended(t, done, "speech")
	StopClip()
}

// Playing a line's clip while something is read aloud stops the speech.
func TestAClipStopsSpeech(t *testing.T) {
	c, started := slowSay(t)
	said := make(chan error, 1)
	go func() { said <- c.SpeakLines([]Line{{Text: "slow"}}) }()
	for deadline := time.Now().Add(5 * time.Second); started() == ""; {
		if time.Now().After(deadline) {
			t.Fatal("the line never started")
		}
		time.Sleep(5 * time.Millisecond)
	}
	was := clipCommand
	clipCommand = func(ctx context.Context, _ string, _, _ time.Duration) (*exec.Cmd, error) {
		return exec.CommandContext(ctx, "true"), nil
	}
	t.Cleanup(func() { clipCommand = was })
	if err := PlayClip("ep.mp3", 0, time.Second); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-said:
		if err != nil {
			t.Errorf("being stopped is an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		c.Stop()
		t.Fatal("the speech goes on over the clip")
	}
}
