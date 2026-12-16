// Package collection is the card collection's rules (图鉴), shared by the
// Mac's screen and the phone's: every enemy beaten and every character
// mastered is a card, grouped into sets by region and by radical family. A
// completed set pays its reward once, when claimed.
package collection

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Tab is a half of the collection.
type Tab int

// The collection's two halves.
const (
	Enemies Tab = iota
	Characters
)

// Book is the collection as loaded: each half's sets, the members
// collected, and the sets already claimed.
type Book struct {
	Sets    [2][]journey.CardSet
	Got     [2]map[string]bool
	Claimed []string
}

// Load reads the enemies beaten and the characters mastered. A read error
// still returns what could be read.
func Load(store *wiki.Store) (Book, error) {
	pages, pagesErr := store.ListPages()
	c, colErr := store.Collection()
	var b Book
	b.Sets[Enemies] = journey.EnemySets()
	b.Sets[Characters] = journey.RadicalSets(pages)
	b.Got[Enemies] = map[string]bool{}
	for _, d := range c.Defeated {
		b.Got[Enemies][d] = true
	}
	b.Got[Characters] = journey.MasteredCharacters(pages)
	b.Claimed = c.Claimed
	return b, errors.Join(pagesErr, colErr)
}

// Status counts what set s of tab t has, and whether it is complete and claimed.
func (b Book) Status(t Tab, s journey.CardSet) (have int, complete, claimed bool) {
	have = s.Have(b.Got[t])
	claimed = slices.Contains(b.Claimed, s.ID) || slices.ContainsFunc(s.Former, func(id string) bool { return slices.Contains(b.Claimed, id) })
	return have, have == len(s.Members), claimed
}

// Done counts the complete sets of tab t.
func (b Book) Done(t Tab) int {
	n := 0
	for _, s := range b.Sets[t] {
		if s.Have(b.Got[t]) == len(s.Members) {
			n++
		}
	}
	return n
}

// Claim pays set i of tab t its reward once it is complete, and says what
// happened; paid is true when coins changed hands.
func Claim(store *wiki.Store, b Book, t Tab, i int) (note string, isErr, paid bool) {
	if i < 0 || i >= len(b.Sets[t]) {
		return "No such set.", true, false
	}
	s := b.Sets[t][i]
	switch have, _, claimed := b.Status(t, s); {
	case claimed:
		return "Already claimed.", false, false
	case have < len(s.Members):
		return fmt.Sprintf("%d more to complete this set.", len(s.Members)-have), true, false
	}
	ok, err := store.Claim(s.ID, wiki.Wallet(s.Reward))
	if err != nil {
		return err.Error(), true, false
	}
	if !ok { // claimed since b was loaded
		return "Already claimed.", false, false
	}
	return "Set complete! The Earth God pays " + PriceText(s.Reward) + ".", false, true
}

// PriceText is a price as 10 铜钱 + 1 元宝.
func PriceText(p journey.Price) string {
	var parts []string
	if p.Tongqian > 0 {
		parts = append(parts, fmt.Sprintf("%d 铜钱", p.Tongqian))
	}
	if p.Yuanbao > 0 {
		parts = append(parts, fmt.Sprintf("%d 元宝", p.Yuanbao))
	}
	return strings.Join(parts, " + ")
}
