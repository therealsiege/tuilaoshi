package bonds

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

var now = time.Date(2026, 11, 23, 9, 0, 0, 0, time.Local)

func storeWith(t *testing.T, journeyYAML string) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "journey.yaml"), []byte(journeyYAML), 0644); err != nil {
		t.Fatal(err)
	}
	return wiki.NewStore(dir)
}

func wukong(t *testing.T, s *wiki.Store) Member {
	t.Helper()
	members, err := Members(s)
	if err != nil {
		t.Fatal(err)
	}
	m := Find(members, "孙悟空")
	if m == nil || len(members) != 4 {
		t.Fatalf("the party: %+v", members)
	}
	return *m
}

func TestScenesOpenByRankOnceJoined(t *testing.T) {
	m := wukong(t, storeWith(t, "cleared: {8: \"2026-11-01\"}\nbonds: {孙悟空: 6}\n"))
	if !m.Unlocked || m.Points != 6 || m.Rank() != 1 || m.Upgraded() {
		t.Fatalf("Wukong at 6 points: %+v rank %d", m.Companion, m.Rank())
	}
	if ok, why := SceneOpen(m, 0); !ok || why != "" {
		t.Errorf("scene 1 at 同行: %v %q", ok, why)
	}
	if ok, why := SceneOpen(m, 1); ok || !strings.Contains(why, "信任") {
		t.Errorf("scene 2 at 同行: %v %q", ok, why)
	}
	if ok, why := SceneOpen(m, 9); ok || why != "" {
		t.Errorf("no scene 10: %v %q", ok, why)
	}

	fresh := wukong(t, storeWith(t, "cleared: {}\n"))
	if ok, why := SceneOpen(fresh, 0); ok || !strings.Contains(why, "hasn't joined") {
		t.Errorf("before he joins: %v %q", ok, why)
	}
	if TalkRefusal(fresh) == "" || DuelRefusal(fresh) != "" {
		t.Errorf("before he joins Wukong duels but doesn't talk: %q %q", TalkRefusal(fresh), DuelRefusal(fresh))
	}
}

func TestATalkRaisesTheBond(t *testing.T) {
	s := storeWith(t, "cleared: {8: \"2026-11-01\"}\n")
	tk := CompanionTalk(wukong(t, s), nil)
	if !strings.Contains(tk.System, "孙悟空") {
		t.Fatal("the talk isn't in Wukong's voice")
	}
	if before := tk.Say(journey.TalkOpener); len(before) != 0 {
		t.Fatalf("history before the opener: %v", before)
	}
	if note, err := tk.Heard(s, "小兄弟，今天走了多少路？\nBOND: 0", now); err != nil || note != "" {
		t.Fatalf("the opener: %q %v", note, err)
	}
	tk.Say("我们走了很远")
	tk.Failed()
	if len(tk.Shown()) != 1 {
		t.Fatalf("a failed message is taken back: %v", tk.Shown())
	}
	tk.Say("我们走了很远")
	note, err := tk.Heard(s, "不错！\nBOND: 2", now)
	points, perr := s.BondPoints()
	if err != nil || perr != nil || points["孙悟空"] != 2 || tk.Gained != 2 || note != "Bond +2 with 孙悟空" {
		t.Fatalf("a good reply: %q %v %v %v", note, err, points, perr)
	}
	if shown := tk.Shown(); len(shown) != 3 || shown[2].Content != "不错！" {
		t.Errorf("the talk as shown: %+v", shown)
	}
}

func TestADuelIsWonByStumpingTheCompanion(t *testing.T) {
	s := storeWith(t, "cleared: {}\n")
	d := NewDuel(wukong(t, s), now)
	if _, why := Attempt("abc意思"); why == "" {
		t.Error("two characters aren't an idiom")
	}
	steps := []struct {
		turn    claude.IdiomTurn
		attempt string
		hint    bool
	}{
		{claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}}, "", false},
		{claude.IdiomTurn{Valid: false, Note: "Not a real idiom."}, "意思意思", false},
		{claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: "意气风发", Pinyin: "yì qì fēng fā", Meaning: "high-spirited"}}, "", true},
		{claude.IdiomTurn{Valid: true, Played: claude.Idiom{Text: "意气风发"}}, "意气风发", false},
	}
	for _, st := range steps {
		if err := d.Apply(s, st.turn, st.attempt, st.hint, now); err != nil {
			t.Fatal(err)
		}
	}
	if !d.Won || !d.Over || d.Lives != DuelLives-1 || d.Links != 1 || d.Hint != nil || len(d.Chain) != 2 {
		t.Fatalf("after stumping him: %+v", d)
	}
	if err := d.Finish(s, now); err != nil {
		t.Fatal(err)
	}
	w, err := s.Wallet()
	points, perr := s.BondPoints()
	if err != nil || perr != nil || w.Tongqian != DuelWinPay+1 || points["孙悟空"] != 0 {
		t.Errorf("the win pays once (and the session's fresh idiom), a hinted link no bond: %+v %v %v %v", w, points, err, perr)
	}
}

func TestAttemptTakesTheFourHanCharacters(t *testing.T) {
	if got, why := Attempt(" 一心 一意。"); why != "" || got != "一心一意" {
		t.Errorf("got %q %q", got, why)
	}
	if _, why := Attempt("一心"); why == "" {
		t.Error("two characters played")
	}
}
