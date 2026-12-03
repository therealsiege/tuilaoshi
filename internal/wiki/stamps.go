package wiki

import (
	"database/sql"
	"fmt"
	"time"
)

// Review times (reviews.at) are RFC 3339 text that SQLite compares as
// text, which orders them by time only when every stamp has the same
// offset. Offsets change: at a daylight-saving switch, when travelling,
// and through sync, where the iPhone's engine stamped reviews in UTC
// before it learned the device's zone. So review times are kept in UTC.

// stamp is t as a review time: RFC 3339 in UTC.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// inUTC is an RFC 3339 review time rewritten in UTC; text that doesn't
// parse is kept as it is.
func inUTC(at string) string {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return at
	}
	return stamp(t)
}

// reviewTimesInUTC rewrites review times saved with another offset in UTC,
// once: afterwards every stamp ends in Z and this finds none.
func reviewTimesInUTC(db *sql.DB) error {
	rows, err := db.Query(`SELECT id, at FROM reviews WHERE at NOT LIKE '%Z'`)
	if err != nil {
		return fmt.Errorf("read review times: %w", err)
	}
	fix := map[int64]string{}
	for rows.Next() {
		var id int64
		var at string
		if err := rows.Scan(&id, &at); err != nil {
			_ = rows.Close() //nolint:errcheck // the scan error is the one to report
			return err
		}
		if utc := inUTC(at); utc != at {
			fix[id] = utc
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil || len(fix) == 0 {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	for id, at := range fix {
		if _, err := tx.Exec(`UPDATE reviews SET at = ? WHERE id = ?`, at, id); err != nil {
			return fmt.Errorf("review times in UTC: %w", err)
		}
	}
	return tx.Commit()
}
