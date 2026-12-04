package rpg

import (
	"reflect"
	"testing"
)

// A meaning that is all parentheses, like 位's, still has glosses: the text
// inside them (#456). Without it the word shares no meaning with anything,
// itself included, so a question about it has no right answer.
func TestAMeaningInParenthesesHasGlosses(t *testing.T) {
	cases := map[string][]string{
		"(to) look; a view":                      {"look", "view"},
		"(a polite measure word for people) (m)": {"polite measure word for people", "m"},
		"(abbr.) (the state of)":                 {"abbr.", "state of"},
		"(m)":                                    {"m"},
		"":                                       nil,
	}
	for english, want := range cases {
		if got := splitGlosses(english); !reflect.DeepEqual(got, want) {
			t.Errorf("splitGlosses(%q) = %q, want %q", english, got, want)
		}
	}
	wei := "(a polite measure word for people) (m)"
	if !sharesGloss(wei, wei) {
		t.Errorf("%q shares no meaning with itself", wei)
	}
	if sharesGloss(wei, "(to) look; a view") {
		t.Errorf("%q shares a meaning with look", wei)
	}
}
