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

func TestSegmentMatchesWordsMixingLettersAndDigits(t *testing.T) {
	known := map[string]bool{"4S店": true, "B超": true, "生成式AI": true, "生成": true, "店": true, "4S": true}
	for _, c := range []struct {
		line string
		want []Token
	}{
		{"我去4S店。", []Token{{"我", true}, {"去", true}, {"4S店", true}, {"。", false}}},
		{"做B超", []Token{{"做", true}, {"B超", true}}},
		{"生成式AI很火", []Token{{"生成式AI", true}, {"很", true}, {"火", true}}},
		// A known word doesn't cut a run of letters or digits in two.
		{"14S店", []Token{{"14S", false}, {"店", true}}},
		{"生成式AIGC", []Token{{"生成", true}, {"式", true}, {"AIGC", false}}},
		{"AB超", []Token{{"AB", false}, {"超", true}}},
		// Letters and digits alone are never a word, even when listed.
		{"4S", []Token{{"4S", false}}},
		{"买了3个", []Token{{"买", true}, {"了", true}, {"3", false}, {"个", true}}},
	} {
		if got := Split(c.line, known); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Split(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}
