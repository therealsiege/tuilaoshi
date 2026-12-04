package camp

import (
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestDuelAttemptTakesFourCharacters(t *testing.T) {
	if got, ok := DuelAttempt(" 一心 一意。"); !ok || got != "一心一意" {
		t.Errorf("got %q %v", got, ok)
	}
	if _, ok := DuelAttempt("一心"); ok {
		t.Error("two characters played")
	}
}

func TestOnlyTheMonkeyKingDuelsBeforeJoining(t *testing.T) {
	if CanDuel("孙悟空", false) != nil || CanDuel("猪八戒", true) != nil {
		t.Error("a companion who may duel was refused")
	}
	if err := CanDuel("猪八戒", false); err == nil || !strings.Contains(err.Error(), "hasn't joined") {
		t.Errorf("got %v", err)
	}
}

// Misses cost lives, a hint withholds the bond, and the sixth link wins,
// paid once and saved.
func TestADuelRunsToItsEnd(t *testing.T) {
	store := wiki.NewStore(t.TempDir())
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	d := NewDuel("孙悟空", now)
	apply := func(turn claude.IdiomTurn, attempt string, hint bool) {
		t.Helper()
		if err := d.Apply(store, turn, attempt, hint, now); err != nil {
			t.Fatal(err)
		}
	}
	link := func(n int) claude.Idiom { return claude.Idiom{Text: strings.Repeat(string(rune('甲'+n)), 4)} }
	apply(claude.IdiomTurn{Valid: true, Reply: link(0)}, "", false)
	if len(d.Chain) != 1 || d.Last != link(0) {
		t.Fatalf("opening %+v", d)
	}
	apply(claude.IdiomTurn{Valid: false, Note: "no"}, "乱七八糟", false)
	if d.Lives != DuelLives-1 || d.Note != "no" || d.Over {
		t.Fatalf("a miss %+v", d)
	}
	apply(claude.IdiomTurn{Reply: link(1)}, "", true)
	if d.Hint == nil {
		t.Fatal("no hint kept")
	}
	for i := 1; i <= DuelLinks; i++ {
		apply(claude.IdiomTurn{Valid: true, Played: link(10 + i), Reply: link(20 + i)}, "", false)
	}
	if !d.Won || !d.Over || d.Links != DuelLinks || d.Hint != nil {
		t.Fatalf("after six links %+v", d)
	}
	if bonds, err := store.BondPoints(); err != nil || bonds["孙悟空"] != DuelLinks-1 {
		t.Errorf("bonds %v %v, want %d (none for the hinted link)", bonds, err, DuelLinks-1)
	}
	if w, err := store.Wallet(); err != nil || w.Tongqian != DuelWinPay+DuelLinks {
		t.Errorf("purse %+v %v", w, err)
	}
	if len(d.Met) != 0 || len(d.Session.Items) != 0 {
		t.Errorf("not saved: %+v", d)
	}
}

func TestChatText(t *testing.T) {
	if s, err := ChatText("  你好 "); err != nil || s != "你好" {
		t.Errorf("got %q %v", s, err)
	}
	if _, err := ChatText(" "); err == nil {
		t.Error("an empty message passed")
	}
	if _, err := ChatText(strings.Repeat("好", ChatLimit+1)); err == nil {
		t.Error("a long message passed")
	}
	if ChatHistory([]claude.ChatMessage{{Role: "user"}, {Role: "assistant"}}) != nil || ChatHistory([]claude.ChatMessage{{Role: "assistant"}}) == nil {
		t.Error("history turns misread")
	}
}

func TestSpokenChinese(t *testing.T) {
	got := SpokenChinese("Good! 你好吗？ (nǐ hǎo ma) means how are you. 我 is me. 很好。")
	if got != "你好吗？。很好。" {
		t.Errorf("got %q", got)
	}
}
