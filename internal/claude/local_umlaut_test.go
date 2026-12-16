package claude

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Offline, ü typed as u: (nu:3) is the same as v or ü (#884).
func TestLocalGradeReadsUColonAsUmlaut(t *testing.T) {
	woman := model.Card{Chinese: "女", Pinyin: "nǚ", English: "woman"}
	for _, typed := range []string{"nu:3", "nu:", "nv3"} {
		if !LocalGrade(woman, typed, model.ModeListening).Correct {
			t.Errorf("%q is not nǚ", typed)
		}
	}
	if LocalGrade(woman, "nu3", model.ModeListening).Correct {
		t.Error("nu3 counted as nǚ")
	}
}
