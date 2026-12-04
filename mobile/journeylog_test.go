package mobile

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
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
