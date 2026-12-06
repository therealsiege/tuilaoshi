package claude

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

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

// gradeField splits a line of a grade, such as "SCORE: 2", "**Score:** 2/2"
// or "SCORE：2", into its label in capitals and its value. It splits at the
// first colon, ASCII or fullwidth, so a colon in the value stays there.
func gradeField(line string) (label, value string) {
	i := strings.IndexAny(line, ":：")
	if i < 0 {
		return "", ""
	}
	label, value = line[:i], line[i:]
	_, size := utf8.DecodeRuneInString(value)
	return strings.ToUpper(strings.Trim(label, "*# \t")), strings.TrimLeft(value[size:], "* \t")
}

// replyField reads a line that starts with one of labels, written as
// gradeField reads them (any case, bold or a heading, : or ：); any other
// line, such as one whose own text has a colon, is no label.
func replyField(line string, labels ...string) (label, value string) {
	if l, v := gradeField(line); slices.Contains(labels, l) {
		return l, v
	}
	return "", ""
}

// gradeScore reads a score from 0 to most, as in "2", "2/2" or "2**".
func gradeScore(value string, most int) (int, bool) {
	var n int
	if _, err := fmt.Sscanf(value, "%d", &n); err != nil || n < 0 || n > most {
		return 0, false
	}
	return n, true
}

// ParseWritingGrade reads the SCORE and FEEDBACK of a writing grade; the
// feedback runs from its label to the next label, over several lines.
// Without a score it can read the error is ErrNoGrade.
func ParseWritingGrade(response string) (score int, feedback string, err error) {
	graded, inFeedback := false, false
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		label, value := gradeField(line)
		n, isScore := gradeScore(value, maxWritingScore)
		switch {
		case label == "SCORE" && isScore:
			score, graded, inFeedback = n, true, false
		case label == "FEEDBACK":
			feedback, inFeedback = value, true
		case inFeedback:
			feedback = joinLine(feedback, line)
		}
	}
	if !graded {
		return 0, "", ErrNoGrade
	}
	return score, feedback, nil
}

// joinLine adds a line of feedback after the ones before it.
func joinLine(feedback, line string) string {
	if line == "" || feedback == "" {
		return feedback + line
	}
	return feedback + " " + line
}

// parseDrillResponse reads the CORRECT, SCORE and FEEDBACK of a drill grade;
// the feedback runs from its label to the next label, over several lines,
// and is the whole reply when it has none. A CORRECT line that holds no
// verdict, or a SCORE line no score, is feedback text, as in "Correct: 我们".
// Without a verdict the error is ErrNoGrade; without a score, the score is
// what LocalGrade gives that verdict.
func parseDrillResponse(response string) (model.DrillResult, error) {
	var result model.DrillResult
	judged, scored, inFeedback := false, false, false
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		label, value := gradeField(line)
		correct, isVerdict := drillVerdict(value)
		n, isScore := gradeScore(value, maxDrillScore)
		switch {
		case label == "CORRECT" && isVerdict:
			result.Correct, judged, inFeedback = correct, true, false
		case label == "SCORE" && isScore:
			result.Score, scored, inFeedback = n, true, false
		case label == "FEEDBACK":
			result.Feedback, inFeedback = value, true
		case inFeedback:
			result.Feedback = joinLine(result.Feedback, line)
		}
	}
	if result.Feedback == "" {
		result.Feedback = response
	}
	if !judged {
		return model.DrillResult{}, ErrNoGrade
	}
	if !scored {
		result.Score = localScore(result.Correct)
	}
	return result, nil
}

// drillVerdict reads a CORRECT value: true or yes, false or no.
func drillVerdict(value string) (correct, ok bool) {
	switch strings.ToLower(strings.TrimRight(value, "*. \t")) {
	case "true", "yes":
		return true, true
	case "false", "no":
		return false, true
	}
	return false, false
}
