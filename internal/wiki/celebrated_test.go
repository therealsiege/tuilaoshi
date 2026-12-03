package wiki

import (
	"slices"
	"testing"
)

func TestAnAchievementIsCelebratedOnceAndNotOnTheFirstLook(t *testing.T) {
	store := newTestStore(t)
	if fresh, err := store.NewlyEarned([]string{"Century Club"}); err != nil || len(fresh) != 0 {
		t.Fatalf("the first look celebrated %v (%v): earned before is known", fresh, err)
	}
	if fresh, err := store.NewlyEarned([]string{"Century Club", "Night Owl"}); err != nil || !slices.Equal(fresh, []string{"Night Owl"}) {
		t.Errorf("newly earned %v (%v), want Night Owl", fresh, err)
	}
	if fresh, err := store.NewlyEarned([]string{"Century Club", "Night Owl"}); err != nil || len(fresh) != 0 {
		t.Errorf("celebrated again: %v (%v)", fresh, err)
	}
	reopened := NewStore(store.Dir)
	reopened.Progress = store.Progress
	t.Cleanup(func() { reopened.Close() }) //nolint:errcheck // test
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if fresh, err := reopened.NewlyEarned([]string{"Century Club", "Night Owl"}); err != nil || len(fresh) != 0 {
		t.Errorf("reopened, celebrated again: %v (%v)", fresh, err)
	}
}
