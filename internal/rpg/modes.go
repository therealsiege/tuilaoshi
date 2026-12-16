package rpg

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// Answer modes, as the phone asks: by how well the word is known. A word
// still being learned is picked from four; a known one has its pinyin
// typed; a boss has the character written (typed for now: handwriting
// comes later).
const (
	ModeChoose = "choose"
	ModePinyin = "pinyin"
	ModeWrite  = "write"
	ModeTiles  = "tiles" // a sentence laid from its words: a boss's grammar phase
)

// typedPinyin is the category of a question answered by typing the
// word's pinyin.
const typedPinyin = "type_pinyin"

// KnownInterval is the review interval, in days, from which a word is
// known well enough to type its pinyin rather than pick it.
const KnownInterval = HardInterval

// ModeFor is how a question about c is answered: written against a boss,
// its pinyin typed once known, otherwise picked from four.
func ModeFor(c model.Card, boss bool) string {
	switch {
	case boss && c.Chinese != "" && c.Pinyin != "" && c.English != "":
		return ModeWrite
	case c.ReviewInterval >= KnownInterval && c.Chinese != "" && c.Pinyin != "":
		return ModePinyin
	}
	return ModeChoose
}

// Mode is how q is answered: ModeChoose, ModePinyin, ModeWrite or ModeTiles.
func (q *CombatQuestion) Mode() string {
	switch q.Category {
	case "write":
		return ModeWrite
	case typedPinyin:
		return ModePinyin
	case "grammar", "order":
		return ModeTiles
	}
	return ModeChoose
}

// Ask creates the next question by the answer modes (see ModeFor), from
// the words that most need practice, or nil when no card makes one. The
// Mac asks by GenerateQuestion, which mixes every kind.
func (b *Battle) Ask(cards []model.Card, boss bool) *CombatQuestion {
	d := newDeck(filterUsableCards(cards))
	if len(d.cards) == 0 {
		return nil
	}
	var best *CombatQuestion
	for i := 0; i < questionAttempts; i++ {
		card := pickTarget(d.cards, clock())
		q := b.askAs(card, d, ModeFor(card, boss))
		if q == nil {
			continue
		}
		if best == nil || completeness(q) > completeness(best) {
			best = q
		}
		if completeness(best) == distractorCount+1 {
			break
		}
	}
	if best == nil {
		best = b.anyAsk(d, boss)
	}
	if best != nil {
		best.Hints = b.meaningHints(best.Card.Chinese)
	}
	return best
}

// anyAsk tries every card in its mode, and a card to choose in every
// category, so a question that can be formed isn't missed by Ask's random
// tries (#597).
func (b *Battle) anyAsk(d deck, boss bool) *CombatQuestion {
	for _, i := range rand.Perm(len(d.cards)) {
		card := d.cards[i]
		mode := ModeFor(card, boss)
		if mode != ModeChoose {
			if q := b.askAs(card, d, mode); q != nil {
				return q
			}
			continue
		}
		cats := b.chooseCategories(card)
		for _, j := range rand.Perm(len(cats)) {
			if q := b.questionAs(card, d, cats[j]); q != nil {
				return q
			}
		}
	}
	return nil
}

// askAs builds a question about card answered in mode.
func (b *Battle) askAs(card model.Card, d deck, mode string) *CombatQuestion {
	switch mode {
	case ModeWrite:
		return b.questionAs(card, d, "write")
	case ModePinyin:
		return b.pinyinQuestion(card, d)
	}
	categories := b.chooseCategories(card)
	if len(categories) == 0 {
		return nil
	}
	return b.questionAs(card, d, categories[rand.Intn(len(categories))])
}

// chooseCategories lists the kinds of question card can be picked from
// four as.
func (b *Battle) chooseCategories(card model.Card) []string {
	categories := availableCategories(card)
	if b.Effects.HidePinyin {
		categories = slices.DeleteFunc(categories, func(c string) bool { return c == "pinyin" || c == "character" })
	}
	return categories
}

// pinyinQuestion asks for card's pinyin, typed with tone numbers or marks;
// any reading a card gives the word is right.
func (b *Battle) pinyinQuestion(card model.Card, d deck) *CombatQuestion {
	var accepted []string
	for _, c := range append(d.byChinese[card.Chinese], card) {
		for _, r := range pinyin.Readings(c.Pinyin) {
			if !slices.Contains(accepted, r) {
				accepted = append(accepted, r)
			}
		}
	}
	return &CombatQuestion{
		Prompt:   fmt.Sprintf("Type the pinyin for %s, with tone numbers (ni3 hao3)", card.Chinese),
		Category: typedPinyin,
		Damage:   b.damage() + writeBonus,
		Chinese:  card.Chinese,
		Pinyin:   card.Pinyin,
		English:  card.English,
		Card:     card,
		Accepted: accepted,
	}
}

// toneMarks maps each tone-marked vowel to its plain vowel and tone.
var toneMarks = func() map[rune][2]rune {
	m := map[rune][2]rune{}
	for tone, vowels := range []string{"āēīōūǖ", "áéíóúǘ", "ǎěǐǒǔǚ", "àèìòùǜ"} {
		for i, v := range []rune(vowels) {
			m[v] = [2]rune{rune("aeiouv"[i]), rune('1' + tone)}
		}
	}
	return m
}()

// PinyinKey makes typed pinyin comparable: its letters (ü, u: or v as v)
// and its tones in order, whether marked (shū) or numbered (shu1),
// ignoring case, spaces and the neutral tone.
func PinyinKey(s string) string {
	var letters, tones strings.Builder
	for _, r := range strings.ReplaceAll(strings.ToLower(s), "u:", "v") {
		if m, ok := toneMarks[r]; ok {
			letters.WriteRune(m[0])
			tones.WriteRune(m[1])
			continue
		}
		switch {
		case r == 'ü':
			letters.WriteRune('v')
		case r >= 'a' && r <= 'z':
			letters.WriteRune(r)
		case r >= '1' && r <= '4':
			tones.WriteRune(r)
		}
	}
	return letters.String() + "|" + tones.String()
}
