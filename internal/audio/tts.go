package audio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

const fishAPIBase = "https://api.fish.audio"

// fishTimeout is how long a Fish Audio request may take.
const fishTimeout = 30 * time.Second

// Voice represents a Fish Audio voice model.
type Voice struct {
	ID   string
	Name string
	Lang string // "zh" or "en"
}

// Chinese voices
var (
	VoiceChiangKaiShek = Voice{ID: "918a8277663d476b95e2c4867da0f6a6", Name: "蒋介石", Lang: "zh"}
	VoiceDingZhen      = Voice{ID: "54a5170264694bfc8e9ad98df7bd89c3", Name: "丁真", Lang: "zh"}
	VoiceFemalStudent  = Voice{ID: "5c353fdb312f4888836a9a5680099ef0", Name: "女大学生", Lang: "zh"}
	VoiceJiaLan        = Voice{ID: "fbe02f8306fc4d3d915e9871722a39d5", Name: "嘉岚3.0", Lang: "zh"}
)

// English voices
var (
	VoiceEthan = Voice{ID: "536d3a5e000945adb7038665781a4aca", Name: "Ethan", Lang: "en"}
	VoiceSarah = Voice{ID: "933563129e564b19a115bedd57b7406a", Name: "Sarah", Lang: "en"}
)

// ChineseVoices returns all available Chinese voices.
func ChineseVoices() []Voice {
	return []Voice{VoiceJiaLan, VoiceFemalStudent, VoiceDingZhen, VoiceChiangKaiShek}
}

// EnglishVoices returns all available English voices.
func EnglishVoices() []Voice {
	return []Voice{VoiceSarah, VoiceEthan}
}

// ttsRequest is the Fish Audio /v1/tts JSON payload.
type ttsRequest struct {
	Text        string     `json:"text"`
	ReferenceID string     `json:"reference_id"`
	Format      string     `json:"format"`
	MP3Bitrate  int        `json:"mp3_bitrate"`
	Normalize   bool       `json:"normalize"`
	Latency     string     `json:"latency"`
	Prosody     ttsProsody `json:"prosody"`
}

type ttsProsody struct {
	Speed  float64 `json:"speed"`
	Volume int     `json:"volume"`
}

// Client is a Fish Audio TTS client. Without an API key it falls back to
// the macOS say command, when there is one. It says one thing at a time:
// a new one stops the one before.
type Client struct {
	apiKey     string
	httpClient *http.Client
	sayPath    string // macOS say, the fallback when apiKey is empty

	voiceMu sync.Mutex // the voices change on the game's goroutine while lines are said on another
	zhVoice Voice
	enVoice Voice

	mu   sync.Mutex
	stop context.CancelFunc // stops what is being said
	done chan struct{}      // closed once it has stopped
}

// systemVoices are the macOS say voices used without a Fish Audio key.
var systemVoices = map[string]string{"zh": "Tingting", "en": "Samantha"}

// New creates a TTS client. Reads FISH_AUDIO_API_KEY from env.
func New() *Client {
	c := &Client{
		apiKey:     os.Getenv("FISH_AUDIO_API_KEY"),
		httpClient: &http.Client{Timeout: fishTimeout},
		zhVoice:    VoiceJiaLan,
		enVoice:    VoiceSarah,
	}
	if runtime.GOOS == "darwin" {
		if p, err := exec.LookPath("say"); err == nil {
			c.sayPath = p
		}
	}
	return c
}

// Available reports whether the client can speak: a Fish Audio key, or
// macOS say as the fallback.
func (c *Client) Available() bool {
	return c.apiKey != "" || c.sayPath != ""
}

// SetChineseVoice selects the Chinese voice to use.
func (c *Client) SetChineseVoice(v Voice) {
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	c.zhVoice = v
}

// SetEnglishVoice selects the English voice to use.
func (c *Client) SetEnglishVoice(v Voice) {
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	c.enVoice = v
}

// ChineseVoice returns the currently selected Chinese voice.
func (c *Client) ChineseVoice() Voice {
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	return c.zhVoice
}

// EnglishVoice returns the currently selected English voice.
func (c *Client) EnglishVoice() Voice {
	c.voiceMu.Lock()
	defer c.voiceMu.Unlock()
	return c.enVoice
}

// Speak synthesizes text and plays it through the system audio.
// lang should be "zh" or "en" to select the appropriate voice.
func (c *Client) Speak(text, lang string) error {
	if !c.Available() {
		return fmt.Errorf("FISH_AUDIO_API_KEY not set")
	}
	voice := c.ChineseVoice()
	if lang == "en" {
		voice = c.EnglishVoice()
	}
	return c.say([]Line{{Text: text, Voice: voice}})
}

// Line is one line to speak, in its own voice.
type Line struct {
	Text  string
	Voice Voice
}

