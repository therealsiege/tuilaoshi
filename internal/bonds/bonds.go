// Package bonds holds the rules of the party's bonds (Persona-style social
// links) with the four disciples, free of any screen: who is in the party
// and how far each bond has come, which scenes a rank opens, talking with
// a companion in Chinese, and the idiom-chain duel (成语接龙). The Mac's
// party screen and the phone both play by these rules; Claude, which
// speaks for the companions, is passed in by the caller.
package bonds

import (
	"errors"
	"math/rand"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Member is a disciple with their bond.
type Member struct {
	journey.Companion
	Bond   journey.Bond
	Points int
}

// Rank is the member's bond rank index (see journey.BondRanks).
func (m Member) Rank() int { return journey.BondRankFor(m.Points) }

// Upgraded reports whether the member's assist is upgraded.
func (m Member) Upgraded() bool { return m.Rank() >= journey.BondUpgradeRank }

// Members is the party with each disciple's bond points; the error joins
// any trouble reading the cleared stages or the bonds.
func Members(store *wiki.Store) ([]Member, error) {
	cleared, clearedErr := store.ClearedStages()
	points, bondErr := store.BondPoints()
	var out []Member
	for _, c := range journey.Party(cleared) {
		if b := journey.BondFor(c.Name); b != nil {
			out = append(out, Member{Companion: c, Bond: *b, Points: points[c.Name]})
		}
	}
	return out, errors.Join(clearedErr, bondErr)
}

// Find is the member called name, or nil.
func Find(members []Member, name string) *Member {
	for i := range members {
		if members[i].Name == name {
			return &members[i]
		}
	}
	return nil
}

// SceneOpen reports whether a member's scene n (from 0) can be read, and
// if not, why ("" when there is no such scene).
func SceneOpen(m Member, n int) (bool, string) {
	switch {
	case !m.Unlocked:
		return false, m.Name + " hasn't joined the pilgrimage yet."
	case n < 0 || n >= len(m.Bond.Scenes):
		return false, ""
	case m.Rank() < n+1:
		return false, "This scene opens at bond rank " + journey.BondRanks[n+1].Name + "."
	}
	return true, ""
}

// TalkRefusal is why a member can't be talked with yet, or "".
func TalkRefusal(m Member) string {
	if !m.Unlocked {
		return m.Name + " hasn't joined the pilgrimage yet."
	}
	return ""
}

// DuelRefusal is why a member can't be duelled yet, or "". The Monkey
// King duels before joining, as he talks over his episodes.
func DuelRefusal(m Member) string {
	if !m.Unlocked && m.Name != episode.Talker {
		return m.Name + " hasn't joined the pilgrimage yet; " + episode.Talker + " will duel any time."
	}
	return ""
}

// TalkWords is how many study words a conversation is built around.
const TalkWords = 3

// StudyWords picks words still being learned (review interval under two
// weeks), or any words when there are too few. Pass the cards being
// studied (wiki.Store.StudyCards): an unreviewed card's frontmatter
// interval doesn't make it a word being learned.
func StudyWords(cards []model.Card, rng *rand.Rand) []model.Card {
	var learning, all []model.Card
	for _, c := range cards {
		if c.Chinese == "" || c.English == "" {
			continue
		}
		all = append(all, c)
		if c.ReviewInterval >= 1 && c.ReviewInterval < 14 {
			learning = append(learning, c)
		}
	}
	pool := learning
	if len(pool) < TalkWords {
		pool = all
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:min(TalkWords, len(pool))]
}
