package wiki

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// saveTrigger makes the progress file refuse something, by an SQL trigger.
func saveTrigger(t *testing.T, store *Store, trigger string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, progressFile)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(trigger); err != nil {
		t.Fatal(err)
	}
}

// A save whose delete fails is still the one being played, so the
// journey's next write goes to it, not to a stray journey.yaml.
func TestADeleteThatFailsKeepsTheSaveInPlay(t *testing.T) {
	store := NewStore(t.TempDir())
	id, err := store.NewSave("first", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	saveTrigger(t, store, `CREATE TRIGGER no_delete BEFORE DELETE ON docs WHEN OLD.name LIKE 'saves/%'
		BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	if err := store.DeleteSave(id); err == nil {
		t.Fatal("the delete didn't fail")
	}
	if store.Save != id {
		t.Errorf("playing %q after a failed delete, want %q", store.Save, id)
	}
}

// A save that can't be marked played, or started, leaves the one being
// played as it was.
func TestASaveThatFailsToOpenLeavesTheOneInPlay(t *testing.T) {
	store := NewStore(t.TempDir())
	t0 := time.Now()
	first, err := store.NewSave("first", t0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.NewSave("second", t0.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	saveTrigger(t, store, `CREATE TRIGGER no_write BEFORE UPDATE ON docs WHEN NEW.name LIKE 'saves/%'
		BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	if err := store.UseSave(first, t0.Add(time.Minute)); err == nil {
		t.Fatal("UseSave didn't fail")
	}
	if store.Save != second {
		t.Errorf("playing %q after UseSave failed, want %q still", store.Save, second)
	}
	saveTrigger(t, store, `CREATE TRIGGER no_new BEFORE INSERT ON docs WHEN NEW.name LIKE 'saves/%'
		BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	if _, err := store.NewSave("third", t0.Add(2*time.Minute)); err == nil {
		t.Fatal("NewSave didn't fail")
	}
	if store.Save != second {
		t.Errorf("playing %q after NewSave failed, want %q still", store.Save, second)
	}
}
