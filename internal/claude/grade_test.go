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
		{"SCORE: 1\nFEEDBACK:\nNearly.\n\nBetter: 他在家。", 1, "Nearly. Better: 他在家。", true},
		{"FEEDBACK: Nearly.\nSCORE: 1", 1, "Nearly.", true},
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

// The feedback runs to the next label, so the correct answer on the line
// after FEEDBACK is kept.
func TestDrillFeedbackOverSeveralLines(t *testing.T) {
	for reply, want := range map[string]string{
		"CORRECT: false\nSCORE: 1\nFEEDBACK:\n正确答案是“图书馆”。":                   "正确答案是“图书馆”。",
		"CORRECT: false\nFEEDBACK: 不对。\n正确答案是“图书馆”。\nThe answer is library.": "不对。 正确答案是“图书馆”。 The answer is library.",
		"FEEDBACK: 对！\nCORRECT: true\nSCORE: 5":                              "对！",
		"CORRECT: true\nSCORE: 5\nFEEDBACK:":                                 "CORRECT: true\nSCORE: 5\nFEEDBACK:",
	} {
		got, err := parseDrillResponse(reply)
		if err != nil || got.Feedback != want {
			t.Errorf("%q: feedback %q, %v", reply, got.Feedback, err)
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

// A label written with a fullwidth colon, as in a reply full of Chinese, is
// read like one written with ":"; a colon in the value stays in the value.
func TestAFullwidthColonIsALabel(t *testing.T) {
	score, feedback, err := ParseWritingGrade("SCORE：2\nFEEDBACK：很好。")
	if err != nil || score != 2 || feedback != "很好。" {
		t.Errorf("writing: %d %q %v", score, feedback, err)
	}
	got, err := parseDrillResponse("**CORRECT：** false\nSCORE：1\nFEEDBACK：正确答案是“图书馆”。")
	if err != nil || got.Correct || got.Score != 1 || got.Feedback != "正确答案是“图书馆”。" {
		t.Errorf("drill: %+v %v", got, err)
	}
	if _, f, err := ParseWritingGrade("SCORE: 1\nFEEDBACK: 正确答案：图书馆"); err != nil || f != "正确答案：图书馆" {
		t.Errorf("colon in the value: %q %v", f, err)
	}
	if _, f, err := ParseWritingGrade("SCORE：1\nFEEDBACK：Try: 我很好。"); err != nil || f != "Try: 我很好。" {
		t.Errorf("ASCII colon in a fullwidth value: %q %v", f, err)
	}
	if turn, judged, replied := parseIdiomTurn("VALID：yes\nREPLY：none"); !turn.Valid || !judged || !replied {
		t.Errorf("idiom: %+v %v %v", turn, judged, replied)
	}
}

// A feedback line that starts like a label but isn't a verdict or a score,
// such as the right answer after "Correct:", is more feedback (#537).
func TestAFeedbackLineThatLooksLikeALabel(t *testing.T) {
	got, err := parseDrillResponse("CORRECT: false\nSCORE: 1\nFEEDBACK: The tone is off.\nCorrect: 我们 (wǒmen), with a third tone.\nScore tip: mind the tones.")
	if want := "The tone is off. Correct: 我们 (wǒmen), with a third tone. Score tip: mind the tones."; err != nil || got.Correct || got.Score != 1 || got.Feedback != want {
		t.Errorf("drill: %+v %v", got, err)
	}
	score, feedback, err := ParseWritingGrade("SCORE: 2\nFEEDBACK: 很好。\nScore: high marks for 了.")
	if err != nil || score != 2 || feedback != "很好。 Score: high marks for 了." {
		t.Errorf("writing: %d %q %v", score, feedback, err)
	}
}
