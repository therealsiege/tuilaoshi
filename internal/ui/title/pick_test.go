package title

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// The journey picked in the load list stays picked when the list comes
// back in a new order (it was just played, so it sorts first), so d d
// deletes the journey that was picked, not whatever took its place.
func TestTheLoadListKeepsThePickedJourney(t *testing.T) {
	store := uitest.Wiki(t, nil)
	var ids []string
	for i, name := range []string{"oldest", "middle", "newest"} {
		id, err := store.NewSave(name, day.Add(time.Duration(i-3)*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	m := titleFor(t, store)
	m, _ = m.Update(down)
	m, _ = m.Update(down) // Load
	m, _ = m.Update(enter)
	m, _ = m.Update(down)
	m, _ = m.Update(down) // oldest, at the bottom
	if m.saves[m.pick].ID != ids[0] {
		t.Fatalf("picked %s, want the oldest", m.saves[m.pick].Name)
	}
	if err := store.UseSave(ids[0], day); err != nil { // played: it sorts first now
		t.Fatal(err)
	}
	if m = m.Refresh(); m.saves[m.pick].ID != ids[0] {
		t.Errorf("after the list came back, picked %s, want oldest", m.saves[m.pick].Name)
	}
}

// A new journey's default name is one no journey has, after a delete too.
func TestANewJourneysDefaultNameIsUnused(t *testing.T) {
	store := uitest.Wiki(t, nil)
	first, err := store.NewSave("第1次西行", day.Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.NewSave("第2次西行", day.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteSave(first); err != nil {
		t.Fatal(err)
	}
	m := titleFor(t, store)
	m, _ = m.Update(down) // New
	m, _ = m.Update(enter)
	m.Update(enter) // the default name
	saves, err := store.Saves()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, s := range saves {
		if seen[s.Name] {
			t.Errorf("two journeys named %s: %+v", s.Name, saves)
		}
		seen[s.Name] = true
	}
}
