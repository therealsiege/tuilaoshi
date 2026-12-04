package wiki

import (
	"os"
	"path/filepath"
	"testing"
)

// An import of the old YAML files that fails is tried again at the next
// open, rather than leaving an empty progress file in their place.
func TestFailedImportIsTriedAgain(t *testing.T) {
	dir := t.TempDir()
	words := filepath.Join(dir, wordScheduleFile)
	study := filepath.Join(dir, studyFile)
	for path, body := range map[string]string{words: "{broken", study: "first_day: 2026-01-02\n"} {
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	first := NewStore(dir)
	if _, _, err := first.readDoc(studyFile); err == nil {
		t.Fatal("a broken word schedule opened without an error")
	}
	good := "vocabulary/a.md#水:\n  last_reviewed: \"2026-01-02\"\n  review_interval: 3\n  next_review: \"2026-01-05\"\n"
	if err := os.WriteFile(words, []byte(good), 0644); err != nil {
		t.Fatal(err)
	}
	second := NewStore(dir)
	t.Cleanup(func() { _ = second.Close() }) //nolint:errcheck // test cleanup
	if _, ok, err := second.readDoc(studyFile); err != nil || !ok {
		t.Fatalf("study progress after the retry: ok %v, err %v; want it imported", ok, err)
	}
	var next string
	if err := second.db.QueryRow(`SELECT next_review FROM schedules`).Scan(&next); err != nil || next != "2026-01-05" {
		t.Fatalf("schedule after the retry: %q, %v", next, err)
	}
}

// A progress file that already holds something never takes in stray YAML.
func TestImportLeavesUsedProgressAlone(t *testing.T) {
	dir := t.TempDir()
	first := NewStore(dir)
	if err := first.writeDoc(settingsFile, []byte("new: 5\n")); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	stray := filepath.Join(dir, studyFile)
	if err := os.WriteFile(stray, []byte("a: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	second := NewStore(dir)
	t.Cleanup(func() { _ = second.Close() }) //nolint:errcheck // test cleanup
	if _, ok, err := second.readDoc(studyFile); err != nil || ok {
		t.Fatalf("stray YAML imported: ok %v, err %v", ok, err)
	}
	if _, err := os.Stat(stray); err != nil {
		t.Fatal(err)
	}
}

// A moved word list keeps its schedules even when moving them fails once.
func TestMovedPageKeepsItsSchedules(t *testing.T) {
	dir := t.TempDir()
	const old = "vocabulary/festivals.md"
	store := NewStore(dir)
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() }) //nolint:errcheck // test cleanup
	if err := os.MkdirAll(filepath.Join(dir, "vocabulary"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, old), []byte("# Festivals\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO schedules (card_id) VALUES ('` + old + `#月饼')`,
		`CREATE TRIGGER stuck BEFORE UPDATE ON schedules BEGIN SELECT RAISE(ABORT, 'disk full'); END`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.moveGeneratedPages(db); err == nil {
		t.Fatal("the failed update wasn't reported")
	}
	if _, err := db.Exec(`DROP TRIGGER stuck`); err != nil {
		t.Fatal(err)
	}
	if err := store.moveGeneratedPages(db); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.QueryRow(`SELECT card_id FROM schedules`).Scan(&id); err != nil || id != festivalPage+"#月饼" {
		t.Fatalf("schedule is under %q (%v), want %q", id, err, festivalPage+"#月饼")
	}
}

// A moved word list takes its words' answers along with their schedules,
// so the history is still under the card's id (#579).
func TestMovedPageKeepsItsReviews(t *testing.T) {
	dir := t.TempDir()
	const old = "vocabulary/chengyu-duels.md"
	store := NewStore(dir)
	db, err := store.progress()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() }) //nolint:errcheck // test cleanup
	if err := os.MkdirAll(filepath.Join(dir, "vocabulary"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, old), []byte("# Idioms\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO schedules (card_id) VALUES ('` + old + `#画蛇添足')`,
		`INSERT INTO reviews (card_id, at, rating, interval_was, interval_now) VALUES ('` + old + `#画蛇添足', '2026-12-01T09:00:00Z', 2, 1, 3)`,
		`INSERT INTO reviews (card_id, at, rating, interval_was, interval_now) VALUES ('vocabulary/food.md#饭', '2026-12-01T09:00:00Z', 2, 1, 3)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.moveGeneratedPages(db); err != nil {
		t.Fatal(err)
	}
	var moved, other int
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ?`, idiomPage+"#画蛇添足").Scan(&moved); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = 'vocabulary/food.md#饭'`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	if moved != 1 || other != 1 {
		t.Errorf("%d answers under the moved card, %d under another page's; want 1 and 1", moved, other)
	}
}
