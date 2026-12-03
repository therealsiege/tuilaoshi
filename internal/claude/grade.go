package claude

import (
	"errors"
	"fmt"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// ErrNoGrade is a reply that holds no grade: blank, cut off, or not in the
// format asked for. It says nothing about the learner's answer.
var ErrNoGrade = errors.New("no grade could be read in the reply from Claude")

// The most a writing grade and a drill grade can score.
const (
	maxWritingScore = 2
	maxDrillScore   = 5
)

// gradeField splits a line of a grade, such as "SCORE: 2" or
// "**Score:** 2/2", into its label in capitals and its value.
func gradeField(line string) (label, value string) {
	label, value, ok := strings.Cut(line, ":")
	if !ok {
		return "", ""
	}
	return strings.ToUpper(strings.Trim(label, "*# \t")), strings.TrimLeft(value, "* \t")
}

// gradeScore reads a score from 0 to most, as in "2", "2/2" or "2**".
func gradeScore(value string, most int) (int, bool) {
	var n int
	if _, err := fmt.Sscanf(value, "%d", &n); err != nil || n < 0 || n > most {
		return 0, false
	}
	return n, true
}

// ParseWritingGrade reads the SCORE and FEEDBACK lines of a writing grade.
// Without a score it can read the error is ErrNoGrade.
func ParseWritingGrade(response string) (score int, feedback string, err error) {
	graded := false
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		switch label, value := gradeField(line); {
		case label == "SCORE":
			if n, ok := gradeScore(value, maxWritingScore); ok {
				score, graded = n, true
			}
		case label == "FEEDBACK":
			feedback = value
		case feedback != "" && line != "":
			feedback += " " + line
		}
	}
	if !graded {
		return 0, "", ErrNoGrade
	}
	return score, feedback, nil
}

// parseDrillResponse reads the CORRECT, SCORE and FEEDBACK lines of a drill
// grade. Without a verdict it can read the error is ErrNoGrade; without a
// score, the score is what LocalGrade gives that verdict.
func parseDrillResponse(response string) (model.DrillResult, error) {
	result := model.DrillResult{Feedback: response}
	judged, scored := false, false
	for _, line := range strings.Split(response, "\n") {
		switch label, value := gradeField(strings.TrimSpace(line)); label {
		case "CORRECT":
			switch strings.ToLower(strings.TrimRight(value, "*. \t")) {
			case "true", "yes":
				result.Correct, judged = true, true
			case "false", "no":
				result.Correct, judged = false, true
			}
		case "SCORE":
			if n, ok := gradeScore(value, maxDrillScore); ok {
				result.Score, scored = n, true
			}
		case "FEEDBACK":
			result.Feedback = value
		}
	}
	if !judged {
		return model.DrillResult{}, ErrNoGrade
	}
	if !scored {
		result.Score = localScore(result.Correct)
	}
	return result, nil
}
