package wiki

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Backups: the first time the progress file opens each day, a copy is
// written to wiki/backups/progress-YYYY-MM-DD.db, and the newest
// keepBackups are kept. An import is preceded by a copy of its own,
// wiki/backups/before-import-TIME.db, kept the same way. Export writes the progress out as readable files
// (the docs under their old YAML names, schedules.yaml, reviews.csv), and
// Import reads such a folder back in, e.g. on another Mac.
const (
	backupsDir   = "backups"
	keepBackups  = 7
	dailyBackup  = "progress-"
	importBackup = "before-import-"
)

// backupDaily copies the progress file once a day and prunes old copies.
func (s *Store) backupDaily(db *sql.DB, now time.Time) error {
	path := filepath.Join(s.progressDir(), backupsDir, dailyBackup+now.Format(dateFmt)+".db")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return s.backup(db, path, dailyBackup)
}

// backupBeforeImport copies the progress file as it is now, however
// recently the day's copy was made.
func (s *Store) backupBeforeImport(db *sql.DB, now time.Time) error {
	name := importBackup + now.UTC().Format("20060102T150405.000000000") + ".db"
	return s.backup(db, filepath.Join(s.progressDir(), backupsDir, name), importBackup)
}

// backup copies the progress file to path, whole or not at all, and prunes
// the oldest copies whose names start with prefix.
func (s *Store) backup(db *sql.DB, path, prefix string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	// A copy cut short must not pass for a good one, so it gets its name
	// only once it is whole. One left by a crash is written over.
	part := path + ".part"
	if err := os.Remove(part); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("backup: %w", err)
	}
	if _, err := db.Exec(`VACUUM INTO ?`, part); err != nil {
		_ = os.Remove(part) //nolint:errcheck // the copy's error is the one to report
		return fmt.Errorf("backup: %w", err)
	}
	if err := os.Rename(part, path); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	var copies []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".db") {
			copies = append(copies, e.Name())
		}
	}
	sort.Strings(copies) // dated names sort oldest first
	for len(copies) > keepBackups {
		if err := os.Remove(filepath.Join(dir, copies[0])); err != nil {
			return fmt.Errorf("backup: %w", err)
		}
		copies = copies[1:]
	}
	return nil
}

// Export files: every doc under its old name, plus these two.
const (
	exportSchedules = "schedules.yaml"
	exportReviews   = "reviews.csv"
	exportUpdated   = "updated.yaml" // when each doc was last saved, for merging (sync.go)
)

// exportedSchedule is a card's schedule as exported.
type exportedSchedule struct {
	wordSchedule `yaml:",inline"`
	Reps         int     `yaml:"reps,omitempty"`
	Lapses       int     `yaml:"lapses,omitempty"`
	Stability    float64 `yaml:"stability,omitempty"`  // FSRS memory (fsrs.go)
	Difficulty   float64 `yaml:"difficulty,omitempty"` // FSRS memory
	LastAt       string  `yaml:"last_at,omitempty"`    // when it was last answered (RFC 3339), to order same-day reviews
}

