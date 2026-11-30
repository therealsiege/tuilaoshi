package mobile

import (
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/milestone"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// Celebrations on the phone, by the Mac's rules (internal/milestone): a
// demon vanquished, a cultivation breakthrough, a level and what it
// brought, a streak milestone. The app asks after camp is refreshed; the
// first ask only takes in the journey as it is, as the Mac does when a
// journey is loaded.

type celebrationOut struct {
	Event    string   `json:"event"` // boss_defeated, rank_up, level_up or streak
	Title    string   `json:"title"`
	Chinese  string   `json:"chinese"`
	Pinyin   string   `json:"pinyin,omitempty"`
	Desc     string   `json:"desc"`
	Lines    []string `json:"lines"`
	English  string   `json:"english,omitempty"`
	Portrait string   `json:"portrait,omitempty"` // the demon's, in the asset catalogue
	Days     int      `json:"days,omitempty"`
}

// Celebration is the moment the journey has reached since the last ask,
// as JSON, or "null" when there is none (always on the first ask).
func (c *Core) Celebration() (string, error) {
	state, err := journey.Calculate(c.store)
	if err != nil {
		return "", err
	}
	streak := c.store.Streak()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		seen := milestone.Take(state, streak)
		c.seen = &seen
		return "null", nil
	}
	m, seen := milestone.Check(*c.seen, state, streak)
	c.seen = &seen
	if m == nil {
		return "null", nil
	}
	out := celebrationOut{Event: m.Event, Title: m.Title, Chinese: m.Chinese, Desc: m.Desc, Lines: []string{}, English: m.English, Days: m.Days}
	for _, l := range m.Lines {
		out.Lines = append(out.Lines, keyHint.ReplaceAllString(l, ""))
	}
	if m.Name != "" {
		gloss, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
		if err != nil {
			return "", err
		}
		out.Pinyin = pinyinOf(gloss, m.Name)
	}
	if e := journey.BestiaryLookup(m.Name); m.Event == milestone.BossDefeated && e != nil {
		out.Portrait = portrait(e.ImagePath)
	}
	return marshal(out)
}
