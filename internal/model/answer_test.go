package model

import "testing"

func TestTrimAnswerDropsTheMarksAroundAWord(t *testing.T) {
	for in, want := range map[string]string{
		"书": "书", "书。": "书", " 书 ": "书", "“书”": "书", "「书」": "书", "书!": "书", "书？": "书", "书　": "书",
		"你好，朋友": "你好，朋友", // inside a phrase it stays
		"书本":    "书本",
		"。":     "",
	} {
		if got := TrimAnswer(in); got != want {
			t.Errorf("TrimAnswer(%q) = %q, want %q", in, got, want)
		}
	}
}
