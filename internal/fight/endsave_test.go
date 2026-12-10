package fight

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// blockSessions makes session files fail to write until the returned
// function is called: a file stands where the sessions folder goes.
func blockSessions(t *testing.T, store *wiki.Store) (unblock func()) {
	t.Helper()
	path := filepath.Join(store.Dir, "sessions")
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

// sessionFiles counts the session files written.
func sessionFiles(t *testing.T, store *wiki.Store) int {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(store.Dir, "sessions"))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

// A battle whose session couldn't be saved when it ended is saved when it
// is left, once the trouble has passed: leaving an ended battle used to
// skip the save, and its answers were lost.
func TestLeavingAnEndedBattleSavesWhatItCouldNot(t *testing.T) {
	store := testWiki(t, 0, 0)
	r, err := Encounter(store, journey.SoldiersAt(1)[0], "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	unblock := blockSessions(t, store)
	fightOut(t, r, true)
	if r.Result.Err == nil {
		t.Fatal("a battle that couldn't be saved said it was")
	}
	unblock()
	if err := r.Leave(); err != nil {
		t.Fatal(err)
	}
	if n := sessionFiles(t, store); n != 1 {
		t.Errorf("left after a failed save: %d session files, want 1", n)
	}
	if err := r.Leave(); err != nil || sessionFiles(t, store) != 1 {
		t.Errorf("leaving again wrote the session again: %d files (%v)", sessionFiles(t, store), err)
	}
}

// A stage soldier's fight that couldn't be saved is saved before the next
// foe, or the next foe waits: going on used to start a fresh session and
// drop the fallen soldier's answers.
func TestTheNextFoeWaitsForTheLastFightsSave(t *testing.T) {
	store := testWiki(t, 0, 0)
	r, err := Stage(store, "adaptive", seeded())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Gauntlet) == 0 {
		t.Fatal("stage 1 should have soldiers")
	}
	unblock := blockSessions(t, store)
	fightOut(t, r, true)
	if r.Result.Err == nil || !r.Result.Won {
		t.Fatalf("the first soldier's fight: %+v", r.Result)
	}
	if err := r.NextFoe(); err == nil {
		t.Fatal("went on to the next foe with the last fight unsaved")
	}
	if r.Foe != 0 || r.Result == nil {
		t.Fatalf("a refused next foe moved on: foe %d, result %+v", r.Foe, r.Result)
	}
	unblock()
	if err := r.NextFoe(); err != nil {
		t.Fatal(err)
	}
	if r.Foe != 1 || sessionFiles(t, store) != 1 {
		t.Errorf("next foe after the trouble passed: foe %d, %d session files, want 1, 1", r.Foe, sessionFiles(t, store))
	}
}
