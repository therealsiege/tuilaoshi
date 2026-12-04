package segment

import (
	"reflect"
	"testing"
)

func TestSegmentPrefersLongestKnownWord(t *testing.T) {
	known := map[string]bool{"服务员": true, "服务": true, "菜单": true}
	got := Split("服务员：这是菜单。", known)
	want := []Token{
		{"服务员", true}, {"：", false}, {"这", true}, {"是", true}, {"菜单", true}, {"。", false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segment = %v, want %v", got, want)
	}
}

func TestSegmentFindsWordsLongerThanFour(t *testing.T) {
	known := map[string]bool{"百闻不如一见": true, "生物多样性": true, "生物": true, "多样": true}
	got := Split("他说百闻不如一见，生物多样性很重要。", known)
	want := []Token{
		{"他", true}, {"说", true}, {"百闻不如一见", true}, {"，", false},
		{"生物多样性", true}, {"很", true}, {"重", true}, {"要", true}, {"。", false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segment = %v, want %v", got, want)
	}
	// A long word cut short by the end of the line, or by punctuation, isn't matched.
	if got := Split("百闻不如", known); len(got) != 4 {
		t.Errorf("cut short: %v", got)
	}
}
