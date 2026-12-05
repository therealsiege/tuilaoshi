package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// While Claude thinks of a duel's move the rest of the game goes on: the
// duel can be left (and is saved then), a second move waits its turn, and
// a move answered after the duel was left is dropped, not saved twice. The
// engine used to hold its lock for the whole call, up to 90 seconds.
func TestADuelDoesNotHoldTheGameWhileClaudeThinks(t *testing.T) {
	c := partyCore(t, 1)
	fast := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly")
	must[duelView](t)(c.StartDuel(fast.URL, "tok", "孙悟空"))

	asked, answer := make(chan struct{}), make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked <- struct{}{}
		<-answer
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range claudetest.Events("VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none") {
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
	go func() { _, err := c.DuelPlay(slow.URL, "tok", "意气风发"); late <- err }()
	<-asked
	soon("another call", func() { _, _ = c.Trail() }) //nolint:errcheck // any call that takes the lock
	soon("a second move", func() {
		if _, err := c.DuelPlay(fast.URL, "tok", "意气风发"); err == nil {
			t.Error("a second move went out while the first was being answered")
		}
	})
	soon("leaving the duel", func() {
		if err := c.EndDuel(); err != nil {
			t.Error(err)
		}
	})
	before, err := c.store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	answer <- struct{}{}
	if err := <-late; err == nil {
		t.Error("a move answered after the duel was left was taken")
	}
	if w, err := c.store.Wallet(); err != nil || w != before {
		t.Errorf("the late move paid: %+v, was %+v (%v)", w, before, err)
	}
	if c.duel != nil {
		t.Errorf("the late move reopened the duel: %+v", c.duel)
	}
}
