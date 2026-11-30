package mobile

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

func TestChatWithTheTutor(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t, "很好！书 (shū) means book.\n我们读书吧。")
	type reply struct {
		Reply  string        `json:"reply"`
		Spoken string        `json:"spoken"`
		Lines  []readingLine `json:"lines"`
	}
	r := decode[reply](t)(c.Chat(srv.URL, "tok", `[{"role":"user","content":"你好"},{"role":"assistant","content":"你好！"}]`, " 我想读书 "))
	if r.Spoken != "很好！书。我们读书吧。" || len(r.Lines) != 2 {
		t.Fatalf("reply %+v", r)
	}
	var shu *token
	for i, tok := range r.Lines[0].Tokens {
		if tok.Text == "书" {
			shu = &r.Lines[0].Tokens[i]
		}
	}
	if shu == nil || shu.Pinyin != "shū" || shu.English != "book" {
		t.Errorf("书 glossed as %+v in %+v", shu, r.Lines[0].Tokens)
	}
	if tok := r.Lines[1].Tokens[0]; tok.Text != "我" || tok.Pinyin != "wǒ" {
		t.Errorf("a common character unread: %+v", tok)
	}
	req := srv.Requests()[0]
	if sys, _ := req.Body["system"].(string); !strings.Contains(sys, "Mandarin Chinese tutor") {
		t.Errorf("not the Mac's tutor prompt: %q", sys)
	}
	msgs, _ := req.Body["messages"].([]any)
	if len(msgs) != 3 || !strings.Contains(fmt.Sprint(msgs[2]), "我想读书") {
		t.Errorf("sent %v", msgs)
	}
}

// Nothing reaches the server for a message that can't be sent, or when
// signed out; a refusal says why.
func TestChatSpendsNothingItCantUse(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t, "x")
	if _, err := c.Chat(srv.URL, "tok", "", "   "); err == nil {
		t.Error("an empty message was sent")
	}
	if _, err := c.Chat(srv.URL, "tok", `[{"role":"assistant","content":"hi"}]`, "你好"); err == nil {
		t.Error("a history out of turn was sent")
	}
	if _, err := c.Chat(srv.URL, "", "", "你好"); err == nil || !strings.Contains(err.Error(), "sign in") {
		t.Errorf("signed out: %v", err)
	}
	if n := len(srv.Requests()); n != 0 {
		t.Errorf("%d calls spent", n)
	}
	for status, want := range map[int]error{http.StatusTooManyRequests: claude.ErrServerCap, http.StatusForbidden: claude.ErrInvitedOnly, http.StatusUnauthorized: claude.ErrSignedOut} {
		srv.Refuse(status)
		if _, err := c.Chat(srv.URL, "tok", "", "你好"); !errors.Is(err, want) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

// Sparring is the party's idiom duel: the partners are the party, each
// with why they can't duel yet, and a partner's duel is bonds.Duel's.
func TestSparringIsTheIdiomDuel(t *testing.T) {
	c := openCore(t)
	type partner struct {
		Name   string `json:"name"`
		Joined bool   `json:"joined"`
		Why    string `json:"why"`
	}
	ps := decode[[]partner](t)(c.SparPartners())
	monkey := false
	for _, p := range ps {
		monkey = monkey || (p.Name == "孙悟空" && p.Why == "")
		if p.Name == "猪八戒" && (p.Joined || !strings.Contains(p.Why, "hasn't joined")) {
			t.Errorf("八戒 before joining: %+v", p)
		}
	}
	if !monkey || len(ps) != 4 {
		t.Fatalf("孙悟空 should always duel: %+v", ps)
	}
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	d := decode[duelView](t)(c.StartDuel(srv.URL, "tok", "孙悟空"))
	if d.Last == nil || d.Last.Text != "一心一意" || d.Lives != 3 {
		t.Fatalf("opening %+v", d)
	}
	if d = decode[duelView](t)(c.DuelPlay(srv.URL, "tok", "意气风发")); !d.Won || !d.Over || d.Links != 1 {
		t.Fatalf("stumping wins %+v", d)
	}
	if err := c.EndDuel(); err != nil {
		t.Fatal(err)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != 20+1 {
		t.Errorf("purse %+v %v", w, err)
	}
}
