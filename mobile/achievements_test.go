package mobile

import (
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestAchievementsAreGroupedEarnedFirstSecretsMasked(t *testing.T) {
	c := openCore(t)
	fresh := decode[achievementsView](t)(c.Achievements())
	if fresh.Total == 0 || len(fresh.Groups) != 4 || fresh.Groups[0].Label != "Literacy" {
		t.Fatalf("achievements %+v", fresh)
	}
	secret := false
	for _, g := range fresh.Groups {
		for _, a := range g.Items {
			if a.Hidden {
				secret = true
				if a.Name != "???" || a.Earned || strings.Contains(a.Desc, "midnight") {
					t.Errorf("a secret shown: %+v", a)
				}
			}
		}
	}
	if !secret {
		t.Error("no hidden achievement masked")
	}

	// A review just after midnight earns Night Owl, which then shows, first
	// among the dedication ones.
	cards, err := c.store.DrillableCards()
	if err != nil || len(cards) == 0 {
		t.Fatalf("cards %v", err)
	}
	card := cards[0]
	if err := c.store.RecordReview(&card, model.DiffGood, time.Date(2026, 11, 30, 0, 30, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	after := decode[achievementsView](t)(c.Achievements())
	if after.Earned != fresh.Earned+1 {
		t.Errorf("earned %d after a review at 00:30, was %d", after.Earned, fresh.Earned)
	}
	for _, g := range after.Groups {
		if g.Category == "dedication" && (g.Items[0].Name != "Night Owl" || !g.Items[0].Earned) {
			t.Errorf("dedication starts with %+v", g.Items[0])
		}
	}
}

func TestCampHearsOfEachNewAchievementOnce(t *testing.T) {
	c := openCore(t)
	if got := decode[[]achievementView](t)(c.NewAchievements()); len(got) != 0 {
		t.Fatalf("the first look: %+v", got)
	}
	cards, err := c.store.DrillableCards()
	if err != nil {
		t.Fatal(err)
	}
	card := cards[0]
	if err := c.store.RecordReview(&card, model.DiffGood, time.Date(2026, 11, 30, 0, 30, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	got := decode[[]achievementView](t)(c.NewAchievements())
	if len(got) != 1 || got[0].Name != "Night Owl" || got[0].Chinese != "夜猫子" || got[0].Desc == "" {
		t.Errorf("after a review at 00:30: %+v", got)
	}
	if again := decode[[]achievementView](t)(c.NewAchievements()); len(again) != 0 {
		t.Errorf("heard twice: %+v", again)
	}
}
