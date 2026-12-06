package journey

import (
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// The character-set achievements: radicals spanned by the characters being
// learned, the tones of those mastered, and sets of characters mastered.

// RadicalMasterRadicals is how many radicals the learned characters must span.
const RadicalMasterRadicals = 20

// Character sets whose every character mastered earns an achievement.
var (
	fiveElements  = []string{"金", "木", "水", "火", "土"}
	zodiacAnimals = []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	// fourNovels is every character of the four classic novels' titles:
	// 西游记 水浒传 三国演义 红楼梦.
	fourNovels = strings.Split("西游记水浒传三国演义红楼梦", "")
)

// charSets is what the character pages say for the achievements.
type charSets struct {
	radicals int             // radicals spanned by characters being learned
	tones    map[int]bool    // tones (5 neutral) of characters mastered
	mastered map[string]bool // characters mastered
}

func readCharSets(pages []model.Page) charSets {
	cs := charSets{tones: map[int]bool{}, mastered: map[string]bool{}}
	radicals := map[string]bool{}
	for _, p := range pages {
		if p.Type != "character" || p.Character == "" {
			continue
		}
		if p.ReviewInterval >= content.Progression.LearningInterval {
			if r := radicalOf(p.Radical); r != "" {
				radicals[r] = true
			}
		}
		if !IsMastered(p) {
			continue
		}
		cs.mastered[p.Character] = true
		if n, _, _ := strings.Cut(pinyin.Slug(p.Pinyin), "-"); n != "" {
			cs.tones[int(n[len(n)-1]-'0')] = true
		}
	}
	cs.radicals = len(radicals)
	return cs
}

// radicalOf is a page's radical without its gloss: "口(mouth)" gives "口".
func radicalOf(s string) string {
	for _, r := range strings.TrimSpace(s) {
		return SideForm(string(r)) // 氵 and 水 are one radical
	}
	return ""
}

// allTones reports whether the four tones and the neutral are all there.
func (cs charSets) allTones() bool {
	for t := 1; t <= 5; t++ {
		if !cs.tones[t] {
			return false
		}
	}
	return true
}

// masteredAll reports whether every character of set is mastered.
func (cs charSets) masteredAll(set []string) bool {
	for _, c := range set {
		if !cs.mastered[c] {
			return false
		}
	}
	return true
}
