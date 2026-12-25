package mobile

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Towns on the phone play by the Mac's rules (internal/town). A town is
// open once its tribulation is the one being worked on or behind, as the
// road reaches it. What is under way in a town (the purchase asked for,
// the riddle's tries, the gate's question, a haggle, an errand, a rumour)
// is kept in the Core between calls, for the town last visited.

// visit is what is under way in the town last visited.
type visit struct {
	id        string
	purchase  *town.Purchase
	alms      *journey.Alms
	almsOrder []int
	riddle    *journey.Riddle
	tries     int
	gate      *journey.Gate
	gateQ     int
	misses    int
	hinted    bool // the stone's pinyin was shown
	haggle    *town.Haggle
	errand    *town.Errand
	rumour    *town.Rumour
	waits     any // the haggle, errand or rumour whose answer is awaited
}

// rng is a new source of chance for a town's shuffles.
func rng() *rand.Rand { return rand.New(rand.NewSource(time.Now().UnixNano())) }

// openTown is a reached town and its visit, the visit started afresh when
// another town was visited since. The caller holds c.mu.
func (c *Core) openTown(id string) (journey.Town, *visit, error) {
	t, ok := town.ByID(id)
	if !ok {
		return t, nil, fmt.Errorf("no town %q", id)
	}
	current, err := c.currentStage()
	if err != nil {
		return t, nil, err
	}
	if !t.Reached(current) {
		return t, nil, fmt.Errorf("%s %s is further down the road (tribulation %d)", t.Name, t.English, t.Stage)
	}
	if c.visit == nil || c.visit.id != id {
		c.visit = &visit{id: id}
	}
	return t, c.visit, nil
}

// currentStage is the tribulation being worked on; 0 once all are cleared.
func (c *Core) currentStage() (int, error) {
	s, err := journey.CurrentStageOf(c.store)
	if err != nil || s == nil {
		return 0, err
	}
	return s.Number, nil
}

// ReachStage records tribulations 1 to n-1 cleared today, and enough
// characters known to open tribulation n (wiki.Store.MarkKnown), so the
// journey stands at it, its scene read and the record written up to it. It is for the app's UI tests, which launch with
// -fresh-progress -reach-stage N and need a town or a tribulation a new
// pilgrim hasn't reached.
func (c *Core) ReachStage(n int) error {
	t := journey.TribulationAt(n)
	if t == nil {
		return fmt.Errorf("no tribulation %d", n)
	}
	defer c.forgetRoad()
	cards, err := c.store.DrillableCards()
	if err != nil {
		return err
	}
	var chars []model.Card
	for _, cd := range cards {
		if strings.HasPrefix(cd.ID, "characters/") && len(chars) < t.Unlock {
			chars = append(chars, cd)
		}
	}
	if _, err := c.store.MarkKnown(chars, time.Now()); err != nil {
		return err
	}
	for i := 1; i < n; i++ {
		if err := c.store.RecordStageCleared(i, time.Now()); err != nil {
			return err
		}
		if ch := journey.ChapterAt(i); ch != nil {
			if err := c.store.WriteRecord(i, ch.Record.Text()); err != nil {
				return err
			}
		}
	}
	return c.store.MarkSceneSeen(n) // the tribulation fights at once
}

func marshal(v any) (string, error) {
	data, err := json.Marshal(v)
	return string(data), err
}

type townEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	English string `json:"english"`
	Stage   int    `json:"stage"`
	Reached bool   `json:"reached"`
}

// Towns lists every town on the road west in order, as JSON, each with
// the tribulation that reaches it and whether it is reached.
func (c *Core) Towns() (string, error) {
	current, err := c.currentStage()
	if err != nil {
		return "", err
	}
	out := []townEntry{}
	for _, t := range journey.Towns() {
		out = append(out, townEntry{t.ID, t.Name, t.English, t.Stage, t.Reached(current)})
	}
	return marshal(out)
}

type townQuest struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"` // read, write or hunt
	Title        string `json:"title"`
	Giver        string `json:"giver"`
	GiverEnglish string `json:"giverEnglish"`
	Pay          int    `json:"pay"`    // what it pays (writing: at most)
	Status       string `json:"status"` // open, done, tomorrow, hunting or collect
	Beaten       int    `json:"beaten,omitempty"`
	Count        int    `json:"count,omitempty"`
}

type townPrices struct {
	Inn        int `json:"inn"`
	Food       int `json:"food"`
	FoodBundle int `json:"foodBundle"`
	Sandals    int `json:"sandals"` // a pair
	Offering   int `json:"offering"`
	Barter     int `json:"barter"` // 斋饭 for a material
	Haggle     int `json:"haggle"` // 斋饭 in the merchant's sack
	Alms       int `json:"alms"`   // 斋饭 asked well brings
	Riddle     int `json:"riddle"`
	Bounty     int `json:"bounty"` // Fiery Eyes
}

type townView struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	English     string      `json:"english"`
	Desc        string      `json:"desc"`
	DescEnglish string      `json:"descEnglish"`
	Quests      []townQuest `json:"quests"`
	Prices      townPrices  `json:"prices"`
	Tongqian    int         `json:"tongqian"`
	Yuanbao     int         `json:"yuanbao"`
	Food        int         `json:"food"`
	Feast       bool        `json:"feast"` // the Lantern Festival: three riddles, double pay
	Gate        bool        `json:"gate"`  // the gate officer waits to see the papers
	Seals       int         `json:"seals"`
	AllSeals    int         `json:"allSeals"`
	Stone       string      `json:"stone"` // none, closed or open
	Idiom       string      `json:"idiom,omitempty"`
}

