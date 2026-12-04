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

type partyJSON struct {
	Members []partyMember `json:"members"`
	TalkCap int           `json:"talkCap"`
}

// partyCore is a core on a small wiki; at stage 20 the first disciples
// have joined.
func partyCore(t *testing.T, stage int) *Core {
	t.Helper()
	c, _ := openRoadIn(t, wordsWiki(t, journey.TribulationAt(20).Unlock), t.TempDir())
	if stage > 1 {
		if err := c.ReachStage(stage); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func memberNamed(t *testing.T, p partyJSON, name string) partyMember {
	t.Helper()
	for _, m := range p.Members {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no %s in %+v", name, p)
	return partyMember{}
}

func TestThePartyAndItsScenesOnThePhone(t *testing.T) {
	fresh := memberNamed(t, must[partyJSON](t)(partyCore(t, 1).Party()), "孙悟空")
	if fresh.Joined || fresh.Talks || !fresh.Duels || fresh.Rank != "相识" || fresh.Scenes[0].Open || fresh.Scenes[0].Title != "" || fresh.Scenes[0].OpensAt != "同行" {
		t.Errorf("Wukong before he joins: %+v", fresh)
	}

	c := partyCore(t, 20)
	if _, err := c.BondScene("孙悟空", 0); err == nil || !strings.Contains(err.Error(), "同行") {
		t.Errorf("a closed scene: %v", err)
	}
	if _, err := c.store.AddTalkBond("孙悟空", 6, time.Now()); err != nil {
		t.Fatal(err)
	}
	p := must[partyJSON](t)(c.Party())
	wk := memberNamed(t, p, "孙悟空")
	if len(p.Members) != 4 || p.TalkCap == 0 || !wk.Joined || !wk.Talks || wk.Points != 6 || wk.Rank != "同行" || wk.Next != "信任" || wk.ToNext != 9 ||
		!wk.Scenes[0].Open || wk.Scenes[0].Title == "" || wk.Scenes[1].Open || wk.Upgraded {
		t.Fatalf("Wukong at 6 points: %+v", wk)
	}
	type scene struct {
		Title   string        `json:"title"`
		Lines   []readingLine `json:"lines"`
		English string        `json:"english"`
	}
	sc := must[scene](t)(c.BondScene("孙悟空", 0))
	glossed := 0
	for _, l := range sc.Lines {
		for _, tok := range l.Tokens {
			if tok.Pinyin != "" {
				glossed++
			}
		}
	}
	if sc.Title != wk.Scenes[0].Title || len(sc.Lines) == 0 || glossed == 0 || sc.English == "" {
		t.Errorf("scene 1: %+v (%d glossed)", sc, glossed)
	}
}

func TestTalkingThroughTheServer(t *testing.T) {
	c := partyCore(t, 20)
	if _, err := c.StartTalk("", "", "孙悟空"); err == nil || !strings.Contains(err.Error(), "Sign in") {
		t.Errorf("signed out: %v", err)
	}
	srv := claudetest.New(t, "小兄弟，今天走了多少路？\nBOND: 0", "不错！你还想走多远？\nBOND: 2")
	tk := must[talkView](t)(c.StartTalk(srv.URL, "tok", "孙悟空"))
	if len(tk.Lines) != 1 || tk.Lines[0].You || !strings.Contains(tk.Lines[0].Text, "走了多少路") || strings.Contains(tk.Lines[0].Text, "BOND") {
		t.Fatalf("the opener: %+v", tk)
	}
	tk = must[talkView](t)(c.TalkSay(srv.URL, "tok", "我们走了很远"))
	if len(tk.Lines) != 3 || !tk.Lines[1].You || tk.Gained != 2 || !strings.Contains(tk.Note, "Bond +2") {
		t.Fatalf("a good reply: %+v", tk)
	}
	if r := srv.Requests(); len(r) != 2 || r[0].Auth != "Bearer tok" || !strings.HasSuffix(r[0].Path, "/api/claude") {
		t.Errorf("calls to the server: %+v", r)
	}

	srv.Refuse(http.StatusTooManyRequests)
	tk = must[talkView](t)(c.TalkSay(srv.URL, "tok", "再见"))
	if len(tk.Lines) != 3 || !strings.Contains(tk.Note, "used up") {
		t.Errorf("over the server's cap, the message is taken back and the note says so: %+v", tk)
	}
	c.EndTalk()
	if _, err := c.TalkSay(srv.URL, "tok", "你好"); err == nil {
		t.Error("talking after the talk ended")
	}
}

func TestAnIdiomDuelThroughTheServer(t *testing.T) {
	c := partyCore(t, 1) // nobody has joined; Wukong still duels
	if _, err := c.StartDuel("", "", "孙悟空"); err == nil || !strings.Contains(err.Error(), "Sign in") {
		t.Errorf("signed out: %v", err)
	}
	if _, err := c.StartDuel("https://x", "tok", "猪八戒"); err == nil || !strings.Contains(err.Error(), "hasn't joined") {
		t.Errorf("Bajie before he joins: %v", err)
	}
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: no\nNOTE: Not a real idiom.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: none\nPLAYED: none\nREPLY: 意气风发 | yì qì fēng fā | high-spirited",
		"VALID: yes\nNOTE: Well chained.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	d := must[duelView](t)(c.StartDuel(srv.URL, "tok", "孙悟空"))
	if d.Last == nil || d.Last.Text != "一心一意" || d.Lives != 3 || d.MaxLives != 3 || d.ToWin != 6 {
		t.Fatalf("the opening: %+v", d)
	}
	d = must[duelView](t)(c.DuelPlay(srv.URL, "tok", "意思"))
	if d.Lives != 3 || !strings.Contains(d.Note, "four characters") || len(srv.Requests()) != 1 {
		t.Fatalf("two characters aren't sent: %+v", d)
	}
	d = must[duelView](t)(c.DuelPlay(srv.URL, "tok", "意思意思"))
	if d.Lives != 2 || d.Note != "Not a real idiom." {
		t.Fatalf("a miss: %+v", d)
	}
	d = must[duelView](t)(c.DuelHint(srv.URL, "tok"))
	if d.Hint == nil || d.Hint.Text != "意□□□" {
		t.Fatalf("a hint: %+v", d.Hint)
	}
	d = must[duelView](t)(c.DuelPlay(srv.URL, "tok", "意气风发"))
	if !d.Won || !d.Over || d.Links != 1 || !strings.Contains(d.Note, "stumped") {
		t.Fatalf("stumping him: %+v", d)
	}
	if err := c.EndDuel(); err != nil {
		t.Fatal(err)
	}
	w, err := c.store.Wallet()
	if err != nil || w.Tongqian != 20+1 {
		t.Errorf("the win's copper and the fresh idiom's: %+v %v", w, err)
	}
}

func TestTheForgeThroughTheServer(t *testing.T) {
	c := partyCore(t, 1)
	f := must[forgeView](t)(c.StartForge("", ""))
	if f.State != "empty" || !strings.Contains(f.Note, "Sign in") {
		t.Errorf("signed out with nothing cached: %+v", f)
	}
	var lines []string
	for i := range journey.TribulationAt(20).Unlock + 6 {
		lines = append(lines, string(rune(0x4E00+i))+" 口 木")
	}
	srv := claudetest.New(t, strings.Join(lines, "\n"))
	f = must[forgeView](t)(c.StartForge(srv.URL, "tok"))
	if f.State != "forging" || f.N != 1 || f.Of != 6 || f.Slots != 2 || len(f.Tray) < 2 || f.Chinese != "" || f.Note != "" {
		t.Fatalf("a round: %+v", f)
	}
	at := func(part string) int {
		for i, p := range f.Tray {
			if p == part {
				return i
			}
		}
		t.Fatalf("no %s in %v", part, f.Tray)
		return -1
	}
	must[forgeView](t)(c.ForgePick(at("口")))
	must[forgeView](t)(c.ForgePick(0))
	must[forgeView](t)(c.ForgeUndo())
	f = must[forgeView](t)(c.ForgePick(at("木")))
	if strings.Join(f.Picked, "") != "口木" {
		t.Fatalf("picked %v", f.Picked)
	}
	f = must[forgeView](t)(c.ForgeStrike())
	if f.State != "struck" || !f.Right || f.Chinese == "" || f.Earned == nil {
		t.Fatalf("forged: %+v", f)
	}
	f = must[forgeView](t)(c.ForgeNext(srv.URL, "tok"))
	if f.State != "forging" || f.N != 2 {
		t.Fatalf("the next character: %+v", f)
	}
	if err := c.EndForge(); err != nil {
		t.Fatal(err)
	}
	mats, err := c.store.Materials()
	if err != nil || len(mats) != 1 {
		t.Errorf("the material saved: %v %v", mats, err)
	}
	if len(srv.Requests()) != 1 {
		t.Errorf("parts are asked once: %d calls", len(srv.Requests()))
	}
}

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
