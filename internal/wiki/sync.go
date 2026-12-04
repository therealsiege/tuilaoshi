package wiki

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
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

// Uploaded returns when the server took this install's last upload as
// device, as the server gave it, or "" if this install never sent one.
func (s *Store) Uploaded(device string) (string, error) {
	db, err := s.progress()
	if err != nil {
		return "", err
	}
	var at string
	err = db.QueryRow(`SELECT updated FROM uploads WHERE device = ?`, device).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return at, err
}

// SetUploaded remembers when the server took an upload as device. It never
// travels in an export.
func (s *Store) SetUploaded(device, at string) error {
	db, err := s.progress()
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO uploads (device, updated) VALUES (?, ?)
		ON CONFLICT(device) DO UPDATE SET updated = excluded.updated`, device, at)
	return err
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
// lastAt, is newer than this device's schedule for it. Reviews on the same
// day are ordered by the time of the last answer, which this device knows
// from its own reviews (the other device's are merged in after this).
func newerSchedule(tx *sql.Tx, id, lastReviewed, lastAt string) bool {
	var mine string
	if err := tx.QueryRow(`SELECT last_reviewed FROM schedules WHERE card_id = ?`, id).Scan(&mine); err != nil {
		return true
	}
	if lastReviewed != mine || lastAt == "" {
		return lastReviewed > mine
	}
	var myAt string
	if err := tx.QueryRow(`SELECT COALESCE(MAX(at), '') FROM reviews WHERE card_id = ?`, id).Scan(&myAt); err != nil {
		return false
	}
	theirs, err1 := time.Parse(time.RFC3339, lastAt)
	ours, err2 := time.Parse(time.RFC3339, myAt)
	return err1 == nil && (err2 != nil || theirs.After(ours))
}
