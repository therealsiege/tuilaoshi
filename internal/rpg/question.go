package rpg

import (
	"fmt"
	"math/rand"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// CombatQuestion is a multiple-choice question generated from wiki cards.
type CombatQuestion struct {
	Prompt   string     // the question text (e.g. "What does 书 mean?")
	Choices  []string   // 4-5 answer options
	Correct  int        // index of correct answer
	Category string     // "reading", "meaning", "pinyin", "character", "listening", "write", "order", "type_pinyin" or "grammar" (see Mode)
	Damage   int        // damage dealt on correct answer
	Chinese  string     // the Chinese text being tested
	Pinyin   string     // pinyin of the tested item
	English  string     // meaning of the tested item
	Card     model.Card // the card being tested, for saving the result
	Accepted []string   // typed answers a "write" question takes
	Pieces   []string   // shuffled words an "order" question is built from
	Hints    []string   // how the word's characters carry its meaning, e.g. "灯 ← 火 (fire)"
}

// CorrectAnswer returns the text of the correct choice, or the word itself
// for a typed question.
func (q *CombatQuestion) CorrectAnswer() string {
	switch {
	case q.Category == typedPinyin:
		return q.Pinyin
	case q.written() || q.Category == "order":
		return q.Chinese
	}
	return q.Choices[q.Correct]
}

// Accepts reports whether a typed answer is right.
func (q *CombatQuestion) Accepts(text string) bool {
	text = model.TrimAnswer(text)
	for _, a := range q.Accepted {
		if text != "" && text == model.TrimAnswer(a) || q.Category == typedPinyin && text != "" && PinyinKey(text) == PinyinKey(a) {
			return true
		}
	}
	return false
}

// written reports whether q is answered by typing rather than choosing.
func (q *CombatQuestion) written() bool { return q.Category == "write" }

const (
	// distractorCount is how many wrong choices a full question offers.
	distractorCount = 3
	// questionAttempts limits how many cards are tried to build a full question.
	questionAttempts = 12
)

// parenthetical matches glosses like "(to) look" so they compare as "look".
var parenthetical = regexp.MustCompile(`\([^)]*\)`)

// GenerateQuestion creates a new combat question from the available cards. It
// prefers a question with a full set of choices, and returns nil when no card
// has an unambiguous wrong answer.
func (b *Battle) GenerateQuestion(cards []model.Card) *CombatQuestion {
	d := newDeck(filterUsableCards(cards))
	if len(d.cards) == 0 {
		return nil
	}

	var best *CombatQuestion
	for i := 0; i < questionAttempts; i++ {
		q := b.buildQuestion(pickTarget(d.cards, clock()), d)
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
		best = b.anyQuestion(d)
	}
	if best != nil {
		best.Hints = b.meaningHints(best.Card.Chinese)
	}
	return best
}

// anyQuestion tries every card in every category it can be asked in, so a
// question that can be formed isn't missed by the random tries (#597).
func (b *Battle) anyQuestion(d deck) *CombatQuestion {
	for _, i := range rand.Perm(len(d.cards)) {
		cats := b.categories(d.cards[i])
		for _, j := range rand.Perm(len(cats)) {
			if q := b.questionAs(d.cards[i], d, cats[j]); q != nil {
				return q
			}
		}
	}
	return nil
}

// completeness ranks questions: a typed question needs no choices, so it is
// always complete.
func completeness(q *CombatQuestion) int {
	if q.written() || q.Category == "order" || q.Category == typedPinyin {
		return distractorCount + 1
	}
	return len(q.Choices)
}

// buildQuestion creates a question testing card, or nil if no valid wrong
// answers exist for the category chosen.
func (b *Battle) buildQuestion(card model.Card, d deck) *CombatQuestion {
	categories := b.categories(card)
	if len(categories) == 0 {
		return nil
	}
	return b.questionAs(card, d, categories[rand.Intn(len(categories))])
}

// categories lists the kinds of question card can be asked as in this
// battle.
func (b *Battle) categories(card model.Card) []string {
	categories := availableCategories(card)
	if b.Listening && card.Chinese != "" && card.Pinyin != "" {
		categories = append(categories, "listening")
	}
	if b.Writing && card.Chinese != "" && card.Pinyin != "" && card.English != "" {
		categories = append(categories, "write")
	}
	if len(card.Examples) > 0 {
		categories = append(categories, "order")
	}
	if b.Effects.HidePinyin {
		categories = slices.DeleteFunc(categories, func(c string) bool { return c == "pinyin" || c == "character" })
	}
	return b.Difficulty.tune(categories)
}

// MeaningQuestion asks what card means, with wrong answers drawn from pool,
// or returns nil when pool has no unambiguous wrong answer. Assessments use
// it outside battles.
func MeaningQuestion(card model.Card, pool []model.Card) *CombatQuestion {
	if card.Chinese == "" || card.English == "" {
		return nil
	}
	return (&Battle{}).questionAs(card, newDeck(filterUsableCards(pool)), "meaning")
}

// questionAs builds a question of the given category about card.
func (b *Battle) questionAs(card model.Card, d deck, category string) *CombatQuestion {
	var prompt, correctAnswer string
	switch category {
	case "meaning":
		prompt = fmt.Sprintf("What does %s mean?", card.Chinese)
		correctAnswer = card.English
	case "pinyin":
		prompt = fmt.Sprintf("What is the pinyin for %s?", card.Chinese)
		correctAnswer = card.Pinyin
	case "reading":
		prompt = fmt.Sprintf("Which Chinese word means \"%s\"?", card.English)
		correctAnswer = card.Chinese
	case "character":
		prompt = fmt.Sprintf("Which character is pronounced %s?", card.Pinyin)
		correctAnswer = card.Chinese
	case "listening": // the character question, spoken instead of shown
		prompt = "Which word did you hear? (r replays)"
		correctAnswer = card.Chinese
	case "order":
		return b.orderQuestion(card, d)
	case "write":
		return &CombatQuestion{
			Prompt:   b.writePrompt(card),
			Category: category,
			Damage:   b.damage() + writeBonus,
			Chinese:  card.Chinese,
			Pinyin:   card.Pinyin,
			English:  card.English,
			Card:     card,
			Accepted: acceptedWritings(card, d),
		}
	}

	distractors := generateDistractors(card, d, category, distractorCount, b.Effects.LookAlike)
	if len(distractors) == 0 {
		return nil
	}

	choices := make([]string, 0, len(distractors)+1)
	choices = append(choices, correctAnswer)
	choices = append(choices, distractors...)

	// Shuffle choices.
	rand.Shuffle(len(choices), func(i, j int) {
		choices[i], choices[j] = choices[j], choices[i]
	})

	correctIdx := 0
	for i, c := range choices {
		if c == correctAnswer {
			correctIdx = i
			break
		}
	}

	damage := b.damage()

	return &CombatQuestion{
		Prompt:   prompt,
		Choices:  choices,
		Correct:  correctIdx,
		Category: category,
		Damage:   damage,
		Chinese:  card.Chinese,
		Pinyin:   card.Pinyin,
		English:  card.English,
		Card:     card,
	}
}

// filterUsableCards returns cards that have enough data for question generation.
func filterUsableCards(cards []model.Card) []model.Card {
	var usable []model.Card
	for _, c := range cards {
		if c.Chinese != "" && (c.English != "" || c.Pinyin != "") {
			usable = append(usable, c)
		}
	}
	return usable
}

// availableCategories returns the question categories a card can support.
func availableCategories(card model.Card) []string {
	var cats []string
	if card.Chinese != "" && card.English != "" {
		cats = append(cats, "meaning")
		cats = append(cats, "reading")
	}
	if card.Chinese != "" && card.Pinyin != "" {
		cats = append(cats, "pinyin")
		cats = append(cats, "character")
	}
	return cats
}

// deck holds the usable cards and every card teaching each word, since one
// word can appear on several pages or have several readings (调 tiáo/diào).
type deck struct {
	cards     []model.Card
	byChinese map[string][]model.Card
	known     map[string]bool // every word in the deck, for segmenting sentences
}

func newDeck(cards []model.Card) deck {
	d := deck{cards: cards, byChinese: map[string][]model.Card{}, known: map[string]bool{}}
	for _, c := range cards {
		d.byChinese[c.Chinese] = append(d.byChinese[c.Chinese], c)
		d.known[c.Chinese] = true
	}
	return d
}

// generateDistractors picks wrong answers from other cards for a given
// question category. It returns up to count unique distractors.
func generateDistractors(card model.Card, d deck, category string, count int, lookAlike bool) []string {
	correctAnswer := ""
	switch category {
	case "meaning":
		correctAnswer = card.English
	case "pinyin":
		correctAnswer = card.Pinyin
	case "reading", "character", "listening":
		correctAnswer = card.Chinese
	}

	// Collect all candidate distractor values.
	seen := map[string]bool{correctAnswer: true}
	var candidates []string

	for _, c := range d.cards {
		if c.Chinese == card.Chinese {
			continue
		}
		var val string
		switch category {
		case "meaning":
			val = c.English
		case "pinyin":
			val = c.Pinyin
		case "reading", "character", "listening":
			val = c.Chinese
		}
		if val == "" || seen[val] {
			continue
		}
		seen[val] = true
		if couldBeRight(card, val, category, d) {
			continue
		}
		candidates = append(candidates, val)
	}

	// Shuffle candidates and take up to count, the most similar first when
	// the enemy disguises its lies.
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	// Prefer wrong answers as long as the right one (characters, or pinyin
	// syllables), so length alone doesn't give the answer away.
	if category != "meaning" {
		size := answerSize(correctAnswer, category)
		sort.SliceStable(candidates, func(i, j int) bool {
			return (answerSize(candidates[i], category) == size) && (answerSize(candidates[j], category) != size)
		})
	}
	if lookAlike && correctAnswer == card.Chinese {
		sort.SliceStable(candidates, func(i, j int) bool {
			return resemblance(card.Chinese, candidates[i]) > resemblance(card.Chinese, candidates[j])
		})
	}

	if len(candidates) > count {
		candidates = candidates[:count]
	}

	return candidates
}

// answerSize is an answer's length that a learner could compare at a
// glance: characters for Chinese, syllables for pinyin.
func answerSize(answer, category string) int {
	if category == "pinyin" {
		return len(strings.Fields(answer))
	}
	return utf8.RuneCountInString(answer)
}

// couldBeRight reports whether val, offered as a wrong answer to a question
// about card, is also right according to any card teaching the asked word
// (meaning, pinyin) or the offered word (reading, character). A card missing
// the compared field counts as right, since its answer is unknown.
func couldBeRight(card model.Card, val, category string, d deck) bool {
	switch category {
	case "meaning":
		for _, s := range d.byChinese[card.Chinese] {
			if sharesGloss(s.English, val) {
				return true
			}
		}
	case "pinyin":
		for _, s := range d.byChinese[card.Chinese] {
			if sameSound(s.Pinyin, val) {
				return true
			}
		}
	case "reading":
		for _, k := range d.byChinese[val] {
			if k.English == "" || sharesGloss(k.English, card.English) {
				return true
			}
		}
	case "character", "listening": // homophones sound alike, so they can't be told apart
		for _, k := range d.byChinese[val] {
			if k.Pinyin == "" || sameSound(k.Pinyin, card.Pinyin) {
				return true
			}
		}
	}
	return false
}

// sharesGloss reports whether two English definitions have a meaning in common.
func sharesGloss(a, b string) bool {
	glosses := map[string]bool{}
	for _, g := range splitGlosses(a) {
		glosses[g] = true
	}
	for _, g := range splitGlosses(b) {
		if glosses[g] {
			return true
		}
	}
	return false
}

// splitGlosses breaks a definition like "(to) look; a view" into comparable
// meanings: "look" and "view". A definition that is all parentheses, like
// 位's "(a polite measure word for people) (m)", is compared by the text
// inside them, or it would share a meaning with nothing, itself included.
func splitGlosses(english string) []string {
	lower := strings.ToLower(english)
	if glosses := glossesOf(parenthetical.ReplaceAllString(lower, "")); len(glosses) > 0 {
		return glosses
	}
	return glossesOf(strings.NewReplacer("(", ";", ")", ";").Replace(lower))
}

// glossesOf splits a definition at ; , and / into meanings without a leading
// "to" or article.
func glossesOf(cleaned string) []string {
	parts := strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == ';' || r == ',' || r == '/'
	})

	var glosses []string
	for _, part := range parts {
		g := strings.TrimSpace(part)
		for _, article := range []string{"to ", "a ", "an ", "the "} {
			g = strings.TrimPrefix(g, article)
		}
		if g != "" {
			glosses = append(glosses, g)
		}
	}
	return glosses
}

