package rpg

import (
	"slices"
	"strings"
	"testing"
)

func TestDifficultyFollowsRecentAccuracy(t *testing.T) {
	for _, c := range []struct {
		right, answered int
		want            Difficulty
	}{
		{5, 10, Normal}, {30, 60, Easier}, {48, 60, Normal}, {57, 60, Harder},
		{29, 32, Harder}, // 90.6% is over 90, though it rounds down to 90
		{27, 30, Normal}, // exactly 90% isn't over it
		{22, 32, Easier}, // 68.75% is under 70
		{14, 20, Normal}, // exactly 70% isn't under it
		{19, 19, Normal}, // too few to adapt
	} {
		if got := DifficultyFor(c.right, c.answered); got != c.want {
			t.Errorf("%d right of %d: %d, want %d", c.right, c.answered, got, c.want)
		}
	}
}

func TestSaysWhatSetTheDifficulty(t *testing.T) {
	for _, c := range []struct {
		d    Difficulty
		pct  int
		want string
	}{
		{Easier, 62, "Recent answers 62% right: recognition"},
		{Harder, 95, "Recent answers 95% right: more writing"},
		{Easier, -1, "Gentler battles, as set: recognition"},
		{Harder, -1, "Sterner battles, as set: more writing"},
	} {
		if got := c.d.Says(c.pct); !strings.HasPrefix(got, c.want) {
			t.Errorf("%d at %d: %q, want it to start %q", c.d, c.pct, got, c.want)
		}
	}
	if got := Normal.Says(-1); got != "" {
		t.Errorf("normal says %q", got)
	}
}

func TestTuneShiftsTheQuestionMix(t *testing.T) {
	all := []string{"meaning", "pinyin", "write", "listening"}
	if got := Easier.tune(all); slices.Contains(got, "write") || slices.Contains(got, "listening") || len(got) != 2 {
		t.Errorf("easier: %v", got)
	}
	if got := Easier.tune([]string{"order"}); !slices.Equal(got, []string{"order"}) {
		t.Errorf("easier with only production kinds should keep them: %v", got)
	}
	if got := Harder.tune(all); len(got) != 6 {
		t.Errorf("harder should offer production kinds twice: %v", got)
	}
	if got := Normal.tune(all); !slices.Equal(got, all) {
		t.Errorf("normal changed the mix: %v", got)
	}
}
