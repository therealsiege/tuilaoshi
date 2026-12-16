package journey

import "strings"

// A radical's variant forms are one family (Clint, #746): each reads as
// the side form players see most, so 河 (氵) and 泉 (水) are one family in
// the collection, the spirits and Radical Master, whichever form a page
// writes. Bamboo is 竹.
var sideForms = map[string]string{
	"水": "氵", "人": "亻", "手": "扌", "心": "忄", "火": "灬",
	"金": "钅", "釒": "钅", "糸": "纟", "糹": "纟", "言": "讠", "訁": "讠",
	"食": "饣", "飠": "饣", "⺮": "竹",
}

// SideForm is a radical's family form: "水" gives "氵"; a form with no
// variant is itself.
func SideForm(radical string) string {
	if f, ok := sideForms[radical]; ok {
		return f
	}
	return radical
}

// formerForms are the forms that read as form, besides itself: 氵 gives
// 水. A set once claimed under one of them is claimed.
func formerForms(form string) []string {
	var out []string
	for v, f := range sideForms {
		if f == form {
			out = append(out, v)
		}
	}
	return out
}

// containsRadical reports whether list names radical's family.
func containsRadical(list []string, radical string) bool {
	radical = SideForm(radical)
	for _, r := range list {
		if SideForm(strings.TrimSpace(r)) == radical {
			return true
		}
	}
	return false
}
