package mobile

import (
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// The journey log (西游记) on the phone, as the Mac's journey screen keeps
// it: the bestiary of demons, each marked once vanquished, and the story
// passages the tribulations met have unlocked.

type demonEntry struct {
	Name         string `json:"name"`
	Pinyin       string `json:"pinyin,omitempty"`
	English      string `json:"english"`
	Title        string `json:"title"`
	TitlePinyin  string `json:"titlePinyin,omitempty"`
	TitleEnglish string `json:"titleEnglish"`
	Origin       string `json:"origin"`
	Powers       string `json:"powers"`
	Weakness     string `json:"weakness"`
	Chapter      string `json:"chapter"`
	Portrait     string `json:"portrait,omitempty"`
	Defeated     bool   `json:"defeated"`
}

type loreEntry struct {
	Tribulation int    `json:"tribulation"`
	Unlocked    bool   `json:"unlocked"`
	Title       string `json:"title,omitempty"` // the rest only once unlocked
	Chinese     string `json:"chinese,omitempty"`
	Passage     string `json:"passage,omitempty"`
	Pinyin      string `json:"pinyin,omitempty"`
	English     string `json:"english,omitempty"`
}

type journeyLog struct {
	Tribulation int          `json:"tribulation"` // the tribulation reached
	Demons      []demonEntry `json:"demons"`
	Defeated    int          `json:"defeated"`
	Lore        []loreEntry  `json:"lore"`
	Unlocked    int          `json:"unlocked"`
}

// JourneyLog is the bestiary and the story passages as JSON: every demon
// with its portrait and whether it is vanquished, and every passage, its
// words only once the journey has reached its tribulation.
func (c *Core) JourneyLog() (string, error) {
	st, err := journey.Calculate(c.store)
	if err != nil {
		return "", err
	}
	gloss, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	defeated := st.Defeated()
	out := journeyLog{Tribulation: st.Progress.Tribulation, Demons: []demonEntry{}, Lore: []loreEntry{}, Unlocked: st.LoreUnlocked()}
	for _, e := range journey.Bestiary() {
		out.Demons = append(out.Demons, demonEntry{Name: e.Name, Pinyin: pinyinOf(gloss, e.Name), English: e.English,
			Title: e.Title, TitlePinyin: pinyinOf(gloss, e.Title), TitleEnglish: e.TitleEng, Origin: e.Origin, Powers: e.Powers,
			Weakness: e.Weakness, Chapter: e.Chapter, Portrait: portrait(e.ImagePath), Defeated: defeated[e.Name]})
		if defeated[e.Name] {
			out.Defeated++
		}
	}
	for _, l := range st.Lore {
		e := loreEntry{Tribulation: l.Tribulation, Unlocked: l.Unlocked}
		if l.Unlocked {
			e.Title, e.Chinese, e.Passage, e.Pinyin, e.English = l.Title, l.Chinese, l.Passage, l.Pinyin, l.English
		}
		out.Lore = append(out.Lore, e)
	}
	return marshal(out)
}
