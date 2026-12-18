package mobile

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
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
	if err != nil || w.Tongqian != 20 {
		t.Errorf("the win's copper alone, the hinted idiom none: %+v %v", w, err)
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

// A talk is built around the words being reviewed, not cards that only
// have an interval in their page's frontmatter (#633).
func TestATalkPractisesTheWordsBeingStudied(t *testing.T) {
	c := partyCore(t, 20)
	now := time.Now()
	deck, err := c.store.Deck(now)
	if err != nil {
		t.Fatal(err)
	}
	studied := map[string]bool{}
	for _, card := range deck {
		if !card.New || len(studied) == 3 {
			continue // the stages reached marked the rest known, well spaced
		}
		if err := c.store.RecordReview(&card, model.DiffGood, now); err != nil {
			t.Fatal(err)
		}
		studied[card.Chinese] = true
	}
	for range 5 {
		srv := claudetest.New(t, "小兄弟，今天走了多少路？\nBOND: 0")
		tk := must[talkView](t)(c.StartTalk(srv.URL, "tok", "孙悟空"))
		c.EndTalk()
		for _, w := range tk.Words {
			if !studied[w.Chinese] {
				t.Fatalf("talk words %+v, want only the studied %v", tk.Words, studied)
			}
		}
	}
}

// blockSessions makes saving a session fail until the func returned is
// called: a file stands where the sessions folder goes.
func blockSessions(t *testing.T, c *Core) func() {
	t.Helper()
	root := c.store.Pages
	if root == "" {
		root = c.store.Dir
	}
	dir := filepath.Join(root, "sessions")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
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

func TestADuelThatCantBeSavedCanBeEndedAgain(t *testing.T) {
	c := partyCore(t, 1)
	srv := claudetest.New(t,
		"VALID: yes\nNOTE: none\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly",
		"VALID: yes\nNOTE: none\nPLAYED: 意气风发 | yì qì fēng fā | high-spirited\nREPLY: 发扬光大 | fā yáng guāng dà | to carry forward",
		"VALID: yes\nNOTE: none\nPLAYED: none\nREPLY: 一心一意 | yī xīn yī yì | wholeheartedly")
	must[duelView](t)(c.StartDuel(srv.URL, "tok", "孙悟空"))
	must[duelView](t)(c.DuelPlay(srv.URL, "tok", "意气风发"))
	unblock := blockSessions(t, c)
	if err := c.EndDuel(); err == nil {
		t.Fatal("ending an unsaved duel says nothing")
	}
	if _, err := c.StartDuel(srv.URL, "tok", "孙悟空"); err == nil {
		t.Error("a new duel takes an unsaved one's place")
	}
	unblock()
	for range 2 { // a second End saves nothing more
		if err := c.EndDuel(); err != nil {
			t.Fatal(err)
		}
	}
	if w, err := c.store.Wallet(); err != nil || w.Tongqian != 1 {
		t.Errorf("the idiom's copper, once: %+v %v", w, err)
	}
}

func TestAForgeRoundThatCantBeSavedCanBeEndedAgain(t *testing.T) {
	c := partyCore(t, 1)
	var lines []string
	for i := range journey.TribulationAt(20).Unlock + 6 {
		lines = append(lines, string(rune(0x4E00+i))+" 口 木")
	}
	srv := claudetest.New(t, strings.Join(lines, "\n"))
	f := must[forgeView](t)(c.StartForge(srv.URL, "tok"))
	for _, part := range []string{"口", "木"} {
		for i, p := range f.Tray {
			if p == part {
				must[forgeView](t)(c.ForgePick(i))
			}
		}
	}
	if f = must[forgeView](t)(c.ForgeStrike()); !f.Right {
		t.Fatalf("forged: %+v", f)
	}
	unblock := blockSessions(t, c)
	if err := c.EndForge(); err == nil {
		t.Fatal("ending an unsaved round says nothing")
	}
	unblock()
	for range 2 {
		if err := c.EndForge(); err != nil {
			t.Fatal(err)
		}
	}
	w, err := c.store.Wallet()
	mats, merr := c.store.Materials()
	if err != nil || merr != nil || w.Tongqian != 1 || len(mats) != 1 {
		t.Errorf("the copper and the material, once: %+v %v (%v %v)", w, mats, err, merr)
	}
}
