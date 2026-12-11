package mobile

import (
	"encoding/json"
	"sort"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// The achievements (成就), as the Mac's journey screen lists them: by
// category, earned ones first, a hidden one masked until it is earned.

type achievementView struct {
	Name    string `json:"name"`
	Chinese string `json:"chinese"`
	Desc    string `json:"desc"`
	Earned  bool   `json:"earned"`
	Hidden  bool   `json:"hidden,omitempty"` // unearned and secret: shown as ???
}

type achievementGroup struct {
	Category string            `json:"category"`
	Label    string            `json:"label"`
	Earned   int               `json:"earned"`
	Items    []achievementView `json:"items"`
}

type achievementsView struct {
	Earned int                `json:"earned"`
	Total  int                `json:"total"`
	Groups []achievementGroup `json:"groups"`
}

// achievementCategories are the Mac's groups, in its order.
var achievementCategories = []struct{ key, label string }{
	{"literacy", "Literacy"}, {"dedication", "Dedication"}, {"mastery", "Mastery"}, {"journey", "Journey"},
}

// Achievements is every achievement as JSON: how many are earned of how
// many, and each category's, earned first.
func (c *Core) Achievements() (string, error) {
	st, err := journey.Calculate(c.store)
	if err != nil {
		return "", err
	}
	out := achievementsView{Earned: journey.EarnedCount(st.Achievements), Total: len(st.Achievements), Groups: []achievementGroup{}}
	for _, cat := range achievementCategories {
		g := achievementGroup{Category: cat.key, Label: cat.label, Items: []achievementView{}}
		for _, a := range st.Achievements {
			if a.Category != cat.key {
				continue
			}
			v := achievementView{a.Name, a.Chinese, a.Desc, a.Earned, false}
			if a.Hidden && !a.Earned {
				v = achievementView{Name: "???", Chinese: "???", Desc: "A secret, until it is earned.", Hidden: true}
			}
			if a.Earned {
				g.Earned++
			}
			g.Items = append(g.Items, v)
		}
		sort.SliceStable(g.Items, func(i, j int) bool { return g.Items[i].Earned && !g.Items[j].Earned })
		if len(g.Items) > 0 {
			out.Groups = append(out.Groups, g)
		}
	}
	data, err := json.Marshal(out)
	return string(data), err
}
