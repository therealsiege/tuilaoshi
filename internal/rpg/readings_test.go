package rpg

import (
	"slices"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestAFieldsReadingsAreSplit(t *testing.T) {
	for field, want := range map[string][]string{
		"tán/dàn": {"tán", "dàn"},
		"jiě (solve/understand) / jiè (escort) / xiè (surname)": {"jiě", "jiè", "xiè"},
		"hǎo, hào":    {"hǎo", "hào"},
		"zhǒng；zhòng": {"zhǒng", "zhòng"},
		"le or liǎo":  {"le", "liǎo"},
		"nǐ hǎo":      {"nǐ hǎo"},
		"(to) look":   {"look"},
		"":            nil,
	} {
		if got := Readings(field); !slices.Equal(got, want) {
			t.Errorf("Readings(%q) = %q, want %q", field, got, want)
		}
	}
}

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
