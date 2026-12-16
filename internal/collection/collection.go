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
// collected, the sets already claimed and the members their claims paid for.
type Book struct {
	Sets    [2][]journey.CardSet
	Got     [2]map[string]bool
	Claimed []string
	Paid    map[string][]string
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
	b.Claimed, b.Paid = c.Claimed, c.Paid
	return b, errors.Join(pagesErr, colErr, b.notePaid(store))
}

// notePaid gives each claimed set claimed before its members were kept the
// members it has now, so only characters mastered from here on are paid
// again, never one twice.
func (b *Book) notePaid(store *wiki.Store) error {
	if b.Paid == nil {
		b.Paid = map[string][]string{}
	}
	missing := map[string][]string{}
	for t := range b.Sets {
		for _, s := range b.Sets[t] {
			if _, ok := b.Paid[s.ID]; ok || !slices.Contains(b.Claimed, s.ID) {
				continue
			}
			missing[s.ID] = s.Got(b.Got[t])
			b.Paid[s.ID] = missing[s.ID]
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return store.NotePaid(missing)
}

// Status counts what set s of tab t has, and whether it is complete and claimed.
func (b Book) Status(t Tab, s journey.CardSet) (have int, complete, claimed bool) {
	have = s.Have(b.Got[t])
	claimed = slices.Contains(b.Claimed, s.ID) || slices.ContainsFunc(s.Former, func(id string) bool { return slices.Contains(b.Claimed, id) })
	return have, have == len(s.Members), claimed
}

// Owed are set s's members mastered since its claim, not yet paid for. An
// unclaimed set, or one with no pay a member, owes nothing.
func (b Book) Owed(t Tab, s journey.CardSet) []string {
	if s.Each == (journey.Price{}) || !slices.Contains(b.Claimed, s.ID) {
		return nil
	}
	var out []string
	for _, m := range s.Got(b.Got[t]) {
		if !slices.Contains(b.Paid[s.ID], m) {
			out = append(out, m)
		}
	}
	return out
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

// Claim pays set i of tab t its reward once it is complete, and once
// claimed, its members mastered since; it says what happened, and paid is
// true when coins changed hands.
func Claim(store *wiki.Store, b Book, t Tab, i int) (note string, isErr, paid bool) {
	if i < 0 || i >= len(b.Sets[t]) {
		return "No such set.", true, false
	}
	s := b.Sets[t][i]
	switch have, _, claimed := b.Status(t, s); {
	case claimed && len(b.Owed(t, s)) > 0:
		return payOwed(store, s, b.Owed(t, s))
	case claimed:
		return "Already claimed.", false, false
	case have < len(s.Members):
		return fmt.Sprintf("%d more to complete this set.", len(s.Members)-have), true, false
	}
	ok, err := store.ClaimMembers(s.ID, s.Members, wiki.Wallet(s.Reward))
	if err != nil {
		return err.Error(), true, false
	}
	if !ok { // claimed since b was loaded
		return "Already claimed.", false, false
	}
	return "Set complete! The Earth God pays " + PriceText(s.Reward) + ".", false, true
}

// payOwed pays a claimed set for its members mastered since the claim.
func payOwed(store *wiki.Store, s journey.CardSet, owed []string) (note string, isErr, paid bool) {
	n, err := store.PayMembers(s.ID, owed, wiki.Wallet(s.Each))
	switch {
	case err != nil:
		return err.Error(), true, false
	case n == 0: // paid since b was loaded
		return "Already claimed.", false, false
	}
	pay := journey.Price{Tongqian: s.Each.Tongqian * n, Yuanbao: s.Each.Yuanbao * n}
	return fmt.Sprintf("%d mastered since the claim! The Earth God pays %s.", n, PriceText(pay)), false, true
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
