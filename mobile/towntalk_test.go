package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// slowClaude answers reply once the test sends on the returned channel; it
// signals asked when each request arrives.
func slowClaude(t *testing.T, reply string) (url string, asked, answer chan struct{}) {
	t.Helper()
	asked, answer = make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked <- struct{}{}
		<-answer
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range claudetest.Events(reply) {
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev[0], ev[1]) //nolint:errcheck // a test server's reply
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, asked, answer
}

// While a townsperson thinks, the talk waits for them: a second line, a
// purchase or an accusation is refused until the answer is in, and the
// answer lands on the talk it was asked in.
func TestATownTalkWaitsForItsAnswer(t *testing.T) {
	c := townCore(t, 100)
	fast := claudetest.New(t, "好吧。\nEN: Fine.\nPRICE: 10")
	late := make(chan error)

	slow, asked, answer := slowClaude(t, "那就二十个吧。\nEN: Then twenty.\nPRICE: 20")
	must[haggleView](t)(c.StartHaggle(fast.URL, "tok", "changan"))
	go func() { _, err := c.HaggleSay(slow, "tok", "changan", "便宜一点儿吧。"); late <- err }()
	<-asked
	if _, err := c.HaggleSay(fast.URL, "tok", "changan", "再便宜一点儿！"); err == nil || !strings.Contains(err.Error(), "still answering") {
		t.Errorf("a second argument while the merchant answers: %v", err)
	}
	if _, err := c.HaggleBuy("changan"); err == nil || !strings.Contains(err.Error(), "still answering") {
		t.Errorf("bought while the merchant answers: %v", err)
	}
	answer <- struct{}{}
	if err := <-late; err != nil {
		t.Fatal(err)
	}
	h := decode[haggleView](t)(c.HaggleBuy("changan"))
	if !h.Bought || h.Price != 20 || h.RoundsLeft != 4 || len(h.Lines) != 3 {
		t.Errorf("after the answer %+v", h)
	}

	e := decode[errandView](t)(c.StartErrand(fast.URL, "tok", "changan"))
	var ids []string
	for _, p := range e.Points {
		ids = append(ids, p.ID)
	}
	slow, asked, answer = slowClaude(t, "好的！\nEN: Fine!\nDONE: "+strings.Join(ids, ", "))
	go func() { _, err := c.ErrandSay(slow, "tok", "changan", "我们要……"); late <- err }()
	<-asked
	if _, err := c.ErrandSay(fast.URL, "tok", "changan", "还有……"); err == nil || !strings.Contains(err.Error(), "still answering") {
		t.Errorf("a second line while the errand's person answers: %v", err)
	}
	answer <- struct{}{}
	if err := <-late; err != nil {
		t.Fatal(err)
	}
	if v := c.visit.errand; !v.Finished || v.Turns != 1 {
		t.Errorf("errand after the answer: finished %v, turns %d", v.Finished, v.Turns)
	}

	must[rumourView](t)(c.OpenRumour(fast.URL, "tok", "changan"))
	slow, asked, answer = slowClaude(t, "我一直在家。\nEN: I was at home all along.")
	go func() { _, err := c.AskVillager(slow, "tok", "changan", 1, "你昨天在哪儿？"); late <- err }()
	<-asked
	if _, err := c.Accuse("changan", 0); err == nil || !strings.Contains(err.Error(), "still answering") {
		t.Errorf("accused while a villager answers: %v", err)
	}
	if _, err := c.AskVillager(fast.URL, "tok", "changan", 2, "你呢？"); err == nil || !strings.Contains(err.Error(), "still answering") {
		t.Errorf("a second question while a villager answers: %v", err)
	}
	answer <- struct{}{}
	if err := <-late; err != nil {
		t.Fatal(err)
	}
	r := decode[rumourView](t)(c.Accuse("changan", 0))
	if r.Verdict == nil || len(r.Villagers[1].Talks) != 1 || r.QuestionsLeft != journey.MysteryQuestions-1 {
		t.Errorf("rumour after the answer %+v", r)
	}
}
