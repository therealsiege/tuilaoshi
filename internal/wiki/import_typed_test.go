package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A doc that is good YAML but the wrong shape for what reads it (a list
// where the cleared stages map goes, a word where a setting's yes/no goes)
// stops the import, instead of hiding every journey or the game's start.
func TestAnImportedDocOfTheWrongShapeStopsTheImport(t *testing.T) {
	for name, body := range map[string]string{
		"saves/x.yaml":  "name: x\ncleared: [3]\n",
		"journey.yaml":  "cleared: [3]\n",
		"settings.yaml": "speech: [yes]\n",
		"study.yaml":    "bounties_paid: 3\n",
		"forge.yaml":    "河: 3\n",
	} {
		t.Run(name, func(t *testing.T) {
			store := NewStore(t.TempDir())
			if _, err := store.NewSave("mine", time.Now()); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "saves"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := store.Import(dir); err == nil {
				t.Error("imported a doc of the wrong shape")
			}
			if _, err := store.Saves(); err != nil {
				t.Errorf("the journeys can't be read after the import: %v", err)
			}
			if _, err := store.Settings(); err != nil {
				t.Errorf("the settings can't be read after the import: %v", err)
			}
		})
	}
}
