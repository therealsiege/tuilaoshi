package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// One clip plays at a time: a new one stops the one before, as speech does,
// and a clip and speech stop each other.
var clip struct {
	mu   sync.Mutex
	stop context.CancelFunc
	done chan struct{}
}

// PlayClip plays part of an audio file, such as one line of an episode,
// with ffplay, in place of any clip that is playing. It blocks until the
// clip ends; being stopped is not an error.
func PlayClip(path string, start, end time.Duration) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	clip.mu.Lock()
	stop, before := clip.stop, clip.done
	clip.stop, clip.done = cancel, done
	clip.mu.Unlock()
	if stop != nil {
		stop()
		<-before
	}
	stopSpeech() // nor does a clip play over speech
	cmd, err := clipCommand(ctx, path, start, end)
	if err != nil {
		return err
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ffplay: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// clipCommand is the ffplay command for a clip; tests replace it.
var clipCommand = func(ctx context.Context, path string, start, end time.Duration) (*exec.Cmd, error) {
	player, err := exec.LookPath("ffplay")
	if err != nil {
		return nil, fmt.Errorf("playing original audio needs ffplay (brew install ffmpeg)")
	}
	return exec.CommandContext(ctx, player, "-nodisp", "-autoexit", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.3f", start.Seconds()), "-t", fmt.Sprintf("%.3f", (end-start).Seconds()), path), nil
}

// StopClip stops the clip that is playing, waiting a moment until it has:
// the game may be about to end.
func StopClip() {
	clip.mu.Lock()
	stop, done := clip.stop, clip.done
	clip.mu.Unlock()
	if stop == nil {
		return
	}
	stop()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}
