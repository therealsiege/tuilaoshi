package mobile

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/milestone"
)

func TestTheJourneyLogKeepsTheDemonsAndTheLore(t *testing.T) {
	c := partyCore(t, 12)
	log := decode[journeyLog](t)(c.JourneyLog())
	if log.Tribulation < 12 || len(log.Demons) != len(journey.Bestiary()) || log.Defeated == 0 || log.Defeated == len(log.Demons) {
		t.Fatalf("at tribulation 12: %d demons, %d defeated, tribulation %d", len(log.Demons), log.Defeated, log.Tribulation)
	}
	for _, d := range log.Demons {
		if d.Portrait != "portrait-"+d.Name || d.Pinyin == "" || d.Origin == "" {
			t.Errorf("a demon without its portrait or pinyin: %+v", d)
		}
	}
	if log.Unlocked == 0 || log.Unlocked == len(log.Lore) {
		t.Fatalf("%d of %d passages unlocked", log.Unlocked, len(log.Lore))
	}
	for _, l := range log.Lore {
		if l.Unlocked != (l.Passage != "") || l.Unlocked != (l.Tribulation <= log.Tribulation) {
			t.Errorf("a passage shown or hidden wrongly: %+v", l)
		}
	}
}

// The first ask takes the journey as it is; a stage cleared after it is
// a demon vanquished, with its portrait, and then the level it brought.
func TestCelebrationsComeAsTheJourneyMovesOn(t *testing.T) {
	c := partyCore(t, 1)
	if s, err := c.Celebration(); err != nil || s != "null" {
		t.Fatalf("the first ask: %s %v", s, err)
	}
	if s, err := c.Celebration(); err != nil || s != "null" {
		t.Fatalf("nothing moved: %s %v", s, err)
	}
	if err := c.ReachStage(12); err != nil {
		t.Fatal(err)
	}
	m := decode[celebrationOut](t)(c.Celebration())
	if m.Event != "boss_defeated" || m.Portrait != "portrait-"+m.Chinese || m.Pinyin == "" || m.English == "" {
		t.Fatalf("a boss: %+v", m)
	}
	for range 4 {
		s, err := c.Celebration()
		if err != nil {
			t.Fatal(err)
		}
		if s == "null" {
			return
		}
		if m = decode[celebrationOut](t)(s, nil); m.Event == "boss_defeated" {
			t.Fatalf("celebrated twice: %+v", m)
		}
		for _, l := range m.Lines {
			if keyHint.MatchString(l) {
				t.Errorf("a Mac key in %q", l)
			}
		}
	}
	t.Error("celebrations never ran out")
}

func TestALevelCelebrationLeavesTheMacsKeysBehind(t *testing.T) {
	st := journey.State{Level: journey.LevelFor(225)}
	stage := journey.Stage{Status: journey.StageOpen}
	stage.Number = 5
	st.Stage = &stage
	m, _ := milestone.Check(milestone.Take(journey.State{Level: journey.Level{N: 9}}, 0), st, 0)
	if m == nil || m.Event != milestone.LevelUp || len(m.Lines) != 3 {
		t.Fatalf("level %+v", m)
	}
	if line := keyHint.ReplaceAllString(m.Lines[1], ""); line != "Tribulation 5 is open" {
		t.Errorf("the line read on the phone: %q", line)
	}
}

func TestRandomMixAsksEachCardInAMode(t *testing.T) {
	c := openCore(t)
	cards := decode[[]card](t)(c.MixCards(5))
	if len(cards) != 1 {
		t.Fatalf("cards %+v", cards)
	}
	if m := cards[0].Mode; m != "recognition" && m != "production" && m != "listening" {
		t.Errorf("书 has no example sentence, yet is asked in %q", m)
	}
}
