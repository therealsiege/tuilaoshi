package assess

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

var sitAt = time.Date(2026, 11, 26, 19, 0, 0, 0, time.UTC)

// answerRight answers the sitting's current item correctly.
func answerRight(t *testing.T, s *Sitting) {
	t.Helper()
	it := s.Current()
	switch it.Kind {
	case Tiles:
		used := map[int]bool{}
		for rest := it.Answer; rest != ""; {
			found := false
			for i, tile := range it.Tiles {
				if !used[i] && strings.HasPrefix(rest, tile) {
					used[i], rest, found = true, strings.TrimPrefix(rest, tile), true
					s.Place(i, sitAt)
					break
				}
			}
			if !found {
				t.Fatalf("tiles %v do not make %s", it.Tiles, it.Answer)
			}
		}
	case Compose:
		s.Graded(2, "很好。", nil, sitAt)
	default:
		s.Choose(it.Correct, sitAt)
	}
}

func TestASittingAllRightPasses(t *testing.T) {
	pages, cards := mockFixture(t)
	s := NewSitting(BuildMock(4, pages, cards, rand.New(rand.NewSource(7))), true, true, sitAt)
	if s.Section != Listening || !s.Deadline.Equal(sitAt.Add(SectionTimes[Listening])) {
		t.Fatalf("section %d deadline %v", s.Section, s.Deadline)
	}
	for i := 0; !s.Done && i < 100; i++ {
		answerRight(t, s)
	}
	if s.Scores[Writing].Max != TileItems+ComposePoints {
		t.Errorf("writing out of %d, want the tiles and the graded sentence", s.Scores[Writing].Max)
	}
	rec, ok := s.Finish(4, sitAt)
	if !ok || !s.Passed || s.Total != 300 || rec.Level != 4 || len(rec.Sections) != NumSections || rec.Date != "2026-11-26" {
		t.Errorf("finished %+v ok %v, total %d", rec, ok, s.Total)
	}
}

func TestASittingWithoutVoiceOrGraderLeavesThemOut(t *testing.T) {
	pages, cards := mockFixture(t)
	s := NewSitting(BuildMock(4, pages, cards, rand.New(rand.NewSource(7))), false, false, sitAt)
	if s.Section != Reading || !s.Scores[Listening].Skipped || !strings.Contains(s.Why[Listening], "no audio") {
		t.Fatalf("section %d, listening %+v", s.Section, s.Scores[Listening])
	}
	if s.Scores[Writing].Max != TileItems {
		t.Errorf("writing out of %d without a grader", s.Scores[Writing].Max)
	}
}

func TestTimeUpEndsTheSectionAndAFailedGradeIsNotCounted(t *testing.T) {
	pages, cards := mockFixture(t)
	s := NewSitting(BuildMock(4, pages, cards, rand.New(rand.NewSource(7))), true, true, sitAt)
	s.Choose(s.Current().Correct, sitAt)
	if s.Tick(sitAt.Add(time.Minute)) {
		t.Fatal("ended early")
	}
	if !s.Tick(sitAt.Add(SectionTimes[Listening])) || s.Section != Reading || s.Scores[Listening].Points != 1 {
		t.Fatalf("after time ran out: section %d, listening %+v", s.Section, s.Scores[Listening])
	}
	for s.Section != Writing || s.Current().Kind != Compose {
		answerRight(t, s)
	}
	s.Place(0, sitAt) // not a tile item: nothing happens
	s.Graded(0, "", errors.New("the game's server couldn't be reached"), sitAt)
	if !s.Done || s.Scores[Writing].Max != TileItems || s.Scores[Writing].Score() != 100 {
		t.Errorf("writing %+v", s.Scores[Writing])
	}
}

func TestACheckPlacesEverySkillAndIsSaved(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"overview.md":     "# Overview\n\n## Current Level Assessment\n_Pending_\n\n## Roadmap\n",
		"characters/a.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 书\n\n- **Character**: 书\n- **Pinyin**: shū\n- **Meaning**: book\n",
		"characters/b.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 水\n\n- **Character**: 水\n- **Pinyin**: shuǐ\n- **Meaning**: water\n",
		"characters/c.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 火\n\n- **Character**: 火\n- **Pinyin**: huǒ\n- **Meaning**: fire\n",
		"characters/d.md": "---\ntype: character\nlevel: HSK3\n---\n\n# 山\n\n- **Character**: 山\n- **Pinyin**: shān\n- **Meaning**: mountain\n",
	})
	skills, err := LoadSkills(store)
	if err != nil {
		t.Fatal(err)
	}
	c := NewCheck(skills, rand.New(rand.NewSource(1)))
	for i := 0; !c.Done() && i < 50; i++ {
		c.Answer(c.Question.Correct)
	}
	if !c.Done() || c.Results[0].Label() != "HSK3+ (highest in wiki)" || c.Last != "✓" {
		t.Fatalf("results %+v last %q", c.Results, c.Last)
	}
	if err := c.Save(store, sitAt); err != nil {
		t.Fatal(err)
	}
	if got := SavedEstimate(store); got != 3 {
		t.Errorf("saved estimate %d", got)
	}
	if len(c.Known()) != 4 {
		t.Errorf("known %d", len(c.Known()))
	}
}
