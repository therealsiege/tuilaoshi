package claude

import (
	"errors"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

// ErrNoReply is a reply with no words in it: Claude only thought, or was cut
// off. Kept in a talk it would be an empty message, which the API refuses
// when the talk is sent on.
var ErrNoReply = errors.New("the reply from Claude was blank; try again")

// replyText is a reply's text, or ErrNoReply when it has none.
func replyText(msg *anthropic.Message) (string, error) {
	text := extractText(msg)
	if strings.TrimSpace(text) == "" {
		return "", ErrNoReply
	}
	return text, nil
}

// ErrNotWhole is a reply Claude stopped partway: at its length limit, or by
// declining to go on.
var ErrNotWhole = errors.New("the reply from Claude stopped partway; try again")

// wholeText is a reply's text for callers that keep it, or ErrNotWhole when
// part of it is missing.
func wholeText(msg *anthropic.Message) (string, error) {
	switch msg.StopReason {
	case anthropic.StopReasonMaxTokens, anthropic.StopReasonModelContextWindowExceeded, anthropic.StopReasonRefusal:
		return "", ErrNotWhole
	}
	return extractText(msg), nil
}
