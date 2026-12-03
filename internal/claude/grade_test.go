package claude

import (
	"errors"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
	"github.com/therealsiege/tuilaoshi/internal/model"
)

func TestParseWritingGrade(t *testing.T) {
	tests := []struct {
		reply    string
		score    int
		feedback string
		ok       bool
	}{
		{"SCORE: 2\nFEEDBACK: Clear and natural.\nNice work.", 2, "Clear and natural. Nice work.", true},
		{"SCORE: 0\nFEEDBACK: Not Chinese.", 0, "Not Chinese.", true},
		{"SCORE: 2/2\nFEEDBACK: Good.", 2, "Good.", true},
		{"**SCORE:** 1\n**FEEDBACK:** Try: 我很好。", 1, "Try: 我很好。", true},
		{"**Score: 2**\nFeedback: Good.", 2, "Good.", true},
		{"SCORE: 1\nFEEDBACK: Nearly.\nBetter: 他在家。", 1, "Nearly. Better: 他在家。", true},
		{"SCORE: 7\nFEEDBACK: x", 0, "", false},
		{"SCORE: good\nFEEDBACK: x", 0, "", false},
		{"FEEDBACK: cut off before", 0, "", false},
		{"", 0, "", false},
	}
	for _, tt := range tests {
		score, feedback, err := ParseWritingGrade(tt.reply)
		if score != tt.score || feedback != tt.feedback || (err == nil) != tt.ok {
			t.Errorf("%q: got %d %q %v", tt.reply, score, feedback, err)
		}
		if err != nil && !errors.Is(err, ErrNoGrade) {
			t.Errorf("%q: error %v", tt.reply, err)
		}
	}
}

func TestParseDrillResponse(t *testing.T) {
	tests := []struct {
		reply   string
		correct bool
		score   int
		ok      bool
	}{
		{"CORRECT: true\nSCORE: 5\nFEEDBACK: 对！", true, 5, true},
		{"CORRECT: false\nSCORE: 1\nFEEDBACK: 对！", false, 1, true},
		{"CORRECT: true.\nSCORE: 5/5\nFEEDBACK: 对！", true, 5, true},
		{"**CORRECT:** true\n**SCORE:** 4\n**FEEDBACK:** 对！", true, 4, true},
		{"Correct: Yes\nScore: 3\nFeedback: 对！", true, 3, true},
		{"CORRECT: true\nFEEDBACK: 对！", true, 4, true}, // no score: as LocalGrade's
		{"CORRECT: false\nFEEDBACK: 对！", false, 1, true},
		{"SCORE: 5\nFEEDBACK: 对！", false, 0, false},
		{"CORRECT: partly\nSCORE: 2", false, 0, false},
		{"", false, 0, false},
	}
	for _, tt := range tests {
		got, err := parseDrillResponse(tt.reply)
		if got.Correct != tt.correct || got.Score != tt.score || (err == nil) != tt.ok {
			t.Errorf("%q: got %+v %v", tt.reply, got, err)
		}
		if tt.ok && got.Feedback != "对！" {
			t.Errorf("%q: feedback %q", tt.reply, got.Feedback)
		}
	}
}

// A blank reply is a failed call, never a wrong answer.
func TestABlankGradeIsAnError(t *testing.T) {
	c := NewServer(claudetest.New(t, "").URL, "token", nil)
	card := model.Card{Chinese: "书", Pinyin: "shū", English: "book"}
	if _, err := c.EvaluateDrill(t.Context(), card, "a book", model.ModeRecognition); !errors.Is(err, ErrNoGrade) {
		t.Errorf("drill: %v", err)
	}
	if _, _, err := c.GradeWriting(t.Context(), "task", "criteria", "我在看书。"); !errors.Is(err, ErrNoGrade) {
		t.Errorf("writing: %v", err)
	}
}
