package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// While Claude splits a new round's characters the rest of the game goes
// on: the forge can be left, a second start waits its turn, and a round
// answered after the forge was left doesn't open (its parts are kept, so
// they aren't asked for again). The engine used to hold its lock for the
// whole call, up to 90 seconds (#824).
func TestTheForgeDoesNotHoldTheGameWhileClaudeThinks(t *testing.T) {
	c := partyCore(t, 1)
	var lines []string
	for i := range journey.TribulationAt(20).Unlock + 6 {
		lines = append(lines, string(rune(0x4E00+i))+" 口 木")
	}
	asked, answer := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked <- struct{}{}
		<-answer
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range claudetest.Events(strings.Join(lines, "\n")) {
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
	go func() { _, err := c.StartForge(slow.URL, "tok"); late <- err }()
	<-asked
	soon("another call", func() { _, _ = c.Trail() }) //nolint:errcheck // any call that takes the lock
	soon("a second start", func() {
		if _, err := c.StartForge(slow.URL, "tok"); err == nil {
			t.Error("a second round was asked for while the first was being answered")
		}
	})
	soon("leaving the forge", func() {
		if err := c.EndForge(); err != nil {
			t.Error(err)
		}
	})
	answer <- struct{}{}
	if err := <-late; err == nil {
		t.Error("a round answered after the forge was left was opened")
	}
	if c.forge != nil {
		t.Errorf("the late round reopened the forge: %+v", c.forge)
	}
	srv := claudetest.New(t, "")
	f := must[forgeView](t)(c.StartForge(srv.URL, "tok"))
	if f.State != "forging" || f.Note != "" || len(srv.Requests()) != 0 {
		t.Errorf("the late answer's parts were kept: %+v, %d calls", f, len(srv.Requests()))
	}
}
