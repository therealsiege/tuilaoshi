package journey

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func sideChar(ch, rad string) model.Page {
	return model.Page{Type: "character", Character: ch, Radical: rad, ReviewInterval: 30}
}

// Each variant reads as its side form, and the side forms as themselves.
func TestSideForm(t *testing.T) {
	for in, want := range map[string]string{
		"水": "氵", "氵": "氵", "人": "亻", "手": "扌", "心": "忄", "金": "钅", "糸": "纟", "糹": "纟",
		"言": "讠", "食": "饣", "火": "灬", "⺮": "竹", "竹": "竹", "口": "口", "": "",
	} {
		if got := SideForm(in); got != want {
			t.Errorf("SideForm(%q) = %q, want %q", in, got, want)
		}
	}
}

// 心猿 counts the 心 and the 忄 characters both, and Radical Master counts
// 氵 and 水 as one radical.
func TestVariantFormsCountAsOneFamily(t *testing.T) {
	pages := []model.Page{sideChar("想", "心 heart"), sideChar("怕", "忄 heart"), sideChar("河", "氵 water"), sideChar("泉", "水 water")}
	idx := RadicalIndex(pages)
	if radicalKey(idx["想"]) != "忄" || radicalKey(idx["泉"]) != "氵" || idx["泉"] != "水 water" {
		t.Errorf("index %v", idx)
	}
	if cs := readCharSets(pages); cs.radicals != 2 {
		t.Errorf("radicals spanned %d, want 2 (water and heart)", cs.radicals)
	}
	var heart *Spirit
	for i := range content.Spirits {
		if content.Spirits[i].Name == "心猿" {
			heart = &content.Spirits[i]
		}
	}
	if heart == nil || heart.Radical != "忄" {
		t.Fatalf("心猿 %+v: want its family under 忄", heart)
	}
	if n := len(FamilyCards([]model.Card{{Chinese: "想"}, {Chinese: "怕"}}, idx, heart.Radical)); n != 2 {
		t.Errorf("心猿's family has %d of 想 and 怕", n)
	}
}
