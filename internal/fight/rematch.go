package fight

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Two bosses come back off the road, at camp, as practice (full HP, no
// wounds, a rematch after a loss):
//
//   - The Inner Demon (心魔) is made of the week's missed words, stronger
//     the more there are, and wakes once journey.InnerDemonWakes gather.
//     The first win each week pays InnerDemonPay and an ingot (Pay).
//   - A nightmare (梦魇) brings back a beaten boss, half as strong again,
//     asking only the learner's weakest words. The first nightmare win
//     against each boss pays a silver ingot (Pay).

// InnerDemonHPEach is the Inner Demon's HP per missed word.
const InnerDemonHPEach = 4

// MissedThisWeek returns the cards answered wrong since Monday.
func MissedThisWeek(store *wiki.Store, now time.Time) ([]model.Card, error) {
	cards, err := store.DrillableCards()
	if err != nil {
		return nil, err
	}
	byID := map[string]model.Card{}
	for _, c := range cards {
		byID[c.ID] = c
	}
	var missed []model.Card
	for _, id := range store.MissedSince(journey.WeekStart(now)) {
		if c, ok := byID[id]; ok && c.Chinese != "" {
			missed = append(missed, c)
		}
	}
	return missed, nil
}

// InnerDemonBattle is the fight with the Inner Demon made of missed.
func InnerDemonBattle(missed []model.Card, mastered int) *rpg.Battle {
	b := rpg.NewBossBattle(missed, journey.InnerDemon, mastered)
	b.Enemy.HP += InnerDemonHPEach * len(missed)
	b.Enemy.MaxHP = b.Enemy.HP
	return b
}

// NightmareBoss is the boss a nightmare would bring back: the first
// beaten boss not yet beaten in a nightmare, else the latest beaten; nil
// before any boss is beaten.
func NightmareBoss(store *wiki.Store, counts journey.Counts, cleared map[int]string) *journey.Boss {
	col, err := store.Nightmares()
	if err != nil {
		return nil
	}
	var last *journey.Boss
	for _, b := range journey.Bosses(counts, cleared) {
		if !b.Defeated {
			continue
		}
		b := b
		if !slices.Contains(col, b.Name) {
			return &b
		}
		last = &b
	}
	return last
}

// NightmareBattle is the nightmare rematch with boss, asking the weakest
// of cards.
func NightmareBattle(cards []model.Card, boss journey.Boss, mastered int) (*rpg.Battle, []model.Card) {
	weak := rpg.WeakCards(cards)
	return rpg.NewNightmareBattle(weak, journey.BossEntry(boss), mastered), weak
}

// camp readies a fight at camp: practice, so no wounds carry and a loss
// carries no one back to town.
func camp(store *wiki.Store, setting string, rng *rand.Rand) (*Run, error) {
	r, _, err := load(store, setting, rng)
	if err != nil {
		return nil, err
	}
	r.For.Road = false
	return r, nil
}

// InnerDemon readies the fight with the week's Inner Demon, once enough
// missed words have woken it.
func InnerDemon(store *wiki.Store, setting string, rng *rand.Rand) (*Run, error) {
	missed, err := MissedThisWeek(store, time.Now())
	if err != nil {
		return nil, err
	}
	if len(missed) < journey.InnerDemonWakes {
		return nil, fmt.Errorf("the Inner Demon sleeps: it wakes when %d missed words gather this week (%d so far)", journey.InnerDemonWakes, len(missed))
	}
	r, err := camp(store, setting, rng)
	if err != nil {
		return nil, err
	}
	r.For.Inner, r.cards = true, missed
	r.Battle = InnerDemonBattle(missed, r.mastered)
	return r, r.begin()
}

// Nightmare readies a nightmare rematch with the boss NightmareBoss names.
func Nightmare(store *wiki.Store, setting string, rng *rand.Rand) (*Run, error) {
	pages, err := store.ListPages()
	if err != nil {
		return nil, err
	}
	r, err := camp(store, setting, rng)
	if err != nil {
		return nil, err
	}
	boss := NightmareBoss(store, journey.CountProgress(pages), r.For.Cleared)
	if boss == nil {
		return nil, errors.New("no boss is beaten yet to come back in a nightmare")
	}
	// The words being studied and today's new ones, as on the Mac: every
	// unstudied word keeps its page's short interval, so WeakCards would
	// count the whole wiki as weak.
	cards, err := store.StudyPool(time.Now(), journey.MinStageWords)
	if err != nil {
		return nil, err
	}
	r.For.Nightmare = boss.Name
	r.Battle, r.cards = NightmareBattle(cards, *boss, r.mastered)
	return r, r.begin()
}
