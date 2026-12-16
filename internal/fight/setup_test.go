package fight

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
)

func TestTheSettingHoldsTheDifficulty(t *testing.T) {
	store := testWiki(t, 0, 0)
	for setting, want := range map[string]rpg.Difficulty{"adaptive": rpg.Normal, "gentler": rpg.Easier, "sterner": rpg.Harder} {
		d, pct := Difficulty(store, setting)
		if d != want {
			t.Errorf("%s: %v, want %v", setting, d, want)
		}
		if pct != -1 { // no answers yet: no percentage to quote in the intro
			t.Errorf("%s with no answers: %d%%, want none", setting, pct)
		}
	}
	if g := Gauntlet(30, rpg.Harder, seeded()); len(g) != len(Gauntlet(30, rpg.Normal, seeded()))+1 {
		t.Errorf("a harder gauntlet sends one more soldier: %d", len(g))
	}
}

func TestTheJoinedPartysAbilitiesAreInPlay(t *testing.T) {
	store := testWiki(t, 0, 16) // all four have joined
	b := rpg.NewSoldierBattle(nil, journey.SoldiersAt(1)[0], 0)
	lines, err := Abilities(store, b, map[int]string{8: "", 9: "", 12: "", 16: ""}, rpg.Easier, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	e := b.Effects
	if e.Reveals != 2 || !e.FirstStrike || !e.HalfCombo || e.Shields != 1 {
		t.Errorf("effects %+v: a reveal (and the easier battle's), first strike, half combo, a shield", e)
	}
	if text := strings.Join(lines, "\n"); !strings.Contains(text, "孙悟空") || !strings.Contains(text, "Recent answers 50%") {
		t.Errorf("the intro says:\n%s", text)
	}
	if b.Player.HP != b.Player.MaxHP {
		t.Error("a battle begins at full HP, before wounds")
	}
}
