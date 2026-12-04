package town

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Haggling (讨价还价) at the store: a merchant, played by Claude, asks too
// much for a big bundle of 斋饭 and bargains in Chinese. Good reasons said
// politely (we are monks, we buy a lot, your food is good) bring the price
// down, never below a floor; rudeness can push it up. The price on offer
// can be taken at any time; after HaggleRounds the merchant's word is
// final.

// Talker answers as a character: a system prompt, the talk so far, and the
// new message (claude.Client.ChatAs).
type Talker func(ctx context.Context, system string, history []claude.ChatMessage, message string) (string, error)

// Line is a line said in a talk, by the townsperson or the learner, and
// its English.
type Line struct {
	Them   bool // said by the merchant, the errand's person or a villager
	Zh, En string
}

// lastWords is the last line said by the other side, not the learner.
func lastWords(lines []Line) string {
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i].Them {
			return lines[i].Zh
		}
	}
	return ""
}

// The bundle haggled over, and how the price is set from the town's price
// for a bundle of 斋饭: asking 30% over, never below 60%.
const (
	HaggleBundle = 20
	HaggleRounds = 5
	HaggleAsk    = 130 // percent of the town's price
	HaggleFloor  = 60  // percent
)

// ErrLastPrice is a haggle with no rounds left: the merchant won't budge.
var ErrLastPrice = errors.New("the merchant folds his arms: that is his last price")

// merchantPrompt sets the merchant's character and the reply format.
const merchantPrompt = `You are a shrewd but good-natured merchant in %s, a market town on the road west in Journey to the West, selling a sack of %d portions of 斋饭 (vegetarian food) to a travelling monk who is learning Chinese.
Your current price is %d 铜钱. You will never go below %d 铜钱.
Lower the price a little for good reasons said politely in Chinese (they are monks, they have little money, they buy a lot, they praise your food, they will tell others), more for very good or well-said ones. If they are rude or make no sense, keep the price or raise it a little. Bargain a bit before giving in.
Answer in one or two short sentences of simple spoken Chinese (HSK3-4), in character, naming your price.
Then on separate lines, exactly:
EN: <the English of what you said>
PRICE: <your price now, a whole number>`

// Haggle is a haggle in progress.
type Haggle struct {
	Town         journey.Town
	Price, Floor int
	Rounds       int
	History      []claude.ChatMessage
	Lines        []Line
	Bought       bool
}

// NewHaggle meets the town's merchant, asking too much.
func NewHaggle(t journey.Town) *Haggle {
	base := t.Price(journey.FoodPrice) * HaggleBundle / journey.FoodBundle
	h := &Haggle{Town: t, Price: base * HaggleAsk / 100, Floor: base * HaggleFloor / 100}
	h.Lines = []Line{{true, fmt.Sprintf("这袋斋饭有%d份，%d个铜钱，便宜吧？", HaggleBundle, h.Price),
		fmt.Sprintf("This sack holds %d portions, %d copper. Cheap, isn't it?", HaggleBundle, h.Price)}}
	h.History = []claude.ChatMessage{{Role: "user", Content: "（顾客走过来）"}, {Role: "assistant", Content: h.Lines[0].Zh}}
	return h
}

// Say puts an argument to the merchant, spending a round, and returns the
// merchant's system prompt and the talk before it, for the Talker; the
// reply goes to Hear, or a failed call to Unsay. With no rounds left it
// is ErrLastPrice.
func (h *Haggle) Say(said string) (string, []claude.ChatMessage, error) {
	if h.Rounds >= HaggleRounds {
		return "", nil, ErrLastPrice
	}
	h.Rounds++
	h.Lines = append(h.Lines, Line{false, said, ""})
	history := append([]claude.ChatMessage{}, h.History...)
	h.History = append(h.History, claude.ChatMessage{Role: "user", Content: said})
	return fmt.Sprintf(merchantPrompt, h.Town.Name, HaggleBundle, h.Price, h.Floor), history, nil
}

// LastWords is the merchant's last words, to read aloud: while an
// argument waits for an answer, the line before it.
func (h *Haggle) LastWords() string { return lastWords(h.Lines) }

// Unsay takes back what was said when the call failed: it costs no round.
func (h *Haggle) Unsay() {
	h.Rounds--
	h.Lines, h.History = h.Lines[:len(h.Lines)-1], h.History[:len(h.History)-1]
}

// Hear takes the merchant's answer; a rude buyer pays at most a fifth more.
// One with no Chinese in it takes back what was said (claude.ErrNoReply).
func (h *Haggle) Hear(reply string) error {
	zh, en, price := ParseHaggle(reply, h.Price, h.Floor)
	if zh == "" {
		h.Unsay()
		return claude.ErrNoReply
	}
	h.Price = min(price, h.Price*12/10)
	h.Lines = append(h.Lines, Line{true, zh, en})
	h.History = append(h.History, claude.ChatMessage{Role: "assistant", Content: zh})
	return nil
}

// Talk says an argument and hears the answer through talk; a failed call
// or a blank answer is taken back and costs no round.
func (h *Haggle) Talk(ctx context.Context, talk Talker, said string) error {
	system, history, err := h.Say(said)
	if err != nil {
		return err
	}
	reply, err := talk(ctx, system, history, said)
	if err != nil {
		h.Unsay()
		return err
	}
	return h.Hear(reply)
}

// Buy buys the sack at the price on offer, keeping the deed for the
// gazette.
func (h *Haggle) Buy(s *wiki.Store, now time.Time) (string, error) {
	food := 0
	ok, err := pay(s, h.Price, func() error {
		return WithTrail(s, func(tr *journey.Trail, _ []string) {
			tr.Food += HaggleBundle
			food = tr.Food
		})
	})
	switch {
	case err != nil:
		return "", err
	case !ok:
		return fmt.Sprintf("The sack is %d 铜钱: not enough in the purse.", h.Price), nil
	}
	h.Bought = true
	deed := s.AddDeed(wiki.Deed{Date: Day(now), Kind: wiki.DeedHaggle, Town: h.Town.ID, What: fmt.Sprintf("%d份斋饭", HaggleBundle), Coins: h.Price})
	return fmt.Sprintf("Bought %d 斋饭 for %d 铜钱: %d now.", HaggleBundle, h.Price, food), deed
}

// ParseHaggle reads the merchant's reply: the Chinese, its English and the
// price, which can't go below floor.
func ParseHaggle(reply string, current, floor int) (zh, en string, price int) {
	price = current
	var said []string
	for _, line := range strings.Split(reply, "\n") {
		line = strings.TrimSpace(line)
		if v, ok := journey.ReplyField(line, "EN"); ok {
			en = v
		} else if v, ok := journey.ReplyField(line, "PRICE"); ok {
			// "25" or "25 铜钱".
			digits := strings.IndexFunc(v+" ", func(r rune) bool { return r < '0' || r > '9' })
			if n, err := strconv.Atoi(v[:digits]); err == nil {
				price = n
			}
		} else if line != "" {
			said = append(said, line)
		}
	}
	return strings.Join(said, " "), en, max(price, floor)
}
