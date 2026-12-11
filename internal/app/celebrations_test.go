package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// An achievement earned after the first look is celebrated, once.
func TestANewAchievementIsCelebratedOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "characters"), 0o755); err != nil {
		t.Fatal(err)
	}
	page := "---\ntype: character\nlevel: HSK1\n---\n# 书\n\n**Pinyin**: shū\n**Meaning**: book\n"
	if err := os.WriteFile(filepath.Join(dir, "characters", "shu1.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	store := wiki.NewStore(dir)
	t.Cleanup(func() { store.Close() }) //nolint:errcheck // test
	m := &Model{store: store}
	if _, ok := m.achievementCelebration(); ok {
		t.Fatal("the first look celebrated")
	}
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	c := cards[0]
	if err := store.RecordReview(&c, model.DiffGood, time.Date(2026, 11, 30, 0, 30, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	got, ok := m.achievementCelebration()
	if !ok || !strings.Contains(got.Title, "Night Owl") || got.Chinese != "夜猫子" {
		t.Fatalf("after a review at 00:30: %+v %v", got, ok)
	}
	if _, ok := m.achievementCelebration(); ok {
		t.Error("celebrated twice")
	}
}
