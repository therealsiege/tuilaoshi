package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestLocalGrade(t *testing.T) {
	book := model.Card{Chinese: "书", Pinyin: "shū", English: "book; letter (to write)"}
	eat := model.Card{Chinese: "吃饭", Pinyin: "chī fàn", English: "to eat a meal"}
	tests := []struct {
		card   model.Card
		answer string
		mode   model.DrillMode
		want   bool
	}{
		{book, "Book", model.ModeRecognition, true},
		{book, "letter", model.ModeRecognition, true},
		{book, "books and more", model.ModeRecognition, false},
		{eat, "eat a meal", model.ModeRecognition, true},
		{eat, "吃饭", model.ModeProduction, true},
		{eat, "chi fan", model.ModeListening, true},
		{eat, "吃", model.ModeProduction, false},
		{book, "", model.ModeProduction, false},
	}
	for _, tt := range tests {
		if got := LocalGrade(tt.card, tt.answer, tt.mode); got.Correct != tt.want {
			t.Errorf("%s %q (%s): correct %v, want %v", tt.card.Chinese, tt.answer, tt.mode, got.Correct, tt.want)
		}
	}
}

// A leading to, a, an or the, on the card or in the answer, makes no
// difference to a meaning.
func TestLocalGradeIgnoresALeadingArticle(t *testing.T) {
	for _, tt := range []struct {
		english, answer string
		want            bool
	}{
		{"(to) look", "look", true},
		{"(to) look", "to look", true},
		{"an apple", "apple", true},
		{"the sun", "the sun", true},
		{"the sun", "sun", true},
		{"apple", "an apple", true},
		{"look", "to look", true},
		{"to look at (sth)", "look at", true},
		{"to look at (sth)", "to look at", true},
		{"theory", "ory", false},
		{"the", "the", true},
		{"to look", "the", false},
		{"to look", "to", false},
		{"to look", "a", false},
	} {
		got := LocalGrade(model.Card{English: tt.english}, tt.answer, model.ModeRecognition).Correct
		if got != tt.want {
			t.Errorf("%q answered %q: correct %v, want %v", tt.english, tt.answer, got, tt.want)
		}
	}
}

func TestWithoutAKeyDrillsAreGradedLocally(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	c := New()
	if c.Ready() {
		t.Fatal("ready without a key")
	}
	res, err := c.EvaluateDrill(t.Context(), model.Card{Chinese: "书", Pinyin: "shū", English: "book"}, "book", model.ModeRecognition)
	if err != nil || !res.Correct {
		t.Errorf("local grade %+v %v", res, err)
	}
}

// Every call to Claude must go through send, so the meter sees it.
func TestEveryCallGoesThroughTheMeter(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if f != "usage.go" && !strings.HasSuffix(f, "_test.go") && (strings.Contains(string(data), "Messages.New(") || strings.Contains(string(data), "Messages.NewStreaming(")) {
			t.Errorf("%s calls Claude directly; use c.send", f)
		}
	}
}

// A meaning counts without the brackets around it: a qualifier before it,
// a part of speech after it, or a comma inside them (#882).
func TestLocalGradeLooksPastBrackets(t *testing.T) {
	for _, tt := range []struct {
		english, answer string
		want            bool
	}{
		{"(informal) besides (conj)", "besides", true},
		{"(TV, radio) station (n)", "station", true},
		{"(TV, radio) station (n)", "radio", false},
		{"ski (vo)", "ski", true},
		{"ski (vo)", "to ski", true},
		{"(coll.) to go (v)", "go", true},
		{"(a possessive particle)", "a possessive particle", true},
		{"(a possessive particle)", "particle", false},
		{"book; letter (to write)", "letter", true},
	} {
		got := LocalGrade(model.Card{English: tt.english}, tt.answer, model.ModeRecognition).Correct
		if got != tt.want {
			t.Errorf("%q answered %q: correct %v, want %v", tt.english, tt.answer, got, tt.want)
		}
	}
}
