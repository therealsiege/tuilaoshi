package rpg

import "testing"

// A written answer with the marks an input method adds still hits.
func TestAWrittenAnswerIgnoresTheMarksAroundIt(t *testing.T) {
	q := &CombatQuestion{Category: "write", Accepted: []string{"书"}}
	for _, typed := range []string{"书", "书。", " 书！", "「书」"} {
		if !q.Accepts(typed) {
			t.Errorf("%q not accepted", typed)
		}
	}
	for _, typed := range []string{"书本", "。", ""} {
		if q.Accepts(typed) {
			t.Errorf("%q accepted", typed)
		}
	}
}
