package camp

import "testing"

// A lone character stays out of the Chinese voice even when punctuation
// follows it (#851); a run of two or more is still read.
func TestSpokenChineseLeavesOutALoneCharacterBeforePunctuation(t *testing.T) {
	for in, want := range map[string]string{
		"Use 我, not 你.":    "",
		"我(wǒ) means I":    "",
		"Say 你好, then 再见。": "你好,。再见。",
		"Use 我，not 你。":     "",
		"他说：好。Then 我们走吧！":  "他说：好。。我们走吧！",
	} {
		if got := SpokenChinese(in); got != want {
			t.Errorf("SpokenChinese(%q) = %q, want %q", in, got, want)
		}
	}
}
