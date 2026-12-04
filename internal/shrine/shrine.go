// Package shrine is the Earth God's shrine's rules (土地庙), shared by the
// Mac's screen and the phone's: coins earned by studying buy gear, crafted
// gear is made from materials, and what is worn changes how battles play.
// Gear never touches review schedules.
package shrine

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Shelf is the shrine as loaded: every item in slot order, the stages that
// stock it, what is owned and worn, the materials and the purse.
type Shelf struct {
	Items    []journey.Gear
	Cleared  map[int]string
	Kit      wiki.Kit
	Mats     map[string]int // materials held, for crafting
	Wallet   wiki.Wallet
	Mastered int // level points (learned + mastered characters), which set HP
}

// Items is every item, in slot order.
func Items() []journey.Gear {
	var items []journey.Gear
	for _, slot := range journey.GearSlots {
		for _, g := range journey.AllGear() {
			if g.Slot == slot {
				items = append(items, g)
			}
		}
	}
	return items
}

// Load reads the purse, the gear and the stages that stock the shelves. A
// read error still returns what could be read.
func Load(store *wiki.Store) (Shelf, error) {
	sh := Shelf{Items: Items()}
	var errs [5]error
	sh.Cleared, errs[0] = store.ClearedStages()
	sh.Kit, errs[1] = store.Kit()
	sh.Wallet, errs[2] = store.Wallet()
	sh.Mats, errs[3] = store.Materials()
	pages, err := store.ListPages()
	errs[4] = err
	sh.Mastered = journey.CountProgress(pages).LevelPoints()
	return sh, errors.Join(errs[:]...)
}

// Owns reports whether the item is owned.
func (sh Shelf) Owns(id string) bool { return slices.Contains(sh.Kit.Owned, id) }

// State is where an item stands: worn, owned, waiting for a stage, to
// craft, or for sale.
func (sh Shelf) State(g journey.Gear) string {
	switch {
	case sh.Kit.Worn[g.Slot] == g.ID:
		return "worn"
	case sh.Owns(g.ID):
		return "owned"
	case !g.OnShelf(sh.Cleared):
		return "later"
	case g.Crafted():
		return "craft"
	}
	return "sale"
}

// Act buys or crafts the item and puts it on, or once owned puts it on or
// takes it off, and says what happened. coins is true when coins were spent,
// even if putting the item on then failed.
func Act(store *wiki.Store, sh Shelf, g journey.Gear) (note string, isErr, coins bool) {
	switch {
	case !g.OnShelf(sh.Cleared):
		return fmt.Sprintf("%s comes to the shrine after tribulation %d.", g.Name, g.Opens), true, false
	case !sh.Owns(g.ID) && g.Crafted():
		err := store.Craft(g.ID, g.Recipe, wiki.Wallet(g.Price))
		switch {
		case errors.Is(err, wiki.ErrMissingMaterials) || errors.Is(err, wiki.ErrCantAfford):
			return fmt.Sprintf("Can't craft %s yet: it takes %s. Materials drop from road wins that recall shaky words.", g.Name, RecipeText(g.Recipe, g.Price)), true, false
		case err != nil:
			return fmt.Sprintf("Could not craft %s: %v", g.Name, err), true, false
		}
		if err := store.Wear(g.Slot, g.ID); err != nil {
			return fmt.Sprintf("Crafted %s, but could not put it on: %v", g.Name, err), true, true
		}
		return fmt.Sprintf("Crafted and put on %s %s.", g.Name, g.English), false, true
	case !sh.Owns(g.ID):
		short := wiki.Wallet{Tongqian: g.Price.Tongqian - sh.Wallet.Tongqian, Yuanbao: g.Price.Yuanbao - sh.Wallet.Yuanbao}
		if short.Tongqian > 0 || short.Yuanbao > 0 {
			return "Not enough yet: " + ShortText(short) + ". Study and fight to earn more.", true, false
		}
		if err := store.Buy(g.ID, wiki.Wallet(g.Price)); err != nil {
			return fmt.Sprintf("Could not buy %s: %v", g.Name, err), true, false
		}
		if err := store.Wear(g.Slot, g.ID); err != nil {
			return fmt.Sprintf("Bought %s, but could not put it on: %v", g.Name, err), true, true
		}
		return fmt.Sprintf("Bought and put on %s %s.", g.Name, g.English), false, true
	case sh.Kit.Worn[g.Slot] == g.ID:
		if err := store.Wear(g.Slot, ""); err != nil {
			return err.Error(), true, false
		}
		return fmt.Sprintf("Took off %s.", g.Name), false, false
	}
	if err := store.Wear(g.Slot, g.ID); err != nil {
		return err.Error(), true, false
	}
	return fmt.Sprintf("Put on %s.", g.Name), false, false
}

// Pilgrim is the character as equipped.
type Pilgrim struct {
	Title, TitleEnglish string
	HP, Damage          int
	Effects             []string // what the worn gear does in battle
}

// Sheet is the pilgrim as the worn gear makes them.
func (sh Shelf) Sheet() Pilgrim {
	worn := journey.Worn(sh.Kit.Worn)
	p := Pilgrim{Title: "修行者", TitleEnglish: "Pilgrim"}
	var e rpg.Effects
	p.Effects = rpg.AddGear(&e, worn)
	for _, g := range worn {
		if g.Slot == "title" {
			p.Title, p.TitleEnglish = g.Name, g.English
		}
	}
	p.HP, p.Damage = rpg.PlayerHP(sh.Mastered)+e.BonusHP, e.BonusDamage
	return p
}

// ShortText says how many coins are missing.
func ShortText(w wiki.Wallet) string {
	switch {
	case w.Tongqian > 0 && w.Yuanbao > 0:
		return fmt.Sprintf("%d more 铜钱 and %d more 元宝", w.Tongqian, w.Yuanbao)
	case w.Yuanbao > 0:
		return fmt.Sprintf("%d more 元宝", w.Yuanbao)
	}
	return fmt.Sprintf("%d more 铜钱", w.Tongqian)
}

// RecipeText lists what crafting takes: materials, then any copper.
func RecipeText(recipe map[string]int, price journey.Price) string {
	var parts []string
	for _, m := range journey.Materials() {
		if n := recipe[m.ID]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, m.Name))
		}
	}
	if price.Tongqian > 0 {
		parts = append(parts, fmt.Sprintf("%d 铜钱", price.Tongqian))
	}
	return strings.Join(parts, " + ")
}
