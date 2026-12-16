package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJourneysKeepTheirOwnGameButShareStudy(t *testing.T) {
	store := NewStore(t.TempDir())
	t0 := time.Now()
	first, err := store.NewSave("first", t0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RecordStageCleared(1, t0); err != nil {
		t.Fatal(err)
	}
	if err := store.WriteSession(answers(t0, 3, 0)); err != nil { // pays 3 into "first"
		t.Fatal(err)
	}
	second, err := store.NewSave("second", t0.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if cleared, err := store.ClearedStages(); err != nil || len(cleared) != 0 {
		t.Fatalf("a new journey starts with cleared stages %v %v", cleared, err)
	}
	same := answers(t0.Add(time.Minute), 3, 0)
	same.Items = answers(t0, 3, 0).Items // the words already paid today
	if err := store.WriteSession(same); err != nil {
		t.Fatal(err)
	}
	if w, err := store.Wallet(); err != nil || w.Tongqian != 0 {
		t.Errorf("words paid in one journey paid again in another: %+v %v", w, err)
	}

	if err := store.UseSave(first, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if w, err := store.Wallet(); err != nil || w.Tongqian != 3 {
		t.Errorf("first journey's purse %+v %v, want 3", w, err)
	}
	saves, err := store.Saves()
	if err != nil || len(saves) != 2 || saves[0].ID != first || saves[0].Cleared != 1 || saves[1].ID != second {
		t.Fatalf("saves %+v %v; want first (just played, 1 cleared), then second", saves, err)
	}
	if err := store.DeleteSave(second); err != nil {
		t.Fatal(err)
	}
	if saves, err := store.Saves(); err != nil || len(saves) != 1 {
		t.Errorf("after deleting: %+v", saves)
	}
	if err := store.UseSave("../study", t0); err == nil {
		t.Error("UseSave accepted a path")
	}
}

func TestOldJourneyIsAdoptedAsASave(t *testing.T) {
	dir := t.TempDir()
	old := "cleared: {1: \"2026-11-01\"}\ncoins: {tongqian: 40}\nshields: 1\n"
	if err := os.WriteFile(filepath.Join(dir, journeyFile), []byte(old), 0644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(dir)
	saves, err := store.Saves()
	if err != nil || len(saves) != 1 || saves[0].Cleared != 1 || saves[0].Coins.Tongqian != 40 {
		t.Fatalf("adopted saves %+v %v", saves, err)
	}
	if _, err := os.Stat(filepath.Join(dir, journeyFile)); !os.IsNotExist(err) {
		t.Error("the old journey file is still in place")
	}
	if _, shields, err := store.Bounties(time.Now()); err != nil || shields != 1 {
		t.Errorf("study bookkeeping not carried over: %d shields, %v", shields, err)
	}
}

// A journey.yaml arriving (from the iPhone's sync) when the Mac already
// has journey-1 doesn't overwrite it blindly: the copy with the newer
// updated stamp is kept, and journey.yaml goes either way (#573).
func TestAnArrivingJourneyKeepsTheNewerCopyOfTheFirstSave(t *testing.T) {
	mac := "2026-12-01T10:00:00Z"
	for _, tc := range []struct {
		name, phoneAt string
		want          int // tongqian after adopting
	}{
		{"phone older", "2026-11-30T10:00:00Z", 500},
		{"phone newer", "2026-12-02T10:00:00Z", 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(t.TempDir())
			if _, err := store.Saves(); err != nil { // opens the progress
				t.Fatal(err)
			}
			db, err := store.progress()
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range []struct{ name, body, at string }{
				{"saves/journey-1.yaml", "name: Mac\ncreated: \"2026-11-01T09:00:00Z\"\ncoins: {tongqian: 500}\n", mac},
				{journeyFile, "coins: {tongqian: 40}\n", tc.phoneAt},
			} {
				if _, err := db.Exec(`INSERT INTO docs (name, body, updated) VALUES (?, ?, ?)`, d.name, d.body, d.at); err != nil {
					t.Fatal(err)
				}
			}
			saves, err := store.Saves()
			if err != nil || len(saves) != 1 || saves[0].ID != "journey-1" || saves[0].Coins.Tongqian != tc.want {
				t.Fatalf("saves %+v %v, want journey-1 with %d 铜钱", saves, err, tc.want)
			}
			if saves[0].Name != "Mac" || saves[0].Created.Format(time.RFC3339) != "2026-11-01T09:00:00Z" {
				t.Errorf("the save's name or start changed: %q %v", saves[0].Name, saves[0].Created)
			}
			if _, ok, err := store.readDoc(journeyFile); err != nil || ok {
				t.Errorf("journey.yaml still there (%v)", err)
			}
		})
	}
}
