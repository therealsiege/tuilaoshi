package celebrate

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestEveryLineOfTheBoxIsAsWideAsItsBorder(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor) // styled, as in a terminal
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	for _, c := range []Celebration{
		LevelUpCelebration(4, []string{"新的字"}),
		RankUpCelebration("举人", "Provincial graduate"),
		RankUpCelebration("斗战胜佛", "Victorious Fighting Buddha"), // the top rank's line is the longest (#665)
		BossDefeatCelebration("混世魔王", "Havoc Monster"),
		StreakCelebration(7),
		CompanionCelebration("猪八戒", "Zhu Bajie"),
		AchievementCelebration("First steps", "第一步", "Reviewed a card"),
	} {
		lines := strings.Split(strings.TrimRight(c.Render(), "\n"), "\n")
		want := lipgloss.Width(lines[0])
		for _, l := range lines {
			if strings.Contains(l, "║") && lipgloss.Width(l) != want {
				t.Errorf("%s: a line %d wide in a box %d wide:\n%s", c.Title, lipgloss.Width(l), want, c.Render())
				break
			}
		}
	}
}
