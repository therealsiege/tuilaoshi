package journey

import (
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// chapters is how many chapters the journey has: its tribulations.
const chapters = 81

// Chapter is what a tribulation teaches, in content/chapters.yaml.
type Chapter struct {
	Number  int           `yaml:"number"`
	Opening string        `yaml:"opening"` // what the scribe is told before the scene, in English
	Words   []ChapterWord `yaml:"words"`   // in the order taught
	Record  TileSentence  `yaml:"record"`  // the line the scribe writes once it is won
}

// ChapterWord is a word a chapter teaches and the wiki card that teaches it.
type ChapterWord struct {
	Word string `yaml:"word"`
	Card string `yaml:"card"`
}

// ChapterAt returns what chapter n teaches, or nil when it lists no words.
func ChapterAt(n int) *Chapter {
	for i := range content.Chapters {
		if content.Chapters[i].Number == n {
			return &content.Chapters[i]
		}
	}
	return nil
}

// Course is every chapter's words by card, for wiki.Store.Course.
func Course() []wiki.CourseChapter {
	out := make([]wiki.CourseChapter, 0, len(content.Chapters))
	for _, ch := range content.Chapters {
		c := wiki.CourseChapter{Number: ch.Number}
		for _, w := range ch.Words {
			c.Cards = append(c.Cards, w.Card)
		}
		out = append(out, c)
	}
	return out
}

// opener is the chapter whose words open stage n: the one before it, when
// it lists any.
func opener(n int) *Chapter { return ChapterAt(n - 1) }

// Progress is how many of the chapter's words are learned, and how many
// open the next chapter.
func (ch *Chapter) Progress(c Counts) (learned, needed int) {
	return c.Words[ch.Number-1], (len(ch.Words)*content.Progression.ChapterShare + 99) / 100
}

// short is how many more of the chapter's words must be learned to open
// the next chapter.
func (ch *Chapter) short(c Counts) int {
	learned, needed := ch.Progress(c)
	return max(0, needed-learned)
}

// own picks the chapter's words from cards.
func (ch *Chapter) own(cards []model.Card) []model.Card {
	ids := map[string]bool{}
	for _, w := range ch.Words {
		ids[w.Card] = true
	}
	var out []model.Card
	for _, c := range cards {
		if ids[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

// countWords counts each chapter's words learned, from the pages' saved
// intervals.
func countWords(c *Counts, pages []model.Page) {
	interval := map[string]int{}
	for _, p := range pages {
		interval[p.Path] = p.ReviewInterval
		for id, days := range p.Words {
			interval[id] = days
		}
	}
	for _, ch := range content.Chapters {
		for _, w := range ch.Words {
			if interval[w.Card] >= content.Progression.LearningInterval {
				c.Words[ch.Number-1]++
			}
		}
	}
}
