package fight

import (
	"math/rand"

	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Words is what battles ask while stage s is being worked on: its theme's
// words, the latest episode's, and the frequency list's still being
// learned, from pool (the words being studied, under the gentle start);
// and how many of the theme's are learned, out of all of cards.
func Words(store *wiki.Store, s journey.Stage, pages []model.Page, pool, cards []model.Card) ([]model.Card, journey.WordProgress) {
	words := journey.StageCards(s, pages, pool)
	if opened, err := episode.OpenedNow(store); err == nil {
		words = episode.WithLatest(words, pool, opened)
	}
	return withFrequency(words, pool), journey.StageProgress(s, pages, cards)
}

// frequencyInBattle caps how many frequency-list words a battle adds.
const frequencyInBattle = 20

// withFrequency adds the frequency-list words still being learned to a
// battle's cards, so the road quizzes the words the list introduced.
func withFrequency(cards, all []model.Card) []model.Card {
	have := map[string]bool{}
	for _, c := range cards {
		have[c.ID] = true
	}
	added := 0
	for _, c := range all {
		if added == frequencyInBattle {
			break
		}
		if wiki.FrequencyPage(c.ID) && c.ReviewInterval < journey.LearnedInterval() && !have[c.ID] {
			cards = append(cards, c)
			added++
		}
	}
	return cards
}

// Difficulty is the battles' difficulty for the learner's setting
// (wiki.Settings.Difficulty): adapted to recent accuracy (pct, percent
// right), or held gentler or sterner. pct is -1 when no accuracy set it:
// the setting chose, or too few answers to adapt to.
func Difficulty(store *wiki.Store, setting string) (d rpg.Difficulty, pct int) {
	switch setting { // the learner's setting overrides adapting
	case "gentler":
		return rpg.Easier, -1
	case "sterner":
		return rpg.Harder, -1
	}
	right, answered := store.RecentAnswers(rpg.RecentAnswers)
	d = rpg.DifficultyFor(right, answered)
	if !rpg.Adapts(answered) {
		return d, -1
	}
	return d, rpg.Percent(right, answered)
}

// Abilities puts in play the enemy's abilities, the party's who can help
// (a companion ill on the trail can't), worn gear and bond upgrades, and
// an easier battle's extra reveal, and raises the player's HP by gear. It
// returns how the intro describes each, and the last error reading the
// store (a nil store skips gear, bonds and the trail). spirit is the
// radical of a hidden spirit's family, if one is fought.
func Abilities(store *wiki.Store, b *rpg.Battle, cleared map[int]string, d rpg.Difficulty, pct int, spirit string) ([]string, error) {
	party, ill, err := AbleParty(store, cleared)
	e, lines := rpg.EffectsFor(Enemy(b), party)
	for _, name := range ill {
		lines = append(lines, name+" is ill on the trail and can't help (rest at an inn)")
	}
	if store != nil {
		kit, kitErr := store.Kit()
		err = last(err, kitErr)
		lines = append(lines, rpg.AddGear(&e, journey.Worn(kit.Worn))...)
		bonds, bondErr := store.BondPoints()
		err = last(err, bondErr)
		lines = append(lines, rpg.AddUpgrades(&e, party, bonds)...)
	}
	if spirit != "" {
		lines = append(lines, "A hidden spirit, drawn out by your mastery of "+spirit+": every question uses "+spirit+" characters")
	}
	if says := d.Says(pct); says != "" {
		if d == rpg.Easier {
			e.Reveals++
		}
		lines = append(lines, says)
	}
	b.SetEffects(e)
	b.Player.MaxHP += e.BonusHP
	b.Player.HP = b.Player.MaxHP
	return lines, err
}

// AbleParty is the party as it can help in battle: a companion too ill on
// the trail (health 0) sits this one out. It also names the ill.
func AbleParty(store *wiki.Store, cleared map[int]string) ([]journey.Companion, []string, error) {
	party := journey.Party(cleared)
	if store == nil {
		return party, nil, nil
	}
	t, _, err := journey.LoadTrail(store, cleared)
	if err != nil {
		return party, nil, err
	}
	var ill []string
	for i, c := range party {
		if c.Unlocked && t.Ill(c.Name) {
			party[i].Unlocked = false
			ill = append(ill, c.Name)
		}
	}
	return party, ill, nil
}

// A stage is a gauntlet: its soldiers one after another, then its demon.
// The player's HP carries from fight to fight, with a little rest between
// (Rested), and only beating the demon clears the stage.

// RestShare is the share of max HP, in percent, regained between fights.
const RestShare = 25

// Gauntlet lines up stage n's soldiers, one more when battles are harder.
func Gauntlet(n int, d rpg.Difficulty, rng *rand.Rand) []journey.Soldier {
	g := journey.Gauntlet(n, rng)
	if d == rpg.Harder {
		g = journey.Reinforce(n, g, rng)
	}
	return g
}

// StageBattle is the fight against stage s's foe-th foe: its soldiers in
// gauntlet order, then its demon or boss.
func StageBattle(cards []model.Card, s journey.Stage, gauntlet []journey.Soldier, foe, mastered int) *rpg.Battle {
	switch {
	case foe < len(gauntlet):
		return rpg.NewSoldierBattle(cards, gauntlet[foe], mastered)
	case s.Boss != nil:
		return rpg.NewBossBattle(cards, s.Opponent, mastered)
	}
	return rpg.NewBattle(cards, s.Opponent, "", mastered)
}

// Rested is the HP carried into a stage's next fight: what was left, and
// a rest's share of most.
func Rested(hp, most int) int { return min(hp+most*RestShare/100, most) }
