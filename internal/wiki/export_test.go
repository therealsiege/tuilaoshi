package wiki

import (
	"os"
	"path/filepath"
	"strings"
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

// A copy through a FAT or exFAT stick can add AppleDouble files ("._x.yaml")
// beside the export; importing it brings in the journeys, not those files.
func TestImportSkipsTheFilesACopyAddsBeside(t *testing.T) {
	here := NewStore(t.TempDir())
	if _, err := here.NewSave("Wukong", time.Now()); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := here.Export(out); err != nil {
		t.Fatal(err)
	}
	junk := []byte("\x00\x05\x16\x07\x00\x02\x00\x00Mac OS X")
	saves, err := filepath.Glob(filepath.Join(out, "saves", "*.yaml"))
	if err != nil || len(saves) != 1 {
		t.Fatalf("exported saves %v %v", saves, err)
	}
	if err := os.WriteFile(filepath.Join(out, "saves", "._"+filepath.Base(saves[0])), junk, 0644); err != nil {
		t.Fatal(err)
	}
	there := NewStore(t.TempDir())
	if err := there.Import(out); err != nil {
		t.Fatal(err)
	}
	if got, err := there.Saves(); err != nil || len(got) != 1 {
		t.Errorf("saves after import %+v %v, want the one journey", got, err)
	}
}

// A file of the export that isn't YAML (a hand edit gone wrong) stops the
// import with its name, and nothing is read in: one unreadable save would
// otherwise hide every journey on the title screen.
func TestImportRefusesAFileThatIsNotYAML(t *testing.T) {
	here := NewStore(t.TempDir())
	if _, err := here.NewSave("Wukong", time.Now()); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := here.Export(out); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(out, "saves", "broken.yaml")
	if err := os.WriteFile(bad, []byte("name: \"Wukong\nlevel: [3\n"), 0644); err != nil {
		t.Fatal(err)
	}
	there := NewStore(t.TempDir())
	err := there.Import(out)
	if err == nil || !strings.Contains(err.Error(), "saves/broken.yaml") {
		t.Fatalf("import of a broken file: %v, want an error naming it", err)
	}
	if got, err := there.Saves(); err != nil || len(got) != 0 {
		t.Errorf("saves after a refused import %+v %v, want none", got, err)
	}
}
