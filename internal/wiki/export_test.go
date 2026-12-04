package wiki

import (
	"testing"
	"time"
)

// Exporting again into the same folder drops a journey deleted since, so
// importing that folder doesn't bring it back.
func TestExportingAgainLeavesOutADeletedJourney(t *testing.T) {
	here := NewStore(t.TempDir())
	t0 := time.Now()
	first, err := here.NewSave("first", t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := here.NewSave("second", t0.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := here.Export(out); err != nil {
		t.Fatal(err)
	}
	if err := here.DeleteSave(first); err != nil {
		t.Fatal(err)
	}
	if err := here.Export(out); err != nil {
		t.Fatal(err)
	}
	there := NewStore(t.TempDir())
	if err := there.Import(out); err != nil {
		t.Fatal(err)
	}
	saves, err := there.Saves()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range saves {
		if s.ID == first {
			t.Errorf("the deleted journey came back: %+v", saves)
		}
	}
	if len(saves) != 1 {
		t.Errorf("imported %d journeys, want the one kept", len(saves))
	}
}
