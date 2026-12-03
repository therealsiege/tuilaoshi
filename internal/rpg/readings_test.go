package rpg

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A word with several readings is answered by any one of them; the
// readings run together, or a wrong one, are not.
func TestAPinyinQuestionTakesEachReading(t *testing.T) {
	card := model.Card{ID: "characters/tan2.md", Chinese: "弹", Pinyin: "tán/dàn", English: "to play (an instrument); bullet", ReviewInterval: 30}
	b := &Battle{}
	q := b.pinyinQuestion(card, newDeck([]model.Card{card}))
	for _, typed := range []string{"tan2", "dan4", "tán", "dàn"} {
		if !q.Accepts(typed) {
			t.Errorf("%q not accepted (accepted %q)", typed, q.Accepted)
		}
	}
	for _, typed := range []string{"tan4", "tandan24", "tán/dàn"} {
		if q.Accepts(typed) {
			t.Errorf("%q accepted", typed)
		}
	}
}

// A wrong choice can't be one of the asked word's readings, and a
// character that can be read as the heard sound isn't offered as wrong.
func TestADistractorSharingAReadingCouldBeRight(t *testing.T) {
	tan := model.Card{ID: "characters/tan2.md", Chinese: "弹", Pinyin: "tán/dàn", English: "bullet"}
	dan := model.Card{ID: "characters/dan4.md", Chinese: "但", Pinyin: "dàn", English: "but"}
	ma := model.Card{ID: "characters/ma3.md", Chinese: "马", Pinyin: "mǎ", English: "horse"}
	d := newDeck([]model.Card{tan, dan, ma})
	if !couldBeRight(tan, "dàn", "pinyin", d) {
		t.Error("dàn offered as a wrong reading of 弹")
	}
	if couldBeRight(tan, "mǎ", "pinyin", d) {
		t.Error("mǎ counted as a reading of 弹")
	}
	if !couldBeRight(dan, "弹", "listening", d) {
		t.Error("弹, which can be read dàn, offered as wrong when 但's dàn is heard")
	}
	if couldBeRight(dan, "马", "listening", d) {
		t.Error("马 counted as sounding like 但")
	}
	if !sameSound("tán/dàn", "dàn") || sameSound("tán/dàn", "mǎ") || !sameSound("nǐ hǎo", "nǐhǎo") {
		t.Error("sameSound")
	}
}