// Export writes the learner's progress into dir as readable files.
func (s *Store) Export(dir string) error {
	db, err := s.progress()
	if err != nil {
		return err
	}
	names, err := s.docNames("")
	if err != nil {
		return err
	}
	if err := dropStaleExports(dir, names); err != nil {
		return err
	}
	updated := map[string]string{}
	for _, name := range names {
		body, _, err := s.readDoc(name)
		if err != nil {
			return err
		}
		if at, err := s.docUpdated(name); err == nil {
			updated[name] = at.Format(time.RFC3339)
		}
		if err := writeExport(dir, name, body); err != nil {
			return err
		}
	}
	rows, err := db.Query(`SELECT s.card_id, s.introduced, s.last_reviewed, s.review_interval, s.next_review, s.reps, s.lapses, s.stability, s.difficulty,
		COALESCE((SELECT r.at FROM reviews r WHERE r.card_id = s.card_id ORDER BY julianday(r.at) DESC, r.id DESC LIMIT 1), '') FROM schedules s ORDER BY s.card_id`)
	if err != nil {
		return err
	}
	schedules := map[string]exportedSchedule{}
	for rows.Next() {
		var id string
		var e exportedSchedule
		if err := rows.Scan(&id, &e.Introduced, &e.LastReviewed, &e.ReviewInterval, &e.NextReview, &e.Reps, &e.Lapses, &e.Stability, &e.Difficulty, &e.LastAt); err != nil {
			_ = rows.Close() //nolint:errcheck // the scan error is the one to report
			return err
		}
		schedules[id] = e
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	data, err := yaml.Marshal(schedules)
	if err != nil {
		return err
	}
	if err := writeExport(dir, exportSchedules, data); err != nil {
		return err
	}
	if data, err = yaml.Marshal(updated); err != nil {
		return err
	}
	if err := writeExport(dir, exportUpdated, data); err != nil {
		return err
	}
	deleted, err := s.deletions()
	if err != nil {
		return err
	}
	if len(deleted) > 0 {
		if data, err = yaml.Marshal(deleted); err != nil {
			return err
		}
		if err := writeExport(dir, exportDeleted, data); err != nil {
			return err
		}
	}
	return s.exportReviews(db, filepath.Join(dir, exportReviews))
}

// dropStaleExports removes from dir the docs an earlier export into it
// wrote (its updated.yaml lists them) that are gone now, so importing the
// folder doesn't bring a deleted journey back. Nothing else is touched.
func dropStaleExports(dir string, names []string) error {
	data, err := os.ReadFile(filepath.Join(dir, exportUpdated))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}
	var before map[string]string
	if err := yaml.Unmarshal(data, &before); err != nil {
		return nil //nolint:nilerr // not an export of ours: leave the folder alone
	}
	for name := range before {
		if slices.Contains(names, name) || !strings.HasSuffix(name, ".yaml") || !filepath.IsLocal(filepath.FromSlash(name)) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, filepath.FromSlash(name))); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("export: %w", err)
		}
	}
	return nil
}

func writeExport(dir, name string, body []byte) error {
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	if err := os.WriteFile(path, body, 0644); err != nil {
		return fmt.Errorf("export %s: %w", name, err)
	}
	return nil
}