// Town is a reached town as JSON: its name and description, its notice
// board with each request's state, the prices of its inn, store and
// temple, the purse and the party's 斋饭, and its gate and stone.
func (c *Core) Town(id string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, _, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	now := time.Now()
	states, err := c.store.Quests(now)
	if err != nil {
		return "", err
	}
	hunts, err := c.store.Hunts()
	if err != nil {
		return "", err
	}
	stamps, err := c.store.Stamps()
	if err != nil {
		return "", err
	}
	stones, err := c.store.StonesOpened()
	if err != nil {
		return "", err
	}
	purse, err := c.store.Wallet()
	if err != nil {
		return "", err
	}
	food := 0
	if err := town.WithTrail(c.store, func(tr *journey.Trail, _ []string) { food = tr.Food }); err != nil {
		return "", err
	}
	out := townView{ID: t.ID, Name: t.Name, English: t.English, Desc: t.Desc, DescEnglish: t.DescEnglish, Quests: []townQuest{},
		Prices: townPrices{t.Price(journey.InnPrice), t.Price(journey.FoodPrice), journey.FoodBundle, t.Price(journey.SandalPrice),
			t.Price(journey.OfferingPrice), journey.Barter, town.HaggleBundle, journey.AlmsFood, town.RiddlePay(now), journey.MysteryBounty},
		Tongqian: purse.Tongqian, Yuanbao: purse.Yuanbao, Food: food, Feast: town.Feast(now),
		Seals: len(stamps), AllSeals: len(journey.Gates()), Stone: "none"}
	_, out.Gate = town.GateOpen(t, stamps)
	if t.Stone != nil {
		out.Stone = "closed"
		if slices.Contains(stones, t.ID) {
			out.Stone, out.Idiom = "open", t.Stone.Idiom
		}
	}
	for _, q := range t.Quests {
		out.Quests = append(out.Quests, toQuest(q, states[q.ID], hunts))
	}
	return marshal(out)
}

func toQuest(q journey.SideQuest, state wiki.QuestState, hunts map[string]int) townQuest {
	tq := townQuest{ID: q.ID, Kind: "read", Title: q.Title, Giver: q.Giver, GiverEnglish: q.GiverEnglish, Pay: q.Pay(1), Status: "open"}
	switch {
	case q.Writing():
		tq.Kind, tq.Pay = "write", q.Pay(2)
	case q.Hunting():
		tq.Kind, tq.Count = "hunt", q.Count
		if taken, beaten := town.HuntState(hunts, q); taken {
			tq.Status, tq.Beaten = "hunting", beaten
			if beaten >= q.Count {
				tq.Status = "collect"
			}
		}
	}
	switch state {
	case wiki.QuestDone:
		tq.Status = "done"
	case wiki.QuestLocked:
		tq.Status = "tomorrow"
	}
	return tq
}

// TownDo does one of the town's plain services and returns what came of
// it as JSON (note): "rest" at the inn, an "offer" at the temple, or a
// "trade" of a material for 斋饭.
func (c *Core) TownDo(id, what string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, _, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	var note string
	switch what {
	case "rest":
		note, err = town.Rest(c.store, t)
	case "offer":
		note, err = town.Offer(c.store, t, time.Now())
	case "trade":
		note, err = town.Trade(c.store)
	default:
		return "", fmt.Errorf("%q is not rest, offer or trade", what)
	}
	if err != nil {
		return "", err
	}
	return marshal(map[string]string{"note": note})
}

type purchaseView struct {
	Item    string   `json:"item"`
	Count   int      `json:"count"`
	Asked   string   `json:"asked"` // the request, the measure word a blank
	Choices []string `json:"choices"`
}

// OpenPurchase asks at the store for 斋饭, or sandals for the party, as
// JSON: the request with the measure word blank, and four to choose from.
func (c *Core) OpenPurchase(id string, sandals bool) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	members := 0
	if sandals {
		if members, err = town.Members(c.store); err != nil {
			return "", err
		}
	}
	p := town.NewPurchase(sandals, members, rng())
	v.purchase = &p
	return marshal(purchaseView{p.Item(), p.Count, p.Asked("___"), p.Choices})
}

// Purchase says the request with a measure word and buys, as JSON: right
// (the measure word), correct, sold (false when the purse was short), what
// was said, the shopkeeper's laugh at a wrong one (zh, en), and the note on
// what was bought.
func (c *Core) Purchase(id, measure string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, v, err := c.openTown(id)
	if err != nil {
		return "", err
	}
	if v.purchase == nil {
		return "", fmt.Errorf("nothing is being bought in %s", t.Name)
	}
	p := *v.purchase
	note, sold, err := p.Buy(c.store, t, measure)
	if err != nil {
		return "", err
	}
	v.purchase = nil
	out := map[string]any{"right": p.Right, "correct": measure == p.Right, "sold": sold, "said": p.Asked(measure), "note": note}
	if measure != p.Right {
		out["laugh"], out["laughEnglish"] = p.Laugh()
	}
	return marshal(out)
}
