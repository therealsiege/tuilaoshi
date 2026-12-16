package wiki

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// A schedule with no next review (one kept from the YAML files the
// progress file replaced, say) is due, as the reviews count it: the
// forecast counts it today too.
func TestTheForecastCountsAScheduleWithNoDateAsDueToday(t *testing.T) {
	s := NewStore(t.TempDir())
	s.Progress = t.TempDir()
	defer s.Close() //nolint:errcheck // a test's store
	page := "---\ntype: vocabulary\nlevel: HSK2\n---\n\n# Food\n\n| Word | Pinyin | English |\n|------|--------|---------|\n| 菜单 | càidān | menu |\n"
	if err := os.MkdirAll(filepath.Join(s.Dir, "vocabulary"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "vocabulary", "food.md"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}
	cards, err := s.DrillableCards()
	if err != nil || len(cards) != 1 {
		t.Fatalf("%d cards %v", len(cards), err)
	}
	now := time.Now()
	if err := s.RecordReview(&cards[0], model.DiffGood, now); err != nil {
		t.Fatal(err)
	}
	db, err := s.progress()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE schedules SET next_review = ''`); err != nil {
		t.Fatal(err)
	}
	due, err := DueItems(s, now)
	if err != nil {
		t.Fatal(err)
	}
	f, err := s.DueForecast(now, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || f[0] != 1 {
		t.Errorf("due today %d, forecast for today %d: want both 1", len(due), f[0])
	}
}

// No days asked for is an empty forecast, not a panic.
func TestAForecastOfNoDaysIsEmpty(t *testing.T) {
	s := NewStore(t.TempDir())
	s.Progress = t.TempDir()
	defer s.Close() //nolint:errcheck // a test's store
	if f, err := s.DueForecast(time.Now(), 0); err != nil || len(f) != 0 {
		t.Errorf("forecast %v, %v", f, err)
	}
}