func (s *Store) exportReviews(db *sql.DB, path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("export reviews: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	w := csv.NewWriter(f)
	if err := w.Write([]string{"card_id", "at", "rating", "interval_was", "interval_now"}); err != nil {
		return err
	}
	rows, err := db.Query(`SELECT card_id, at, rating, interval_was, interval_now FROM reviews ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close() //nolint:errcheck // read-only
	for rows.Next() {
		var id, at string
		var rating, was, now int
		if err := rows.Scan(&id, &at, &rating, &was, &now); err != nil {
			return err
		}
		if err := w.Write([]string{id, at, strconv.Itoa(rating), strconv.Itoa(was), strconv.Itoa(now)}); err != nil {
			return err
		}
	}
	w.Flush()
	return errors.Join(rows.Err(), w.Error())
}

// Import reads an exported folder into the progress file, replacing the
// docs and schedules it holds and adding reviews not already logged. The
// progress file is copied first, as it is then.
func (s *Store) Import(dir string) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	return s.importFolder(dir, false)
}

// importFolder reads an exported folder in. Merging (sync.go) keeps
// whichever copy of each doc and schedule is newer; otherwise the folder's
// replace them.
func (s *Store) importFolder(dir string, merge bool) error {
	db, err := s.progress()
	if err != nil {
		return err
	}
	backup := s.backupDaily
	if !merge {
		backup = s.backupBeforeImport
	}
	if err := backup(db, time.Now()); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	updated := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(dir, exportUpdated)); err == nil {
		if err := yaml.Unmarshal(data, &updated); err != nil {
			return fmt.Errorf("import %s: %w", exportUpdated, err)
		}
	}
	if merge {
		if err := mergeDeletions(tx, dir); err != nil {
			return err
		}
	}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// The export writes no dot-files; a copy may add some beside it
		// (AppleDouble "._x.yaml" on a FAT stick, .Trashes, .git).
		if path != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if name == exportSchedules || name == exportUpdated || name == exportReviews || name == exportDeleted || !strings.HasSuffix(name, ".yaml") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// A doc that doesn't parse, or not into what reads it, would break
		// that reader (one bad save hides every journey; bad settings stop
		// the game starting), so it stops the import instead.
		if err := checkShape(name, body); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		stamp := time.Now().Format(time.RFC3339)
		if merge {
			if fieldMerged(name) {
				stamp = updated[name]
				if stamp == "" {
					return nil
				}
				newer := newerDoc(tx, name, stamp)
				var ours, oursAt string
				switch err := tx.QueryRow(`SELECT body, updated FROM docs WHERE name = ?`, name).Scan(&ours, &oursAt); {
				case errors.Is(err, sql.ErrNoRows):
					if !newer {
						return nil
					}
				case err != nil:
					return err
				default:
					// Both devices may have played since the last sync: keep
					// what each did (syncmerge.go).
					if body, err = mergeDoc(name, []byte(ours), body, newer); err != nil {
						return fmt.Errorf("%s: %w", name, err)
					}
					if string(body) == ours {
						return nil
					}
					if !newer {
						stamp = oursAt
					}
				}
			} else {
				b, at, take, err := mergedDoc(tx, name, body, updated[name])
				if err != nil || !take {
					return err
				}
				body, stamp = b, at
			}
		}
		_, err = tx.Exec(`INSERT INTO docs (name, body, updated) VALUES (?, ?, ?)
			ON CONFLICT(name) DO UPDATE SET body = excluded.body, updated = excluded.updated`,
			name, string(body), stamp)
		return err
	})
	if err != nil {
		return fmt.Errorf("import: %w", err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, exportSchedules)); err == nil {
		var schedules map[string]exportedSchedule
		if err := yaml.Unmarshal(data, &schedules); err != nil {
			return fmt.Errorf("import %s: %w", exportSchedules, err)
		}
		for id, e := range schedules {
			if merge && !newerSchedule(tx, id, e.LastReviewed, e.LastAt) {
				continue
			}
			if _, err := tx.Exec(`INSERT OR REPLACE INTO schedules (card_id, introduced, last_reviewed, review_interval, next_review, reps, lapses, stability, difficulty) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				id, e.Introduced, e.LastReviewed, e.ReviewInterval, e.NextReview, e.Reps, e.Lapses, e.Stability, e.Difficulty); err != nil {
				return fmt.Errorf("import %s: %w", exportSchedules, err)
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := importReviews(tx, filepath.Join(dir, exportReviews)); err != nil {
		return err
	}
	return tx.Commit()
}

func importReviews(tx *sql.Tx, path string) error {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // read-only
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return fmt.Errorf("import %s: %w", exportReviews, err)
	}
	// A review already here is matched by all its fields, and as many times
	// as the file has it: two of one card in the same second are both kept,
	// and importing the same file again adds neither.
	copies := map[[5]string]int{}
	for i, r := range records {
		if i == 0 || len(r) != 5 {
			continue // the header
		}
		key := [5]string(r)
		copies[key]++
		var seen int
		if err := tx.QueryRow(`SELECT count(*) FROM reviews WHERE card_id = ? AND at = ? AND rating = ? AND interval_was = ? AND interval_now = ?`,
			r[0], r[1], r[2], r[3], r[4]).Scan(&seen); err != nil {
			return err
		}
		if seen >= copies[key] {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO reviews (card_id, at, rating, interval_was, interval_now) VALUES (?, ?, ?, ?, ?)`, r[0], r[1], r[2], r[3], r[4]); err != nil {
			return fmt.Errorf("import %s: %w", exportReviews, err)
		}
	}
	return nil
}

// checkShape parses a doc into the type the game reads it as, when it is
// one the game reads typed, and as plain YAML otherwise.
func checkShape(name string, body []byte) error {
	var into any
	switch {
	case name == journeyFile || strings.HasPrefix(name, savesDir+"/"):
		into = &journeyRecord{}
	case name == studyFile:
		into = &studyRecord{}
	case name == settingsFile:
		into = &Settings{}
	case name == forgeFile:
		into = &map[string][]string{}
	case name == storytellerFile:
		into = &storyteller{}
	default:
		into = new(any)
	}
	return yaml.Unmarshal(body, into)
}
