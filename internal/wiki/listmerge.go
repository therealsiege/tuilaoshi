package wiki

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Docs that only gather things (a sitting, a letter, a chapter told) merge
// in sync as the union of both devices' items, not newest copy wins: a
// mock test sat on each device before either synced keeps both. An item
// on both sides is the newer copy's.

// mergedDoc is what a sync takes of another device's copy of a doc saved
// at stamp: a list doc merged with this device's (stamped now, so it
// travels on), else their copy if it is newer. take is false when this
// device's copy stands.
func mergedDoc(tx *sql.Tx, name string, theirs []byte, stamp string) (body []byte, at string, take bool, err error) {
	var mine string
	if tx.QueryRow(`SELECT body FROM docs WHERE name = ?`, name).Scan(&mine) == nil {
		merged, isList, err := mergeList(name, []byte(mine), theirs, stamp != "" && newerDoc(tx, name, stamp))
		if err != nil {
			return nil, "", false, fmt.Errorf("%s: %w", name, err)
		}
		if isList {
			return merged, time.Now().Format(time.RFC3339), string(merged) != mine, nil
		}
	}
	if stamp == "" || !newerDoc(tx, name, stamp) {
		return nil, "", false, nil
	}
	return theirs, stamp, true, nil
}

// mergeList merges a list doc's two copies, or reports false when name
// isn't one.
func mergeList(name string, ours, theirs []byte, theirsNewer bool) ([]byte, bool, error) {
	var (
		out []byte
		err error
	)
	switch name {
	case mockTestsDoc:
		out, err = unionYAML(ours, theirs, theirsNewer,
			func(m MockSitting) string { return fmt.Sprintf("%s|%d|%d|%d", m.Date, m.Level, m.Total, m.Max) },
			func(m MockSitting) string { return m.Date }, nil)
	case lettersDoc:
		out, err = unionYAML(ours, theirs, theirsNewer,
			func(l Letter) string { return l.Week },
			func(l Letter) string { return l.Week },
			func(older, newer Letter) Letter { newer.Read = newer.Read || older.Read; return newer })
	case storytellerFile:
		var o, t storyteller
		if err := yaml.Unmarshal(ours, &o); err != nil {
			return nil, true, err
		}
		if err := yaml.Unmarshal(theirs, &t); err != nil {
			return nil, true, err
		}
		newer := o // the rest of the doc is the newer copy's
		if theirsNewer {
			newer = t
		}
		newer.Chapters = union(o.Chapters, t.Chapters, theirsNewer,
			func(c StoryChapter) string { return fmt.Sprint(c.Number) },
			func(c StoryChapter) string { return fmt.Sprintf("%04d", c.Number) }, nil)
		out, err = yaml.Marshal(newer)
	default:
		return nil, false, nil
	}
	return out, true, err
}

// unionYAML is union over two YAML lists.
func unionYAML[T any](ours, theirs []byte, theirsNewer bool, key, order func(T) string, combine func(older, newer T) T) ([]byte, error) {
	var o, t []T
	if err := yaml.Unmarshal(ours, &o); err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(theirs, &t); err != nil {
		return nil, err
	}
	return yaml.Marshal(union(o, t, theirsNewer, key, order, combine))
}

// union is both lists' items, once each by key, in order; an item on both
// sides is the newer side's, or combine(older, newer) when given.
func union[T any](ours, theirs []T, theirsNewer bool, key, order func(T) string, combine func(older, newer T) T) []T {
	older, newer := theirs, ours
	if theirsNewer {
		older, newer = ours, theirs
	}
	byKey := map[string]int{}
	var out []T
	for _, list := range [][]T{older, newer} {
		for _, it := range list {
			k := key(it)
			i, seen := byKey[k]
			switch {
			case !seen:
				byKey[k] = len(out)
				out = append(out, it)
			case combine != nil:
				out[i] = combine(out[i], it)
			default:
				out[i] = it
			}
		}
	}
	slices.SortStableFunc(out, func(a, b T) int { return strings.Compare(order(a), order(b)) })
	return out
}
