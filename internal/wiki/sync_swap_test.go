package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// When the last export can't be fully removed (iCloud holding a file, a
// folder that won't empty), this Mac's folder still ends up a whole
// export, never half the old one, and no hidden copy is left behind.
func TestASyncWhoseOldExportWontGoStillLeavesAWholeOne(t *testing.T) {
	root := t.TempDir()
	store := newTestStore(t)
	if _, err := store.NewSave("first", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.Sync(root, "studio"); err != nil {
		t.Fatal(err)
	}
	stuck := filepath.Join(root, "studio", "saves")
	if err := os.Chmod(stuck, 0o500); err != nil { // its files can't be removed
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error { //nolint:errcheck // cleanup
			if err == nil && info.IsDir() {
				_ = os.Chmod(p, 0o700) //nolint:errcheck // cleanup
			}
			return nil
		})
	})
	_ = store.Sync(root, "studio") //nolint:errcheck // what matters is the folder left
	mine := filepath.Join(root, "studio")
	for _, f := range []string{exportUpdated, exportSchedules} {
		if _, err := os.Stat(filepath.Join(mine, f)); err != nil {
			t.Errorf("this Mac's folder lost %s: %v", f, err)
		}
	}
	if saves, err := filepath.Glob(filepath.Join(mine, "saves", "*.yaml")); err != nil || len(saves) != 1 {
		t.Errorf("this Mac's folder has %d saves (%v), want 1", len(saves), err)
	}
	hidden, err := filepath.Glob(filepath.Join(root, ".studio-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden) > 1 { // only the old export that wouldn't go may wait
		t.Errorf("hidden copies left: %v", hidden)
	}
}