// OtherChineseVoice is a Chinese voice other than the one chosen, for a
// second speaker.
func (c *Client) OtherChineseVoice() Voice {
	chosen := c.ChineseVoice()
	for _, v := range ChineseVoices() {
		if v.ID != chosen.ID {
			return v
		}
	}
	return chosen
}

// SpeakLines speaks lines one after another, each in its own voice: a
// conversation between two speakers.
func (c *Client) SpeakLines(lines []Line) error {
	if !c.Available() {
		return fmt.Errorf("FISH_AUDIO_API_KEY not set")
	}
	return c.say(lines)
}

// say speaks lines in place of whatever is being said. Being stopped in
// turn is not an error.
func (c *Client) say(lines []Line) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	c.mu.Lock()
	stop, before := c.stop, c.done
	c.stop, c.done = cancel, done
	c.mu.Unlock()
	if stop != nil {
		stop()
		<-before
	}
	speaking(c)
	StopClip() // one sound at a time: speech doesn't talk over a line's clip
	for _, l := range lines {
		if ctx.Err() != nil {
			return nil
		}
		err := c.speakIn(ctx, l.Text, l.Voice)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// speech is the client that spoke last, so a clip can stop it.
var speech struct {
	mu  sync.Mutex
	who *Client
}

func speaking(c *Client) {
	speech.mu.Lock()
	defer speech.mu.Unlock()
	speech.who = c
}

// stopSpeech stops what is being said, so a clip doesn't play over it.
func stopSpeech() {
	speech.mu.Lock()
	c := speech.who
	speech.mu.Unlock()
	c.Stop()
}

// Stop stops whatever is being said, waiting a moment until it has: the
// game may be about to end. A nil client says nothing.
func (c *Client) Stop() {
	if c == nil {
		return
	}
	c.mu.Lock()
	stop, done := c.stop, c.done
	c.mu.Unlock()
	if stop == nil {
		return
	}
	stop()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

// otherSystemVoice is the macOS say voice for a second Chinese speaker;
// without it the second speaker falls back to the first's voice.
const otherSystemVoice = "Grandpa (Chinese (China mainland))"

// speakIn synthesizes text in voice v and plays it. Through macOS say, the
// chosen Chinese voice is Tingting and any other is otherSystemVoice.
func (c *Client) speakIn(ctx context.Context, text string, v Voice) error {
	if text == "" {
		return nil
	}
	if c.apiKey == "" {
		name := systemVoices["zh"]
		switch {
		case v.Lang == "en":
			name = systemVoices["en"]
		case v.ID != c.ChineseVoice().ID:
			name = otherSystemVoice
		}
		out, err := exec.CommandContext(ctx, c.sayPath, "-v", name, text).CombinedOutput()
		if err != nil && name == otherSystemVoice && ctx.Err() == nil {
			out, err = exec.CommandContext(ctx, c.sayPath, "-v", systemVoices["zh"], text).CombinedOutput()
		}
		if err != nil {
			return fmt.Errorf("say: %v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	audioData, err := c.synthesize(ctx, text, v)
	if err != nil {
		return err
	}
	return playAudio(ctx, audioData)
}

// synthesize calls the Fish Audio TTS API and returns raw MP3 bytes.
func (c *Client) synthesize(ctx context.Context, text string, voice Voice) (_ []byte, err error) {
	payload := ttsRequest{
		Text:        text,
		ReferenceID: voice.ID,
		Format:      "mp3",
		MP3Bitrate:  192,
		Normalize:   true,
		Latency:     "normal",
		Prosody:     ttsProsody{Speed: 1.0, Volume: 0},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal tts request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fishAPIBase+"/v1/tts", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create tts request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tts api call: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close tts response: %w", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		errBody, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("tts api error %d (body unreadable: %v)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("tts api error %d: %s", resp.StatusCode, string(errBody))
	}

	return io.ReadAll(resp.Body)
}

// playAudio plays MP3 data through the system's default audio output.
func playAudio(ctx context.Context, data []byte) error {
	// Write to a temp file — afplay (macOS) requires a file path, not stdin.
	tmpFile, err := os.CreateTemp("", "mandarin-tts-*.mp3")
	if err != nil {
		return fmt.Errorf("create temp audio file: %w", err)
	}
	// Best effort: a leftover file in the temp dir is harmless and the OS reclaims it.
	defer os.Remove(tmpFile.Name()) //nolint:errcheck // best effort, see above

	_, err = tmpFile.Write(data)
	if closeErr := tmpFile.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write temp audio file: %w", err)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "afplay", tmpFile.Name())
	case "linux":
		if _, err := exec.LookPath("mpv"); err == nil {
			cmd = exec.CommandContext(ctx, "mpv", "--no-video", "--really-quiet", tmpFile.Name())
		} else {
			cmd = exec.CommandContext(ctx, "ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", tmpFile.Name())
		}
	default:
		return fmt.Errorf("audio playback not supported on %s", runtime.GOOS)
	}

	return cmd.Run()
}
