package milestone

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

func TestLevelGainsSayWhatTheLevelBrought(t *testing.T) {
	st := journey.State{Level: journey.LevelFor(225)} // level 10
	gains := strings.Join(LevelGains(st, 8, 0), "\n")
	if !strings.Contains(gains, "Max HP +8 (now 136)") || !strings.Contains(gains, "master 50 more") {
		t.Errorf("gains for level 8 -> 10:\n%s", gains)
	}
	stage := journey.Stage{Status: journey.StageOpen}
	stage.Number = 5
	st.Stage = &stage
	if gains := strings.Join(LevelGains(st, 9, 0), "\n"); !strings.Contains(gains, "Tribulation 5 is open") {
		t.Errorf("a level that opened a stage should say so:\n%s", gains)
	}
	if gains := strings.Join(LevelGains(st, 9, 5), "\n"); strings.Contains(gains, "Tribulation") {
		t.Errorf("a stage already open is not news:\n%s", gains)
	}
}

func state(rank string, level int, bosses ...string) journey.State {
	st := journey.State{Rank: journey.Rank{Name: rank, English: rank + "!"}, Level: journey.Level{N: level}}
	for _, b := range bosses {
		st.Bosses = append(st.Bosses, journey.Boss{Name: b, English: b + "?", Defeated: true})
	}
	return st
}

// The biggest moment comes first; one held back comes at the next check,
// and nothing is celebrated twice.
func TestMomentsComeOneAtATime(t *testing.T) {
	seen := Take(state("凡人", 1), 6)
	if m, _ := Check(seen, state("凡人", 1), 6); m != nil {
		t.Fatalf("nothing changed, yet %+v", m)
	}
	now := state("炼气", 2, "黑熊精")
	m, seen := Check(seen, now, 7)
	if m == nil || m.Event != BossDefeated || m.Name != "黑熊精" || m.English != "黑熊精?" {
		t.Fatalf("a boss first: %+v", m)
	}
	if m, seen = Check(seen, now, 7); m == nil || m.Event != LevelUp || m.Chinese != "第2级" || len(m.Lines) == 0 {
		t.Fatalf("then the level: %+v", m)
	}
	if m, seen = Check(seen, now, 7); m == nil || m.Event != StreakMile || m.Days != 7 || m.Chinese != "连续7天！" {
		t.Fatalf("then the week's streak: %+v", m)
	}
	if m, _ = Check(seen, now, 7); m != nil {
		t.Errorf("celebrated twice: %+v", m)
	}
	if m, _ = Check(seen, state("筑基", 2, "黑熊精"), 8); m == nil || m.Event != RankUp || m.Title != "CULTIVATION BREAKTHROUGH" {
		t.Errorf("a rank: %+v", m)
	}
}

func TestStreakMilestones(t *testing.T) {
	for d, want := range map[int]bool{0: false, 6: false, 7: true, 8: false, 30: true, 100: true, 150: false, 200: true} {
		if IsStreakMilestone(d) != want {
			t.Errorf("%d days: %v", d, !want)
		}
	}
	if s := Streak(100).Chinese; s != "连续100天！百日苦修！" {
		t.Errorf("a hundred days: %q", s)
	}
}
