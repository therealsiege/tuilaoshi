package wiki

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Sync merges a journey and study.yaml field by field (#133), so what two
// devices did between syncs is all kept: sets are unioned, counters take
// the maximum, a day-stamped field takes the later day, and the purse is a
// ledger of what each device earned and spent. Anything else (where the
// pilgrim stands, gear worn, wounds, materials) is the newer copy's.

// Purse is the ledger behind a journey's coins: the purse it started from
// (or held before the ledger existed) and what each device has earned and
// spent in it since. Each device only ever raises its own totals, so two
// copies merge by taking each device's larger totals, and nothing is
// counted twice. The coins are always Base plus every device's net.
type Purse struct {
	Base    Wallet                 `yaml:"base,omitempty"`
	Devices map[string]PurseTotals `yaml:"devices,omitempty"`
}

// PurseTotals is what one device has earned and spent in a purse.
type PurseTotals struct {
	Earned Wallet `yaml:"earned,omitempty"`
	Spent  Wallet `yaml:"spent,omitempty"`
}

// sum is the coins the ledger holds.
func (p *Purse) sum() Wallet {
	w := p.Base
	for _, t := range p.Devices {
		w.Tongqian += t.Earned.Tongqian - t.Spent.Tongqian
		w.Yuanbao += t.Earned.Yuanbao - t.Spent.Yuanbao
	}
	return w
}

// account returns a ledger whose sum is coins, the change put down to
// device. The receiver isn't changed.
func (p *Purse) account(device string, coins Wallet) *Purse {
	have := p.sum()
	out := &Purse{Base: p.Base, Devices: maps.Clone(p.Devices)}
	if out.Devices == nil {
		out.Devices = map[string]PurseTotals{}
	}
	t := out.Devices[device]
	addChange(&t.Earned.Tongqian, &t.Spent.Tongqian, coins.Tongqian-have.Tongqian)
	addChange(&t.Earned.Yuanbao, &t.Spent.Yuanbao, coins.Yuanbao-have.Yuanbao)
	out.Devices[device] = t
	return out
}

func addChange(earned, spent *int, d int) {
	if d > 0 {
		*earned += d
	} else {
		*spent -= d
	}
}

// ledgerOf is a journey's ledger; one saved before the ledger existed
// holds its coins as the base.
func ledgerOf(rec journeyRecord) *Purse {
	if rec.Purse != nil {
		return rec.Purse
	}
	return &Purse{Base: rec.Coins}
}

// mergePurses keeps each device's larger totals. Two bases (each device's
// purse from before the ledger) keep the larger, so a fresh device's empty
// purse never wipes the other's; a sync may count coins twice while an old
// build is still saving the journey, but never loses any.
func mergePurses(a, b *Purse) *Purse {
	out := &Purse{Base: maxWallet(a.Base, b.Base), Devices: maps.Clone(a.Devices)}
	if out.Devices == nil && len(b.Devices) > 0 {
		out.Devices = map[string]PurseTotals{}
	}
	for id, t := range b.Devices {
		o := out.Devices[id]
		out.Devices[id] = PurseTotals{Earned: maxWallet(o.Earned, t.Earned), Spent: maxWallet(o.Spent, t.Spent)}
	}
	return out
}

func maxWallet(a, b Wallet) Wallet {
	return Wallet{Tongqian: max(a.Tongqian, b.Tongqian), Yuanbao: max(a.Yuanbao, b.Yuanbao)}
}

// deviceID names this device in purse ledgers. It is made on first use and
// kept in the progress file's local table, which is never exported, so
// every device has its own.
func (s *Store) deviceID() (string, error) {
	db, err := s.progress()
	if err != nil {
		return "", err
	}
	var id string
	switch err := db.QueryRow(`SELECT value FROM local WHERE key = 'device'`).Scan(&id); {
	case err == nil:
		return id, nil
	case !errors.Is(err, sql.ErrNoRows):
		return "", fmt.Errorf("device id: %w", err)
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("device id: %w", err)
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO local (key, value) VALUES ('device', ?)`, hex.EncodeToString(b)); err != nil {
		return "", fmt.Errorf("device id: %w", err)
	}
	if err := db.QueryRow(`SELECT value FROM local WHERE key = 'device'`).Scan(&id); err != nil {
		return "", fmt.Errorf("device id: %w", err)
	}
	return id, nil
}

// fieldMerged reports whether sync merges a doc field by field.
func fieldMerged(name string) bool {
	return name == journeyFile || name == studyFile || strings.HasPrefix(name, savesDir+"/")
}

// mergeDoc merges another device's copy of a doc into this one's. newer
// says whose copy was saved last; it supplies every field without a rule,
// and any field this build doesn't know.
func mergeDoc(name string, ours, theirs []byte, theirsNewer bool) ([]byte, error) {
	newerBody := ours
	if theirsNewer {
		newerBody = theirs
	}
	var merged any
	if name == studyFile {
		var a, b studyRecord
		if err := decodeBoth(ours, theirs, &a, &b); err != nil {
			return nil, err
		}
		merged = mergeStudy(a, b, theirsNewer)
	} else {
		var a, b journeyRecord
		if err := decodeBoth(ours, theirs, &a, &b); err != nil {
			return nil, err
		}
		merged = mergeJourney(a, b, theirsNewer)
	}
	body, err := yaml.Marshal(merged)
	if err != nil {
		return nil, err
	}
	return keepUnknown(body, newerBody, merged)
}

func decodeBoth(ours, theirs []byte, a, b any) error {
	if err := yaml.Unmarshal(ours, a); err != nil {
		return err
	}
	return yaml.Unmarshal(theirs, b)
}

func mergeJourney(a, b journeyRecord, bNewer bool) journeyRecord {
	out := a
	if bNewer {
		out = b
	}
	out.Purse = mergePurses(ledgerOf(a), ledgerOf(b))
	out.Coins = out.Purse.sum()

	out.Cleared = mergeKeys(a.Cleared, b.Cleared, minDay)
	out.Seen = unionSet(a.Seen, b.Seen)
	out.Record = mergeKeys(a.Record, b.Record, maxOf[string])
	out.Owned = unionSet(a.Owned, b.Owned)
	out.Defeated = unionSet(a.Defeated, b.Defeated)
	out.Claimed = unionSet(a.Claimed, b.Claimed)
	out.Paid = mergeKeys(a.Paid, b.Paid, unionSet[string]) // per set, like Claimed
	out.QuestsDone = unionSet(a.QuestsDone, b.QuestsDone)
	out.Stones = unionSet(a.Stones, b.Stones)
	out.Nightmares = unionSet(a.Nightmares, b.Nightmares)
	out.Stamps = unionSet(a.Stamps, b.Stamps)
	out.GrammarGates = unionSet(a.GrammarGates, b.GrammarGates)
	out.Diary = byDate(unionSet(a.Diary, b.Diary), func(e DiaryEntry) string { return e.Date })
	out.Deeds = byDate(unionSet(a.Deeds, b.Deeds), func(d Deed) string { return d.Date })

	out.Bonds = mergeKeys(a.Bonds, b.Bonds, maxOf[int])
	out.Hunts = mergeKeys(a.Hunts, b.Hunts, maxOf[int])
	out.Riddles = mergeKeys(a.Riddles, b.Riddles, maxOf[int]) // keyed town@day
	out.RiddleMisses = mergeKeys(a.RiddleMisses, b.RiddleMisses, maxOf[int])

	out.Alms = mergeKeys(a.Alms, b.Alms, maxOf[string])
	out.Offered = mergeKeys(a.Offered, b.Offered, maxOf[string])
	out.Mysteries = mergeKeys(a.Mysteries, b.Mysteries, maxOf[string])
	out.Errands = mergeKeys(a.Errands, b.Errands, maxOf[string])
	out.QuestsLocked = mergeKeys(a.QuestsLocked, b.QuestsLocked, maxOf[string])

	switch {
	case a.TalkDay == b.TalkDay:
		out.TalkPoints = mergeKeys(a.TalkPoints, b.TalkPoints, maxOf[int])
	case a.TalkDay > b.TalkDay:
		out.TalkDay, out.TalkPoints = a.TalkDay, a.TalkPoints
	default:
		out.TalkDay, out.TalkPoints = b.TalkDay, b.TalkPoints
	}
	return out
}

func mergeStudy(a, b studyRecord, bNewer bool) studyRecord {
	out := a
	if bNewer {
		out = b
	}
	out.DailyPaid = max(a.DailyPaid, b.DailyPaid)
	out.FreqDay = max(a.FreqDay, b.FreqDay)
	out.Assessed = max(a.Assessed, b.Assessed)
	out.Shielded = unionSet(a.Shielded, b.Shielded)

	switch {
	case a.PaidDay == b.PaidDay:
		out.PaidCards = unionSet(a.PaidCards, b.PaidCards)
	case a.PaidDay > b.PaidDay:
		out.PaidDay, out.PaidCards = a.PaidDay, a.PaidCards
	default:
		out.PaidDay, out.PaidCards = b.PaidDay, b.PaidCards
	}
	switch {
	case a.TallyDay == b.TallyDay:
		out.Tally = mergeKeys(a.Tally, b.Tally, maxOf[int])
		out.BountiesPaid = unionSet(a.BountiesPaid, b.BountiesPaid)
	case a.TallyDay > b.TallyDay:
		out.TallyDay, out.Tally, out.BountiesPaid = a.TallyDay, a.Tally, a.BountiesPaid
	default:
		out.TallyDay, out.Tally, out.BountiesPaid = b.TallyDay, b.Tally, b.BountiesPaid
	}
	switch {
	case a.AheadDay == b.AheadDay:
		out.Ahead = max(a.Ahead, b.Ahead)
	case a.AheadDay > b.AheadDay:
		out.AheadDay, out.Ahead = a.AheadDay, a.Ahead
	default:
		out.AheadDay, out.Ahead = b.AheadDay, b.Ahead
	}
	return out
}

// unionSet is a's items, then b's not in a. It is nil when both are empty.
func unionSet[T comparable](a, b []T) []T {
	out := slices.Clone(a)
	for _, x := range b {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

// mergeKeys has every key of a and b; a key in both gets pick of the two.
func mergeKeys[K comparable, V any](a, b map[K]V, pick func(V, V) V) map[K]V {
	if a == nil && b == nil {
		return nil
	}
	out := maps.Clone(a)
	if out == nil {
		out = map[K]V{}
	}
	for k, v := range b {
		if mine, ok := out[k]; ok {
			out[k] = pick(mine, v)
		} else {
			out[k] = v
		}
	}
	return out
}

// minDay is the earlier of two dates, an empty one not counting.
func minDay(a, b string) string {
	if a == "" || (b != "" && b < a) {
		return b
	}
	return a
}

func byDate[T any](xs []T, date func(T) string) []T {
	slices.SortStableFunc(xs, func(x, y T) int { return cmp.Compare(date(x), date(y)) })
	return xs
}

// keepUnknown adds to body, a merged doc, the top-level fields of newer
// that rec's type doesn't have, so a field a newer build saved survives a
// merge on an older one.
func keepUnknown(body, newer []byte, rec any) ([]byte, error) {
	var src yaml.Node
	if err := yaml.Unmarshal(newer, &src); err != nil || len(src.Content) == 0 || src.Content[0].Kind != yaml.MappingNode {
		return body, nil //nolint:nilerr // nothing to carry over
	}
	known := yamlKeys(reflect.TypeOf(rec))
	var extra []*yaml.Node
	from := src.Content[0].Content
	for i := 0; i+1 < len(from); i += 2 {
		if !known[from[i].Value] {
			extra = append(extra, from[i], from[i+1])
		}
	}
	if len(extra) == 0 {
		return body, nil
	}
	var out yaml.Node
	if err := yaml.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	m := out.Content[0]
	m.Style = 0 // "{}" for an empty record is flow style
	m.Content = append(m.Content, extra...)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(4) // yaml.Marshal's
	if err := enc.Encode(&out); err != nil {
		return nil, err
	}
	return buf.Bytes(), enc.Close()
}

// yamlKeys is the set of top-level YAML keys of a struct type.
func yamlKeys(t reflect.Type) map[string]bool {
	keys := map[string]bool{}
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if name == "" {
			name = strings.ToLower(f.Name)
		}
		keys[name] = true
	}
	return keys
}

func maxOf[T cmp.Ordered](a, b T) T { return max(a, b) }
