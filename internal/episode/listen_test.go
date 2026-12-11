package episode

import "testing"

// A line typed back is matched as it is said: a subtitle's digits are read
// as the numerals the learner hears and types (3 as 三, 10 as 十), which
// used to be dropped from the line and leave the answer wrong.
func TestHeardReadsTheLinesNumbers(t *testing.T) {
	for _, tt := range []struct {
		line, typed string
		want        bool
	}{
		{"我有3个苹果", "我有三个苹果", true},
		{"我有3个苹果", "我有3个苹果", true},
		{"第10集", "第十集", true},
		{"他20岁了。", "他二十岁了", true},
		{"妖怪来了！", "妖怪 来了", true},
		{"妖怪来了！", "妖怪来", false},
		{"我有3个苹果", "我有个苹果", false},
		{"我有3个苹果", "我有四个苹果", false},
		{"OK", "OK", false}, // no Chinese to hear
	} {
		if got := Heard(tt.line, tt.typed); got != tt.want {
			t.Errorf("Heard(%q, %q) = %v, want %v", tt.line, tt.typed, got, tt.want)
		}
	}
}
