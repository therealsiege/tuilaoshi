package wiki

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Sync between Macs: each Mac exports its progress, as readable files, to
// its own folder in a shared one (iCloud Drive, say), and merges every
// other Mac's folder in: the newer copy of each save and doc wins (or a save's later deletion), a
// card's schedule is the one reviewed last, and reviews are added once.
// The live database never sits in the shared folder.

// Sync merges in every other Mac's folder under root, then writes this
// Mac's progress to root/name.
func (s *Store) Sync(root, name string) (err error) {
	s.editMu.Lock()
	defer s.editMu.Unlock()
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
	// A folder that won't import is skipped, not the sync: each imports in
	// its own transaction, and this device's export still goes out.
	failed := FolderErrors{}
	defer func() {
		if err == nil && len(failed) > 0 {
			err = failed // reported once this device's export is written
		}
	}()
	for _, e := range entries {
		if e.IsDir() && e.Name() != name && !strings.HasPrefix(e.Name(), ".") {
			if err := s.importFolder(filepath.Join(root, e.Name()), true); err != nil {
				failed[e.Name()] = err
			}
		}
	}
	// What an earlier sync couldn't clear away (hidden, so no Mac reads it).
	if left, err := filepath.Glob(filepath.Join(root, "."+name+"-*")); err == nil {
		for _, l := range left {
			_ = os.RemoveAll(l) //nolint:errcheck // tried again next sync
		}
	}
	// Write to a fresh folder, then swap it in by renames, so another Mac
	// never reads half an export, even when the old one won't all go.
	tmp, err := os.MkdirTemp(root, "."+name+"-")
	if err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	if err := s.Export(tmp); err != nil {
		_ = os.RemoveAll(tmp) //nolint:errcheck // the export error is the one to report
		return err
	}
	mine, old := filepath.Join(root, name), tmp+"-old"
	if err := os.Rename(mine, old); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = os.RemoveAll(tmp) //nolint:errcheck // the rename error is the one to report
		return fmt.Errorf("sync: %w", err)
	}
	if err := os.Rename(tmp, mine); err != nil {
		_ = os.Rename(old, mine) //nolint:errcheck // put the last export back
		_ = os.RemoveAll(tmp)    //nolint:errcheck // the rename error is the one to report
		return fmt.Errorf("sync: %w", err)
	}
	_ = os.RemoveAll(old) //nolint:errcheck // hidden; the next sync tries again
	return nil
}

// FolderErrors are the other devices' folders a sync couldn't merge in,
// by name. The sync merged the rest and wrote this device's export.
type FolderErrors map[string]error

func (e FolderErrors) Error() string {
	names := make([]string, 0, len(e))
	for n := range e {
		names = append(names, n)
	}
	sort.Strings(names)
	msgs := make([]string, len(names))
	for i, n := range names {
		msgs[i] = fmt.Sprintf("sync from %s: %v", n, e[n])
	}
	return strings.Join(msgs, "; ")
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
	if at, err := time.Parse(time.RFC3339, stamp); err == nil && deletedSince(tx, name, at) {
		return false
	}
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
