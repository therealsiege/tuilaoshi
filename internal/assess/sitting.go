package assess

import (
	"fmt"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// ComposePoints are what the sentence Claude grades is worth (its 0-2 grade).
const ComposePoints = 2

// Sitting is a mock test being sat, shared by the Mac's Assess screen and
// the phone's: the paper's items per section, the marks so far, where the
// learner is, and each section's deadline. The caller keeps the clock,
// speaks listening items, and has Claude grade the written sentence.
type Sitting struct {
	Test     Mock
	Items    [NumSections][]Item
	Scores   [NumSections]SectionScore
	Why      [NumSections]string // why a section was skipped
	Section  int
	Item     int
	Placed   []int // tile indexes in the order placed
	Deadline time.Time
	Last     string // what the previous answer was

	Done        bool // every section is over
	Total, Most int
	Passed      bool
	Estimate    int // the level check's, to compare with
}

// NewSitting starts the paper's first section. The graded sentence is set
// only when Claude can grade it, and listening only when it can be heard;
// a section with no items is skipped.
func NewSitting(test Mock, graded, audible bool, now time.Time) *Sitting {
	s := &Sitting{Test: test, Items: test.Sections}
	if test.Compose != nil && graded {
		s.Items[Writing] = append(append([]Item{}, s.Items[Writing]...), *test.Compose)
	}
	for sec := range s.Items {
		for _, it := range s.Items[sec] {
			if it.Kind == Compose {
				s.Scores[sec].Max += ComposePoints
			} else {
				s.Scores[sec].Max++
			}
		}
		if len(s.Items[sec]) == 0 {
			s.Scores[sec].Skipped, s.Why[sec] = true, "not enough pages at this level"
		}
	}
	if !audible {
		s.Scores[Listening].Skipped, s.Why[Listening] = true, "no audio (needs a voice and speech on)"
	}
	s.Section = -1
	s.NextSection(now)
	return s
}

// NextSection moves to the next section not skipped, starting its time, or
// ends the test after the last.
func (s *Sitting) NextSection(now time.Time) {
	s.Section++
	for s.Section < NumSections && s.Scores[s.Section].Skipped {
		s.Section++
	}
	if s.Section >= NumSections {
		s.Done = true
		return
	}
	s.Item, s.Placed, s.Last = 0, nil, ""
	s.Deadline = now.Add(SectionTimes[s.Section])
}

// Current is the item being answered.
func (s *Sitting) Current() Item { return s.Items[s.Section][s.Item] }

// Tick ends the section once its time is up, what's unanswered scoring
// nothing; it reports whether it did.
func (s *Sitting) Tick(now time.Time) bool {
	if s.Done || now.Before(s.Deadline) {
		return false
	}
	s.NextSection(now)
	return true
}

// Score records an answer and moves to the next item or section.
func (s *Sitting) Score(points int, last string, now time.Time) {
	s.Scores[s.Section].Points += points
	s.Last = last
	s.Item++
	s.Placed = nil
	if s.Item >= len(s.Items[s.Section]) {
		s.NextSection(now)
	}
}

// Choose answers a multiple-choice item; it reports whether it was right.
func (s *Sitting) Choose(i int, now time.Time) bool {
	it := s.Current()
	heard := ""
	if it.Audio != "" {
		heard = "  " + it.Audio
	}
	if i == it.Correct {
		s.Score(1, "✓"+heard, now)
		return true
	}
	s.Score(0, "✗ "+it.Choices[it.Correct]+heard, now)
	return false
}

// Place puts tile i next in the sentence, judging it once all are placed.
// A tile already placed stays where it is.
func (s *Sitting) Place(i int, now time.Time) {
	it := s.Current()
	if i < 0 || i >= len(it.Tiles) {
		return
	}
	for _, p := range s.Placed {
		if p == i {
			return
		}
	}
	s.Placed = append(s.Placed, i)
	if len(s.Placed) < len(it.Tiles) {
		return
	}
	var b strings.Builder
	for _, p := range s.Placed {
		b.WriteString(it.Tiles[p])
	}
	if b.String() == it.Answer {
		s.Score(1, "✓ "+it.Answer, now)
	} else {
		s.Score(0, "✗ "+it.Answer, now)
	}
}

// Undo takes the last tile placed back.
func (s *Sitting) Undo() {
	if len(s.Placed) > 0 {
		s.Placed = s.Placed[:len(s.Placed)-1]
	}
}

// ComposeCriteria is what Claude grades the written sentence against.
func ComposeCriteria(it Item) string {
	return "A complete, grammatical Chinese sentence that uses " + it.Answer + " correctly."
}

// Graded scores the written sentence with Claude's 0-2 grade. A grade that
// couldn't be had is not held against the learner: the sentence leaves the
// section's maximum.
func (s *Sitting) Graded(score int, feedback string, err error, now time.Time) {
	if err != nil {
		s.Scores[s.Section].Max -= ComposePoints
		s.Scores[s.Section].Skipped = s.Scores[s.Section].Max == 0
		s.Score(0, "Could not grade the sentence: "+err.Error(), now)
		return
	}
	s.Score(min(score, ComposePoints), fmt.Sprintf("%d/%d %s", score, ComposePoints, feedback), now)
}

// Finish totals the sitting against the level check's estimate, and
// returns it as saved; ok is false when nothing could be sat, so nothing
// is to be saved.
func (s *Sitting) Finish(estimate int, now time.Time) (wiki.MockSitting, bool) {
	s.Done = true
	s.Total, s.Most = MockTotal(s.Scores)
	s.Passed = MockPassed(s.Total, s.Most)
	s.Estimate = estimate
	if s.Most == 0 {
		return wiki.MockSitting{}, false
	}
	out := wiki.MockSitting{Date: now.Format("2006-01-02"), Level: s.Test.Level, Total: s.Total, Max: s.Most, Passed: s.Passed}
	for sec, sc := range s.Scores {
		out.Sections = append(out.Sections, wiki.MockSection{Name: SectionNames[sec], Score: sc.Score(), Skipped: sc.Skipped})
	}
	return out, true
}

// PageSection is the body of a page's "## heading" section.
func PageSection(page, heading string) string {
	_, rest, ok := strings.Cut(page, "## "+heading+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}
