package wiki

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Deleted journeys: a save's deletion is kept with its time and travels in
// the export, so another device's older copy doesn't bring it back, and is
// deleted there too. A copy saved after the deletion wins over it.

// exportDeleted holds each deleted save's doc name and when it was deleted.
const exportDeleted = "deleted.yaml"

// deleteSaveDoc removes a save's doc and remembers when.
func (s *Store) deleteSaveDoc(name string, now time.Time) error {
	db, err := s.progress()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	if err := removeDoc(tx, name, now.Format(time.RFC3339)); err != nil {
		return err
	}
	return tx.Commit()
}

func removeDoc(tx *sql.Tx, name, at string) error {
	if _, err := tx.Exec(`DELETE FROM docs WHERE name = ?`, name); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	if _, err := tx.Exec(`INSERT INTO deletions (name, at) VALUES (?, ?)
		ON CONFLICT(name) DO UPDATE SET at = excluded.at`, name, at); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	return nil
}

// deletions is when each deleted save was deleted, by doc name.
func (s *Store) deletions() (map[string]string, error) {
	db, err := s.progress()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT name, at FROM deletions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck // read-only
	out := map[string]string{}
	for rows.Next() {
		var name, at string
		if err := rows.Scan(&name, &at); err != nil {
			return nil, err
		}
		out[name] = at
	}
	return out, rows.Err()
}

// mergeDeletions deletes the saves another device deleted after they were
// last saved here. Only saves are ever deleted this way.
func mergeDeletions(tx *sql.Tx, dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, exportDeleted))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var theirs map[string]string
	if err := yaml.Unmarshal(data, &theirs); err != nil {
		return fmt.Errorf("import %s: %w", exportDeleted, err)
	}
	for name, stamp := range theirs {
		at, err := time.Parse(time.RFC3339, stamp)
		if err != nil || !strings.HasPrefix(name, savesDir+"/") || deletedSince(tx, name, at) {
			continue
		}
		var saved string
		err = tx.QueryRow(`SELECT updated FROM docs WHERE name = ?`, name).Scan(&saved)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if t, perr := time.Parse(time.RFC3339, saved); err == nil && (perr != nil || t.After(at)) {
			continue // played here since
		}
		if err := removeDoc(tx, name, stamp); err != nil {
			return err
		}
	}
	return nil
}

// deletedSince reports whether a doc was deleted here at or after t.
func deletedSince(tx *sql.Tx, name string, t time.Time) bool {
	var stamp string
	if err := tx.QueryRow(`SELECT at FROM deletions WHERE name = ?`, name).Scan(&stamp); err != nil {
		return false
	}
	at, err := time.Parse(time.RFC3339, stamp)
	return err == nil && !at.Before(t)
}
