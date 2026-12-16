package wiki

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// One device's folder that won't import doesn't keep this one from
// merging the others and writing its own export: the bad folder is
// reported, by name, after.
func TestABadFolderDoesntStopTheSync(t *testing.T) {
	root := t.TempDir()
	studio, laptop := newTestStore(t), newTestStore(t)
	review(t, laptop, "characters/shu1.md", model.DiffGood, time.Now())
	if err := laptop.Sync(root, "laptop"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "broken"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "broken", exportUpdated), []byte("{not: [yaml"), 0600); err != nil {
		t.Fatal(err)
	}
	err := studio.Sync(root, "studio")
	var failed FolderErrors
	if !errors.As(err, &failed) || failed["broken"] == nil || len(failed) != 1 {
		t.Fatalf("sync error %v: want the broken folder reported, alone", err)
	}
	if _, err := os.Stat(filepath.Join(root, "studio", exportUpdated)); err != nil {
		t.Errorf("no export written: %v", err)
	}
	if sch, err := studio.readSchedules(); err != nil || sch["characters/shu1.md"].LastReviewed == "" {
		t.Errorf("the laptop's review wasn't merged past the broken folder: %v", err)
	}
}
