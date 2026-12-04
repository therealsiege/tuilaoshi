package input

import (
	"sort"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/segment"
)

// Candidate represents a Chinese character option for a given pinyin.
type Candidate struct {
	Char   string // e.g. "你"
	Pinyin string // e.g. "nǐ"
	Freq   int    // lower = more common
}

// Dict maps tone-stripped pinyin to candidate characters.
type Dict struct {
	entries map[string][]Candidate
}

// NewDict creates an empty dictionary.
func NewDict() *Dict {
	return &Dict{entries: make(map[string][]Candidate)}
}

// NewFromCards builds a Dict from flashcards extracted from wiki pages,
// supplemented with a base table of common characters.
func NewFromCards(cards []model.Card) *Dict {
	d := NewDict()

	// Add base characters first (higher freq number = lower priority)
	for i, entry := range segment.CommonChars {
		key := strings.ToLower(entry.Pinyin)
		stripped, _ := stripDiacritics(key)
		if stripped == "" {
			stripped = stripToneNumber(key)
		}
		d.add(stripped, Candidate{
			Char:   entry.Char,
			Pinyin: entry.Pinyin,
			Freq:   500 + i, // base chars are lower priority than wiki cards
		})
	}

	// Add wiki card entries (lower freq = higher priority)
	for i, card := range cards {
		if card.Chinese == "" || card.Pinyin == "" {
			continue
		}

		// Handle multi-character words: each char maps to its syllable
		chars := []rune(card.Chinese)
		syllables := strings.Fields(card.Pinyin)

		if len(chars) == 1 && len(syllables) >= 1 {
			// Single character: keyed by each of its readings (弹 tán/dàn
			// under tan and dan), each reading's first syllable.
			for _, reading := range pinyin.Readings(card.Pinyin) {
				py := strings.Fields(reading)[0]
				stripped, _ := stripDiacritics(py)
				if stripped == "" {
					stripped = stripToneNumber(strings.ToLower(py))
				}
				d.add(stripped, Candidate{
					Char:   card.Chinese,
					Pinyin: py,
					Freq:   i,
				})
			}
		}

		// Also add the full word keyed by the full pinyin (no spaces)
		fullKey, _ := stripDiacritics(strings.ReplaceAll(card.Pinyin, " ", ""))
		if fullKey == "" {
			fullKey = stripToneNumber(strings.ToLower(strings.ReplaceAll(card.Pinyin, " ", "")))
		}
		if len(chars) > 1 {
			d.add(fullKey, Candidate{
				Char:   card.Chinese,
				Pinyin: card.Pinyin,
				Freq:   i,
			})
		}
	}

	// Sort all candidate lists by frequency
	for key := range d.entries {
		sort.Slice(d.entries[key], func(i, j int) bool {
			return d.entries[key][i].Freq < d.entries[key][j].Freq
		})
		// Deduplicate by character
		d.entries[key] = dedup(d.entries[key])
	}

	return d
}

// Lookup returns candidates matching the given pinyin (tone-stripped).
func (d *Dict) Lookup(pinyin string) []Candidate {
	if d == nil {
		return nil
	}
	key := strings.ToLower(pinyin)
	return d.entries[key]
}

func (d *Dict) add(key string, c Candidate) {
	d.entries[key] = append(d.entries[key], c)
}

func dedup(cs []Candidate) []Candidate {
	seen := make(map[string]bool)
	var out []Candidate
	for _, c := range cs {
		if !seen[c.Char] {
			seen[c.Char] = true
			out = append(out, c)
		}
	}
	return out
}
