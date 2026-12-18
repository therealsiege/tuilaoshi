package mobile

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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

type duelJSON struct {
	With  string   `json:"with"`
	Chain []string `json:"chain"`
	Last  struct {
		Text, Pinyin, Meaning string
	} `json:"last"`
	Lives int    `json:"lives"`
	Links int    `json:"links"`
	Won   bool   `json:"won"`
	Over  bool   `json:"over"`
	Note  string `json:"note"`
}

func TestSparringIsAnIdiomDuel(t *testing.T) {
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
		if p.Name == "猪八戒" && (p.Joined || p.Why == "") {
			t.Errorf("八戒 before joining: %+v", p)
		}
	}
	if !monkey {
		t.Fatalf("孙悟空 should always duel: %+v", ps)
	}
	if _, err := c.SparStart("https://example.invalid", "tok", "猪八戒"); err == nil || !strings.Contains(err.Error(), "hasn't joined") {
		t.Errorf("八戒 dueled: %v", err)
	}

	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: no\nNOTE: Not a real idiom.\nPLAYED: none\nREPLY: none",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	d := decode[duelJSON](t)(start, err)
	if d.Last.Text != "一心一意" || d.Last.Pinyin != "yī xīn yī yì" || d.Lives != 3 {
		t.Fatalf("opening %+v", d)
	}
	if _, err := c.SparPlay(srv.URL, "tok", start, "意思"); err == nil || len(srv.Requests()) != 1 {
		t.Errorf("a two-character idiom was played: %v", err)
	}
	miss, err := c.SparPlay(srv.URL, "tok", start, "意思意思")
	if d = decode[duelJSON](t)(miss, err); d.Lives != 2 || d.Note != "Not a real idiom." {
		t.Fatalf("a miss %+v", d)
	}
	won, err := c.SparPlay(srv.URL, "tok", miss, "意气风发")
	if d = decode[duelJSON](t)(won, err); !d.Won || !d.Over || d.Links != 1 {
		t.Fatalf("stumping wins %+v", d)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != 20+1 {
		t.Errorf("purse %+v %v", w, err)
	}
	if _, err := c.SparPlay(srv.URL, "tok", won, "发扬光大"); err == nil {
		t.Error("played on after the end")
	}
	if err := c.SparEnd(won); err != nil {
		t.Error(err)
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != 21 {
		t.Errorf("paid twice: %+v %v", w, err)
	}
}

// Leaving a duel while the referee thinks (SparEnd on the duel the move
// was asked of) saves it then; the move's late answer is dropped, not
// saved and paid as well.
func TestAMoveAnsweredAfterTheDuelWasLeftIsDropped(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SparEnd(start); err != nil {
		t.Fatal(err)
	}
	before, err := c.store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	if d, err := c.SparPlay(srv.URL, "tok", start, "意气风发"); err == nil {
		t.Errorf("a move on a duel that was left: %s", d)
	}
	if w, err := c.store.Wallet(); err != nil || w != before {
		t.Errorf("a duel that was left paid: %+v, was %+v (%v)", w, before, err)
	}
	if n := len(srv.Requests()); n != 1 {
		t.Errorf("%d calls to the referee", n)
	}
}

// A move that finished the duel saved it; SparEnd on the duel as it was
// before the move (the screen left as the answer came) saves nothing more.
func TestADuelFinishedByAMoveIsntSavedAgainOnLeaving(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: no\nNOTE: Not a real idiom.\nPLAYED: none\nREPLY: none",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	miss, err := c.SparPlay(srv.URL, "tok", start, "意思意思")
	if err != nil {
		t.Fatal(err)
	}
	if d := decode[duelJSON](t)(c.SparPlay(srv.URL, "tok", miss, "意气风发")); !d.Over {
		t.Fatalf("the duel should be won: %+v", d)
	}
	if err := c.SparEnd(miss); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(filepath.Join(c.progress, "pages", "sessions"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d sessions saved (%v)", len(files), err)
	}
}

// blockSparSessions puts a file where the sessions folder goes, so a duel's
// session can't be saved until the returned func takes it away.
func blockSparSessions(t *testing.T, c *Core) func() {
	t.Helper()
	dir := filepath.Join(c.progress, "pages", "sessions")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
	}
}

func sparSessions(t *testing.T, c *Core) int {
	t.Helper()
	files, err := os.ReadDir(filepath.Join(c.progress, "pages", "sessions"))
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

// A duel left early whose save fails is saved by the next SparEnd, once.
func TestADuelLeftEarlyThatCouldntBeSavedIsSavedAgain(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: 发扬光大 | fā yáng guāng dà | to carry forward")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	linked, err := c.SparPlay(srv.URL, "tok", start, "意气风发")
	if err != nil {
		t.Fatal(err)
	}
	unblock := blockSparSessions(t, c)
	if err := c.SparEnd(linked); err == nil {
		t.Fatal("a duel that couldn't be saved said it was")
	}
	if err := c.SparEnd(linked); err == nil {
		t.Fatal("tried again while it still can't be saved, and said it was")
	}
	unblock()
	if err := c.SparEnd(linked); err != nil {
		t.Fatal(err)
	}
	if err := c.SparEnd(linked); err != nil {
		t.Fatal(err)
	}
	if n := sparSessions(t, c); n != 1 {
		t.Errorf("%d sessions saved", n)
	}
	if page, err := c.store.ReadPage("private/vocabulary/chengyu-duels.md"); err != nil || !strings.Contains(page.Body, "意气风发") {
		t.Errorf("the idioms met weren't saved: %v", err)
	}
}

// A move that wins the duel when it can't be saved shows the win and the
// failure; leaving saves it then, and pays the win once.
func TestADuelWonThatCouldntBeSavedIsSavedOnLeaving(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: none")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	before, err := c.store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	unblock := blockSparSessions(t, c)
	type wonJSON struct {
		duelJSON
		SaveError string `json:"saveError"`
	}
	wonText, err := c.SparPlay(srv.URL, "tok", start, "意气风发")
	won := decode[wonJSON](t)(wonText, err)
	if !won.Won || !won.Over || won.SaveError == "" {
		t.Fatalf("a win that can't be saved: %+v", won)
	}
	unblock()
	again, err := c.SparPlay(srv.URL, "tok", start, "意气风发")
	if err == nil {
		t.Fatalf("played the winning move twice: %s", again)
	}
	if err := c.SparEnd(wonText); err != nil {
		t.Fatal(err)
	}
	paid, err := c.store.Wallet()
	if err != nil || paid.Tongqian < before.Tongqian+20 {
		t.Fatalf("the win wasn't paid: %+v, was %+v (%v)", paid, before, err)
	}
	if err := c.SparEnd(wonText); err != nil {
		t.Fatal(err)
	}
	if w, err := c.store.Wallet(); err != nil || w != paid {
		t.Errorf("paid again: %+v, was %+v (%v)", w, paid, err)
	}
	if n := sparSessions(t, c); n != 1 {
		t.Errorf("%d sessions saved", n)
	}
}

// A duel that still owes a save is saved before the next one starts.
func TestTheNextDuelSavesOneThatCouldntBeSaved(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: 发扬光大 | fā yáng guāng dà | to carry forward",
		"VALID: yes\nNOTE: Start with 大.\nPLAYED: none\nREPLY: 大公无私 | dà gōng wú sī | selfless")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	linked, err := c.SparPlay(srv.URL, "tok", start, "意气风发")
	if err != nil {
		t.Fatal(err)
	}
	unblock := blockSparSessions(t, c)
	if err := c.SparEnd(linked); err == nil {
		t.Fatal("a duel that couldn't be saved said it was")
	}
	unblock()
	if _, err := c.SparStart(srv.URL, "tok", "孙悟空"); err != nil {
		t.Fatal(err)
	}
	if n := sparSessions(t, c); n != 1 {
		t.Errorf("%d sessions saved", n)
	}
}

// A duel whose session file is written but whose pay can't be saved keeps
// one session file when it is saved again, not a second.
func TestADuelSavedAgainAfterItsPayFailedLogsOneSession(t *testing.T) {
	c := openCore(t)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: Start with 意.\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: Good.\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: 发扬光大 | fā yáng guāng dà | to carry forward")
	start, err := c.SparStart(srv.URL, "tok", "孙悟空")
	if err != nil {
		t.Fatal(err)
	}
	linked, err := c.SparPlay(srv.URL, "tok", start, "意气风发")
	if err != nil {
		t.Fatal(err)
	}
	run := onProgress(t, c)
	for _, op := range []string{"INSERT", "UPDATE"} {
		run(`CREATE TRIGGER pay_` + op + ` BEFORE ` + op + ` ON docs WHEN NEW.name = 'journey.yaml' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	}
	if err := c.SparEnd(linked); err == nil {
		t.Fatal("a duel whose pay couldn't be saved said it was")
	}
	for _, op := range []string{"INSERT", "UPDATE"} {
		run(`DROP TRIGGER pay_` + op)
	}
	if err := c.SparEnd(linked); err != nil {
		t.Fatal(err)
	}
	if n := sparSessions(t, c); n != 1 {
		t.Errorf("%d sessions saved, want 1", n)
	}
}
