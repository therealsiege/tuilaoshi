package wiki

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Sync between Macs: each Mac exports its progress, as readable files, to
// its own folder in a shared one (iCloud Drive, say), and merges every
// other Mac's folder in: the newer copy of each save and doc wins, a
// card's schedule is the one reviewed last, and reviews are added once.
// The live database never sits in the shared folder.

// Sync merges in every other Mac's folder under root, then writes this
// Mac's progress to root/name.
func (s *Store) Sync(root, name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("bad sync name %q", name)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() && e.Name() != name && !strings.HasPrefix(e.Name(), ".") {
			if err := s.importFolder(filepath.Join(root, e.Name()), true); err != nil {
				return fmt.Errorf("sync from %s: %w", e.Name(), err)
			}
		}
	}
	// Write to a fresh folder, then swap it in, so another Mac never reads
	// half an export.
	tmp, err := os.MkdirTemp(root, "."+name+"-")
	if err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	if err := s.Export(tmp); err != nil {
		_ = os.RemoveAll(tmp) //nolint:errcheck // the export error is the one to report
		return err
	}
	mine := filepath.Join(root, name)
	if err := os.RemoveAll(mine); err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	return os.Rename(tmp, mine)
}

// newerDoc reports whether a doc saved at stamp is newer than this Mac's.
func newerDoc(tx *sql.Tx, name, stamp string) bool {
	var mine string
	if err := tx.QueryRow(`SELECT updated FROM docs WHERE name = ?`, name).Scan(&mine); err != nil {
		return true // this Mac has none
	}
	theirs, err1 := time.Parse(time.RFC3339, stamp)
	ours, err2 := time.Parse(time.RFC3339, mine)
	return err1 == nil && (err2 != nil || theirs.After(ours))
}

// newerSchedule reports whether a card last reviewed on lastReviewed, at
// lastAt, is newer than this device's schedule for it. When both sides know
// the instant of their last answer on that day, the instants decide, so a
// later answer on a device in another time zone wins even if its local date
// is earlier. Otherwise the dates decide. This device knows its last answer
// from its own reviews (the other device's are merged in after this).
func newerSchedule(tx *sql.Tx, id, lastReviewed, lastAt string) bool {
	var mine string
	if err := tx.QueryRow(`SELECT last_reviewed FROM schedules WHERE card_id = ?`, id).Scan(&mine); err != nil {
		return true
	}
	if lastAt == "" {
		return lastReviewed > mine
	}
	var myAt string
	if err := tx.QueryRow(`SELECT COALESCE((SELECT at FROM reviews WHERE card_id = ? ORDER BY julianday(at) DESC, id DESC LIMIT 1), '')`,
		id).Scan(&myAt); err != nil {
		return false
	}
	theirs, ok1 := answeredOn(lastReviewed, lastAt)
	ours, ok2 := answeredOn(mine, myAt)
	switch {
	case ok1 && ok2:
		return theirs.After(ours)
	case lastReviewed != mine:
		return lastReviewed > mine
	default:
		return ok1 // the same day, and this device has no answer on it
	}
}

// answeredOn parses at, the instant of a card's last answer, when it can be
// on date, the local day of the last review: no zone is more than a day
// from UTC. A date set without an answer (from a page) has none on its day.
func answeredOn(date, at string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return time.Time{}, false
	}
	d, err := time.Parse(dateFmt, date)
	if err != nil {
		return time.Time{}, false
	}
	off := t.UTC().Truncate(24 * time.Hour).Sub(d)
	return t, off >= -24*time.Hour && off <= 24*time.Hour
}

// deletedDoc lists the saves deleted on any device, by doc name, with when
// (RFC3339). It travels with a sync like any doc, but merges entry by entry,
// so another device's older copy of a deleted save doesn't bring it back.
const deletedDoc = "deleted.yaml"

// readDeleted reads the deletions recorded through ex (the store or an
// import's transaction).
func readDeleted(ex interface {
	QueryRow(query string, args ...any) *sql.Row
}) (map[string]string, error) {
	var body string
	err := ex.QueryRow(`SELECT body FROM docs WHERE name = ?`, deletedDoc).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", deletedDoc, err)
	}
	out := map[string]string{}
	if err := yaml.Unmarshal([]byte(body), &out); err != nil {
		return nil, fmt.Errorf("parse %s: %w", deletedDoc, err)
	}
	return out, nil
}

// putDeleted saves the deletions through ex.
func putDeleted(ex interface {
	Exec(query string, args ...any) (sql.Result, error)
}, deleted map[string]string) error {
	data, err := yaml.Marshal(deleted)
	if err != nil {
		return fmt.Errorf("encode %s: %w", deletedDoc, err)
	}
	return putDoc(ex, deletedDoc, data)
}

// notAfter reports whether stamp is at or before at (both RFC3339). A stamp
// that doesn't parse is taken as older.
func notAfter(stamp, at string) bool {
	a, err1 := time.Parse(time.RFC3339, stamp)
	b, err2 := time.Parse(time.RFC3339, at)
	return err2 == nil && (err1 != nil || !a.After(b))
}

// mergeDeleted adds the deletions in dir's export to this device's,
// keeping the later time of each, and deletes the docs here saved no later
// than their deletion. It returns every deletion known.
func mergeDeleted(tx *sql.Tx, dir string) (map[string]string, error) {
	mine, err := readDeleted(tx)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, deletedDoc))
	if errors.Is(err, fs.ErrNotExist) {
		return mine, nil
	}
	if err != nil {
		return nil, fmt.Errorf("import %s: %w", deletedDoc, err)
	}
	var theirs map[string]string
	if err := yaml.Unmarshal(data, &theirs); err != nil {
		return nil, fmt.Errorf("import %s: %w", deletedDoc, err)
	}
	changed := false
	for name, at := range theirs {
		if had, ok := mine[name]; ok && notAfter(at, had) {
			continue
		}
		mine[name], changed = at, true
		var updated string
		err := tx.QueryRow(`SELECT updated FROM docs WHERE name = ?`, name).Scan(&updated)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if notAfter(updated, at) {
			if _, err := tx.Exec(`DELETE FROM docs WHERE name = ?`, name); err != nil {
				return nil, fmt.Errorf("delete %s: %w", name, err)
			}
		}
	}
	if changed {
		if err := putDeleted(tx, mine); err != nil {
			return nil, err
		}
	}
	return mine, nil
}
