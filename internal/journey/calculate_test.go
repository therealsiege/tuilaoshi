package journey

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Calculate counts the stage's words from the one listing it makes, with
// the same result as from cards listed afresh.
func TestCalculateCountsTheStagesWords(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0755); err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		body := fmt.Sprintf("---\ntype: character\nlevel: HSK1\n---\n\n# 字%d\n\n- **Character**: 字%d\n- **Pinyin**: zì\n- **Meaning**: word %d\n", i, i, i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("characters/c%02d.md", i)), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	store := wiki.NewStore(dir)
	state, err := Calculate(store)
	if err != nil {
		t.Fatal(err)
	}
	if state.Stage == nil {
		t.Fatal("no current stage")
	}
	pages, err := store.ListPages()
	if err != nil {
		t.Fatal(err)
	}
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	if want := StageProgress(*state.Stage, pages, cards); !reflect.DeepEqual(state.StageWords, want) || reflect.DeepEqual(want, WordProgress{}) {
		t.Errorf("stage words %+v, want %+v", state.StageWords, want)
	}
}
