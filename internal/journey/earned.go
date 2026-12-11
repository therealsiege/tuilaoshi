package journey

import (
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Achievements reads every achievement from the store. It reads the whole
// review log, so only the screens that show achievements call it; the
// rest of the game's state is Calculate's.
func Achievements(store *wiki.Store) ([]Achievement, error) {
	pages, err := store.ListPages()
	if err != nil {
		return nil, err
	}
	st := studyStats{mastered: CountMastered(pages), streak: store.Streak(), chars: readCharSets(pages)}
	if st.totalReviewed, err = store.ReviewCount(); err != nil {
		return nil, err
	}
	lapsed, err := store.LapsedCards()
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		if IsMastered(p) && !lapsed[p.Path] {
			st.noLeech++
		}
	}
	if st.habits, err = store.ReviewHabits(PerfectDayReviews, time.Local); err != nil {
		return nil, err
	}
	return buildAchievements(st), nil
}

// NewlyEarned is the achievements earned since the last look, each given
// once (Store.NewlyEarned): the first look gives none, taking what was
// already earned as known.
func NewlyEarned(store *wiki.Store) ([]Achievement, error) {
	all, err := Achievements(store)
	if err != nil {
		return nil, err
	}
	var earned []string
	byName := map[string]Achievement{}
	for _, a := range all {
		if a.Earned {
			earned = append(earned, a.Name)
			byName[a.Name] = a
		}
	}
	fresh, err := store.NewlyEarned(earned)
	if err != nil {
		return nil, err
	}
	out := make([]Achievement, 0, len(fresh))
	for _, name := range fresh {
		out = append(out, byName[name])
	}
	return out, nil
}
