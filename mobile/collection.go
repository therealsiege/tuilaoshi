package mobile

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/therealsiege/tuilaoshi/internal/collection"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/shrine"
)

// The collection (图鉴) and the Earth God's shrine (土地庙) on the phone, by
// the Mac's rules (internal/collection, internal/shrine). Names come with
// their pinyin, from the story's glossary and the learner's decks.

// maxMembers caps the characters sent for one radical family, as the Mac
// shows at most this many.
const maxMembers = 160

type cardMember struct {
	Chinese  string `json:"chinese,omitempty"` // empty for an enemy not yet met
	Pinyin   string `json:"pinyin,omitempty"`
	English  string `json:"english,omitempty"`
	Portrait string `json:"portrait,omitempty"`
	Got      bool   `json:"got"`
}

type cardSet struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Have    int          `json:"have"`
	Total   int          `json:"total"`
	Reward  string       `json:"reward"`
	Done    bool         `json:"complete"`
	Claimed bool         `json:"claimed"`
	Owed    int          `json:"owed,omitempty"`    // members mastered since the claim, to claim again
	OwedPay string       `json:"owedPay,omitempty"` // what claiming them pays
	Members []cardMember `json:"members"`
	More    int          `json:"more,omitempty"` // members beyond those sent
}

type cardTab struct {
	Name    string    `json:"name"`
	English string    `json:"english"`
	Done    int       `json:"done"`
	Sets    []cardSet `json:"sets"`
}

type collectionOut struct {
	Tabs    []cardTab `json:"tabs"`
	Note    string    `json:"note,omitempty"`
	NoteErr bool      `json:"noteErr,omitempty"`
	Paid    bool      `json:"paid,omitempty"`
}

// Collection is the card collection as JSON: the enemies' and the
// characters' sets, each with its members and whether it is complete
// and claimed. Enemies not yet met stay hidden.
func (c *Core) Collection() (string, error) { return c.collection(collectionOut{}) }

// ClaimSet claims the set with setID in tab (0 enemies, 1 characters) and
// returns the collection with what happened in note; paid is true when the
// Earth God paid. By setID, not place: a sync can reorder the radical families
// between the list shown and the tap. A claim paid whose collection can't
// be read again still says it paid, with no sets and the error in note.
func (c *Core) ClaimSet(tab int, setID string) (string, error) {
	if tab != int(collection.Enemies) && tab != int(collection.Characters) {
		return "", fmt.Errorf("no tab %d", tab)
	}
	b, err := collection.Load(c.store)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(b.Sets[tab], func(s journey.CardSet) bool { return s.ID == setID })
	note, isErr, paid := collection.Claim(c.store, b, collection.Tab(tab), i)
	out, err := c.collection(collectionOut{Note: note, NoteErr: isErr, Paid: paid})
	if err != nil && paid { // paid and saved: say so, though the sets can't be shown again
		return marshal(collectionOut{Tabs: []cardTab{}, Note: note + " The collection couldn't be shown again: " + err.Error(), NoteErr: true, Paid: true})
	}
	return out, err
}

