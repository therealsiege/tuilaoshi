package town

import (
	"fmt"
	"math/rand"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Buying in Chinese (量词): at the store you ask for what you want, and the
// measure word is yours to choose: 一包斋饭, 五双草鞋. The right one buys at
// the town's price; a wrong one makes the shopkeeper laugh, say the right
// one, and charge a fifth more.

// WrongMeasureMarkup is the extra a wrong measure word costs, in percent.
const WrongMeasureMarkup = 20

// measures are the measure words offered, the right one among them.
var measures = []string{"双", "包", "个", "条", "件", "张", "本", "只"}

// numerals are counts as said before a measure word (两, not 二).
var numerals = []string{"零", "一", "两", "三", "四", "五", "六", "七", "八", "九", "十"}

// Purchase is a purchase being asked for.
type Purchase struct {
	Sandals bool // straw sandals for the party; else a bundle of 斋饭
	Count   int
	Right   string
	Choices []string // four measure words, the right one among them
}

// NewPurchase asks for 斋饭 (or sandals for a party of members), the
// measure word to choose.
func NewPurchase(sandals bool, members int, rng *rand.Rand) Purchase {
	p := Purchase{Sandals: sandals, Count: 1, Right: "包"}
	if sandals {
		p.Count, p.Right = members, "双"
	}
	p.Choices = []string{p.Right}
	for _, i := range rng.Perm(len(measures)) {
		if len(p.Choices) < 4 && measures[i] != p.Right {
			p.Choices = append(p.Choices, measures[i])
		}
	}
	rng.Shuffle(len(p.Choices), func(a, b int) { p.Choices[a], p.Choices[b] = p.Choices[b], p.Choices[a] })
	return p
}

// Item is what is being bought, in Chinese.
func (p Purchase) Item() string {
	if p.Sandals {
		return "草鞋"
	}
	return "斋饭"
}

// Asked is the request with a measure word in its blank.
func (p Purchase) Asked(measure string) string {
	return "老板，我要" + numerals[min(max(p.Count, 0), 10)] + measure + p.Item() + "。"
}

// Laugh is what the shopkeeper says to a wrong measure word, and its English.
func (p Purchase) Laugh() (zh, en string) {
	return fmt.Sprintf("老板笑了：“%s论%s！”", p.Item(), p.Right),
		fmt.Sprintf("The shopkeeper laughs: %s are counted with %s. He charges a fifth more.", p.Item(), p.Right)
}

// Buy buys with the measure word said: at the town's price when it is
// right, a fifth more when not. sold is false, with a note saying why,
// when the purse is short.
func (p Purchase) Buy(s *wiki.Store, t journey.Town, measure string) (note string, sold bool, err error) {
	markup := 0
	if measure != p.Right {
		markup = WrongMeasureMarkup
	}
	if p.Sandals {
		return BuySandals(s, t, markup)
	}
	return Buy(s, t, markup)
}
