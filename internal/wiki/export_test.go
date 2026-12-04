package wiki

import (
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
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

// Two reviews of one card in the same second both come through an import,
// and importing the same folder again adds neither twice.
func TestImportKeepsTwoReviewsOfACardInOneSecond(t *testing.T) {
	here := NewStore(t.TempDir())
	at := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	card := model.Card{ID: "vocabulary/x.md#书", Chinese: "书", Introduced: at}
	if err := here.RecordReview(&card, model.DiffAgain, at); err != nil {
		t.Fatal(err)
	}
	if err := here.RecordReview(&card, model.DiffGood, at.Add(300*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := here.Export(out); err != nil {
		t.Fatal(err)
	}
	there := NewStore(t.TempDir())
	count := func() (n int) {
		t.Helper()
		db, err := there.progress()
		if err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, card.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for i := range 2 {
		if err := there.Import(out); err != nil {
			t.Fatal(err)
		}
		if n := count(); n != 2 {
			t.Errorf("import %d: %d reviews of the card, want both of the 2 made in one second", i+1, n)
		}
	}
}
