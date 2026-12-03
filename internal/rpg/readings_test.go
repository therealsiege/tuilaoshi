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
