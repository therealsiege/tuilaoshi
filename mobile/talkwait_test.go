package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// While Claude thinks in a talk the rest of the game goes on: the talk can
// be left, and an answer that comes after doesn't touch the next one.
func TestLeavingATalkDoesNotWaitForClaude(t *testing.T) {
	c := partyCore(t, 20)
	asked, answer := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked <- struct{}{}
		<-answer
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range claudetest.Events("慢慢说。\nBOND: 2") {
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev[0], ev[1]) //nolint:errcheck // a test server's reply
		}
	}))
	defer slow.Close()
	soon := func(what string, f func()) {
		t.Helper()
		done := make(chan struct{})
		go func() { f(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			close(answer)
			t.Fatal(what + " waited for Claude")
		}
	}
	late := make(chan error)

	// Left while the companion thinks of an opener, for another talk.
	go func() { _, err := c.StartTalk(slow.URL, "tok", "孙悟空"); late <- err }()
	<-asked
	soon("leaving an opener", c.EndTalk)
	fast := claudetest.New(t, "阿弥陀佛。\nBOND: 0")
	soon("another talk", func() { must[talkView](t)(c.StartTalk(fast.URL, "tok", "孙悟空")) })
	open := c.talk
	answer <- struct{}{}
	if err := <-late; err != nil || c.talk != open || len(open.History) != 2 {
		t.Errorf("after the late opener: %v, %+v", err, c.talk)
	}

	// A message is answered once, and leaving meanwhile closes the talk.
	go func() { _, err := c.TalkSay(slow.URL, "tok", "我们走了很远"); late <- err }()
	<-asked
	soon("a second message", func() {
		if _, err := c.TalkSay(fast.URL, "tok", "你好"); err == nil {
			t.Error("a second message went out while the first was being answered")
		}
	})
	soon("leaving a talk", c.EndTalk)
	answer <- struct{}{}
	if err := <-late; err != nil || c.talk != nil || len(open.History) != 4 {
		t.Errorf("after the late answer: %v, %+v", err, c.talk)
	}
	if wk := memberNamed(t, must[partyJSON](t)(c.Party()), "孙悟空"); wk.Points != 2 {
		t.Errorf("an answer to a talk left still counts: %d points", wk.Points)
	}
}