func (c *Core) collection(out collectionOut) (string, error) {
	b, err := collection.Load(c.store)
	if err != nil {
		return "", err
	}
	g, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	names := [2][2]string{{"妖怪", "Enemies"}, {"字", "Characters"}}
	for t := range b.Sets {
		tab := cardTab{Name: names[t][0], English: names[t][1], Done: b.Done(collection.Tab(t)), Sets: []cardSet{}}
		for _, s := range b.Sets[t] {
			have, done, claimed := b.Status(collection.Tab(t), s)
			cs := cardSet{ID: s.ID, Name: s.Name, Have: have, Total: len(s.Members), Reward: collection.PriceText(s.Reward),
				Done: done, Claimed: claimed, Members: []cardMember{}}
			if n := len(b.Owed(collection.Tab(t), s)); n > 0 {
				cs.Owed, cs.OwedPay = n, collection.PriceText(journey.Price{Tongqian: s.Each.Tongqian * n, Yuanbao: s.Each.Yuanbao * n})
			}
			for i, m := range s.Members {
				if i == maxMembers {
					cs.More = len(s.Members) - maxMembers
					break
				}
				cs.Members = append(cs.Members, member(collection.Tab(t), m, b.Got[t][m], g))
			}
			tab.Sets = append(tab.Sets, cs)
		}
		out.Tabs = append(out.Tabs, tab)
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func member(t collection.Tab, name string, got bool, g func(text, linePinyin string) []token) cardMember {
	if t == collection.Characters {
		return cardMember{Chinese: name, Pinyin: pinyinOf(g, name), Got: got}
	}
	e := journey.EnemyLookup(name)
	if !got || e == nil {
		return cardMember{}
	}
	return cardMember{Chinese: name, Pinyin: pinyinOf(g, name), English: e.English, Portrait: portrait(e.ImagePath), Got: true}
}

type shrineItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Pinyin   string `json:"pinyin,omitempty"`
	English  string `json:"english"`
	Slot     string `json:"slot"`
	SlotName string `json:"slotName"`
	Desc     string `json:"desc"`
	State    string `json:"state"` // worn, owned, later, craft or sale
	Price    string `json:"price,omitempty"`
	Recipe   string `json:"recipe,omitempty"`
	Opens    int    `json:"opens,omitempty"`
}

type shrineWorn struct {
	SlotName string `json:"slotName"`
	Name     string `json:"name,omitempty"`
	English  string `json:"english,omitempty"`
}

type shrineOut struct {
	Tongqian  int          `json:"tongqian"`
	Yuanbao   int          `json:"yuanbao"`
	Items     []shrineItem `json:"items"`
	Materials []string     `json:"materials"` // as 兽皮 ×3
	Pilgrim   struct {
		Title        string       `json:"title"`
		TitleEnglish string       `json:"titleEnglish"`
		HP           int          `json:"hp"`
		Damage       int          `json:"damage"`
		Worn         []shrineWorn `json:"worn"`
		Effects      []string     `json:"effects"`
	} `json:"pilgrim"`
	Note    string `json:"note,omitempty"`
	NoteErr bool   `json:"noteErr,omitempty"`
	Coins   bool   `json:"coins,omitempty"`
}

// Shrine is the Earth God's shrine as JSON: the purse, every item by slot
// and where it stands, the materials held, and the pilgrim as equipped.
func (c *Core) Shrine() (string, error) { return c.shrine(shrineOut{}) }

// ShrineAct buys or crafts an item and puts it on, or once owned puts it
// on or takes it off, and returns the shrine with what happened in note.
func (c *Core) ShrineAct(id string) (string, error) {
	g := journey.GearByID(id)
	if g == nil {
		return "", fmt.Errorf("the shrine has no %q", id)
	}
	sh, err := shrine.Load(c.store)
	if err != nil {
		return "", err
	}
	note, isErr, coins := shrine.Act(c.store, sh, *g)
	return c.shrine(shrineOut{Note: note, NoteErr: isErr, Coins: coins})
}

func (c *Core) shrine(out shrineOut) (string, error) {
	sh, err := shrine.Load(c.store)
	if err != nil {
		return "", err
	}
	gl, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	out.Tongqian, out.Yuanbao, out.Items, out.Materials = sh.Wallet.Tongqian, sh.Wallet.Yuanbao, []shrineItem{}, []string{}
	for _, g := range sh.Items {
		it := shrineItem{ID: g.ID, Name: g.Name, Pinyin: pinyinOf(gl, g.Name), English: g.English, Slot: g.Slot,
			SlotName: journey.SlotNames[g.Slot], Desc: g.Desc, State: sh.State(g), Opens: g.Opens}
		if g.Crafted() {
			it.Recipe = shrine.RecipeText(g.Recipe, g.Price)
		} else {
			it.Price = collection.PriceText(g.Price)
		}
		out.Items = append(out.Items, it)
	}
	for _, m := range journey.Materials() {
		if n := sh.Mats[m.ID]; n > 0 {
			out.Materials = append(out.Materials, fmt.Sprintf("%s %s ×%d", m.Name, m.English, n))
		}
	}
	p := sh.Sheet()
	out.Pilgrim.Title, out.Pilgrim.TitleEnglish, out.Pilgrim.HP, out.Pilgrim.Damage = p.Title, p.TitleEnglish, p.HP, p.Damage
	out.Pilgrim.Effects = append([]string{}, p.Effects...)
	out.Pilgrim.Worn = []shrineWorn{}
	for _, slot := range journey.GearSlots[:4] {
		w := shrineWorn{SlotName: journey.SlotNames[slot]}
		if g := journey.GearByID(sh.Kit.Worn[slot]); g != nil {
			w.Name, w.English = g.Name, g.English
		}
		out.Pilgrim.Worn = append(out.Pilgrim.Worn, w)
	}
	data, err := json.Marshal(out)
	return string(data), err
}
