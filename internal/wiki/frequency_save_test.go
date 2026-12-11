package wiki

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// A day's frequency words whose day can't be saved aren't added again on
// every return to camp: the words and the day stand or fall together, and
// once the save works the day's words come in once.
func TestFrequencyWordsWhoseDayCantBeSavedArentAddedAgain(t *testing.T) {
	store := NewStore(t.TempDir())
	var list []FreqWord
	for i, w := range []string{"妖怪", "法宝", "修行", "师父", "徒弟", "经书", "取经", "降妖"} {
		list = append(list, FreqWord{Word: w, Count: 900 - i, Pinyin: "p", Meaning: "m"})
	}
	data, err := yaml.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(store.Dir, "private"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, FrequencyFile), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.readStudy(); err != nil { // opens the progress file
		t.Fatal(err)
	}
	freqDB(t, store, `CREATE TRIGGER no_study_in BEFORE INSERT ON docs WHEN NEW.name = 'study.yaml' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	freqDB(t, store, `CREATE TRIGGER no_study_up BEFORE UPDATE ON docs WHEN NEW.name = 'study.yaml' BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	now := time.Now()
	for range 3 { // camp refreshed three times while the save fails
		if _, err := store.IntroduceFrequency(2, now); err == nil {
			t.Fatal("the failed save wasn't reported")
		}
	}
	freqDB(t, store, `DROP TRIGGER no_study_in; DROP TRIGGER no_study_up`)
	if _, err := store.IntroduceFrequency(2, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.IntroduceFrequency(2, now); err != nil {
		t.Fatal(err)
	}
	cards, err := store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range cards {
		if FrequencyPage(c.ID) {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d frequency words in the reviews, want today's 2", n)
	}
}

// freqDB runs SQL against the progress file, to make it refuse a save.
func freqDB(t *testing.T, store *Store, stmt string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(store.Dir, progressFile)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // test
	if _, err := db.Exec(stmt); err != nil {
		t.Fatal(err)
	}
}