// normalizePinyin makes pinyin comparable across spacing and capitalization.
func normalizePinyin(pinyin string) string {
	return strings.ToLower(strings.Join(strings.Fields(pinyin), ""))
}

// sameSound reports whether two pinyin fields share a reading: 弹 (tán/dàn)
// sounds as 但 (dàn) does. A field may give several (pinyin.Readings).
func sameSound(a, b string) bool {
	for _, x := range pinyin.Readings(a) {
		for _, y := range pinyin.Readings(b) {
			if normalizePinyin(x) == normalizePinyin(y) {
				return true
			}
		}
	}
	return false
}

// writeBonus rewards producing a word over recognizing it.
const writeBonus = 5

// damage rolls a correct answer's base damage, growing with the combo.
func (b *Battle) damage() int {
	return 15 + rand.Intn(10) + 1 + b.Combo*3
}

// acceptedWritings lists the words a "write" question about card takes:
// card's own, and any word sharing both its pinyin and a meaning.
func acceptedWritings(card model.Card, d deck) []string {
	accepted := []string{card.Chinese}
	seen := map[string]bool{card.Chinese: true}
	for _, c := range d.cards {
		if seen[c.Chinese] || !sameSound(c.Pinyin, card.Pinyin) || !sharesGloss(c.English, card.English) {
			continue
		}
		seen[c.Chinese] = true
		accepted = append(accepted, c.Chinese)
	}
	return accepted
}

// writePrompt asks for card in Chinese, with its pinyin unless the enemy
// blinds the player.
func (b *Battle) writePrompt(card model.Card) string {
	if b.Effects.HidePinyin {
		return "Write in Chinese: " + card.English
	}
	return fmt.Sprintf("Write in Chinese: %s (%s)", card.English, card.Pinyin)
}
