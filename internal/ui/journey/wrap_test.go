package journey

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func checkWidth(t *testing.T, v string, width int, want ...string) {
	t.Helper()
	for _, line := range strings.Split(v, "\n") {
		if w := lipgloss.Width(line); w > width {
			t.Errorf("line %d columns wide in a %d-column window: %q", w, width, line)
		}
	}
	for _, s := range want {
		if !strings.Contains(v, s) {
			t.Errorf("%q lost:\n%s", s, v)
		}
	}
}

// A story passage, its pinyin and its English are wrapped to the window.
func TestLoreIsWrappedToTheWindow(t *testing.T) {
	m := New(wiki.NewStore(t.TempDir())).SetSize(60, 40)
	m.state.Lore = []journey.LoreEntry{{
		Tribulation: 1, Title: "The Stone Monkey", Chinese: "石猴出世", Unlocked: true,
		Passage: "东胜神洲傲来国花果山顶上有一块仙石，受天真地秀、日精月华，感之既久，遂有灵通之意，内育仙胞，一日迸裂，产一石卵，见风化作一个石猴。",
		Pinyin:  "dōng shèng shén zhōu ào lái guó huā guǒ shān dǐng shàng yǒu yí kuài xiān shí, shòu tiān zhēn dì xiù, rì jīng yuè huá, gǎn zhī jì jiǔ, suì yǒu líng tōng zhī yì.",
		English: "On the top of Flower Fruit Mountain in the land of Aolai there was an immortal stone; nourished by heaven and earth, sun and moon, it split open one day and a stone monkey was born.",
	}}
	checkWidth(t, m.renderLore(), 60, "石猴。", "zhī yì.", "monkey was born.")
}

// The bestiary's two panes fit an 80-column window.
func TestTheBestiaryFitsTheWindow(t *testing.T) {
	m := New(wiki.NewStore(t.TempDir())).SetSize(80, 40)
	entries := journey.Bestiary()
	m.state.Bosses = []journey.Boss{{Name: entries[0].Name, Defeated: true}}
	checkWidth(t, m.renderBestiary(), 80, "Origin", "Weakness")
}
