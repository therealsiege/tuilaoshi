package audio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// slowSay is a say that notes the line it starts, then takes a long time
// over any line but "quick".
func slowSay(t *testing.T) (c *Client, started func() string) {
	t.Helper()
	dir := t.TempDir()
	path, log := filepath.Join(dir, "say"), filepath.Join(dir, "log")
	script := "#!/bin/sh\necho \"$3\" >> '" + log + "'\n[ \"$3\" = quick ] || exec sleep 30\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return &Client{sayPath: path}, func() string {
		data, err := os.ReadFile(log)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(data)
	}
}

func TestOneThingIsSaidAtATime(t *testing.T) {
	for _, how := range []string{"speak", "stop"} {
		t.Run(how, func(t *testing.T) {
			c, started := slowSay(t)
			first := make(chan error, 1)
			go func() { first <- c.SpeakLines([]Line{{Text: "slow"}, {Text: "never"}}) }()
			for deadline := time.Now().Add(5 * time.Second); started() == ""; {
				if time.Now().After(deadline) {
					t.Fatal("the first line never started")
				}
				time.Sleep(5 * time.Millisecond)
			}
			if how == "stop" {
				c.Stop()
			} else if err := c.Speak("quick", "zh"); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-first:
				if err != nil {
					t.Errorf("being stopped is an error: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("the first line is still being said")
			}
			if strings.Contains(started(), "never") {
				t.Error("a stopped conversation went on to its next line")
			}
		})
	}
}

func TestAVoiceRequestHasATimeout(t *testing.T) {
	if New().httpClient.Timeout <= 0 {
		t.Error("a hung voice request would never end")
	}
}

func TestAvailableWithSayFallback(t *testing.T) {
	if (&Client{}).Available() {
		t.Error("client with no key and no say reports available")
	}
	if !(&Client{sayPath: "/usr/bin/say"}).Available() {
		t.Error("client with say reports unavailable")
	}
	if err := (&Client{}).Speak("你好", "zh"); err == nil {
		t.Error("Speak with no key and no say returned no error")
	}
}

func TestASecondSpeakerHasAnotherVoice(t *testing.T) {
	c := New()
	for _, v := range ChineseVoices() {
		c.SetChineseVoice(v)
		if o := c.OtherChineseVoice(); o.ID == v.ID || o.Lang != "zh" {
			t.Errorf("with %s chosen, the other voice is %s", v.Name, o.Name)
		}
	}
	if err := (&Client{}).SpeakLines([]Line{{Text: "你好"}}); err == nil {
		t.Error("SpeakLines with no key and no say returned no error")
	}
}

// TestAVoiceChosenWhileSpeakingIsNoRace changes the voices while lines are
// being said, as the voice picker can while a conversation is read aloud;
// go test -race catches an unguarded read.
func TestAVoiceChosenWhileSpeakingIsNoRace(t *testing.T) {
	c, started := slowSay(t)
	done := make(chan error, 1)
	go func() {
		done <- c.SpeakLines([]Line{{Text: "quick", Voice: VoiceDingZhen}, {Text: "long", Voice: VoiceDingZhen}})
	}()
	for _, v := range ChineseVoices() {
		c.SetChineseVoice(v)
		c.SetEnglishVoice(VoiceEthan)
		_ = c.ChineseVoice()
		_ = c.OtherChineseVoice()
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(started(), "long") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	c.Stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
