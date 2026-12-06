package assess

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

// A level check whose results couldn't be written to overview.md isn't
// marked taken: the dashboard would stop suggesting it while nothing of it
// was kept (#880). Once the results save, it is.
func TestACheckIsMarkedTakenOnlyOnceItsResultsSave(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"overview.md":     "# Overview\n\n## Current Level Assessment\n_Pending_\n\n## Roadmap\n",
		"characters/a.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 书\n\n- **Character**: 书\n- **Pinyin**: shū\n- **Meaning**: book\n",
		"characters/b.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 水\n\n- **Character**: 水\n- **Pinyin**: shuǐ\n- **Meaning**: water\n",
		"characters/c.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 火\n\n- **Character**: 火\n- **Pinyin**: huǒ\n- **Meaning**: fire\n",
		"characters/d.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 山\n\n- **Character**: 山\n- **Pinyin**: shān\n- **Meaning**: mountain\n",
	})
	skills, err := LoadSkills(store)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCheck(skills, rand.New(rand.NewSource(1)))
	for i := 0; !c.Done() && i < 50; i++ {
		c.Answer(c.Question.Correct)
	}
	page := filepath.Join(store.Dir, OverviewPage)
	good, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(page); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(store, sitAt); err == nil {
		t.Fatal("results that couldn't be written said they were saved")
	}
	if taken, err := store.Assessed(); err != nil || taken {
		t.Fatalf("check marked taken with its results unsaved: taken %v, err %v", taken, err)
	}
	if err := os.WriteFile(page, good, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(store, sitAt); err != nil {
		t.Fatal(err)
	}
	if taken, err := store.Assessed(); err != nil || !taken {
		t.Errorf("check not marked taken once saved: taken %v, err %v", taken, err)
	}
	if got := SavedEstimate(store); got != 3 {
		t.Errorf("saved estimate %d", got)
	}
}
