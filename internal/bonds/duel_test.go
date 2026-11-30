package bonds

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
)

func TestAttemptTakesFourCharacters(t *testing.T) {
	if got, why := Attempt(" 一心 一意。"); why != "" || got != "一心一意" {
		t.Errorf("got %q %q", got, why)
	}
	if _, why := Attempt("一心"); why == "" {
		t.Error("two characters played")
	}
}

func TestOnlyTheMonkeyKingDuelsBeforeJoining(t *testing.T) {
	member := func(name string, joined bool) Member {
		return Member{Companion: journey.Companion{Name: name, Unlocked: joined}}
	}
	if DuelRefusal(member("孙悟空", false)) != "" || DuelRefusal(member("猪八戒", true)) != "" {
		t.Error("a companion who may duel was refused")
	}
	if why := DuelRefusal(member("猪八戒", false)); !strings.Contains(why, "hasn't joined") {
		t.Errorf("got %q", why)
	}
}

// Misses cost lives, a hint withholds the bond, and the sixth link wins,
// paid once and saved.
func TestADuelRunsToItsEnd(t *testing.T) {
	s := storeWith(t, "cleared: {}\n")
	d := NewDuel(wukong(t, s), now)
	apply := func(turn claude.IdiomTurn, attempt string, hint bool) {
		t.Helper()
		if err := d.Apply(s, turn, attempt, hint, now); err != nil {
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
	if points, err := s.BondPoints(); err != nil || points["孙悟空"] != DuelLinks-1 {
		t.Errorf("bonds %v %v, want %d (none for the hinted link)", points, err, DuelLinks-1)
	}
	w, err := s.Wallet()
	if err != nil || w.Tongqian != DuelWinPay+DuelLinks {
		t.Errorf("purse %+v %v", w, err)
	}
	if err := d.Finish(s, now); err != nil {
		t.Fatal(err)
	}
	if again, err := s.Wallet(); err != nil || again != w {
		t.Errorf("saved twice: %+v %v", again, err)
	}
}
