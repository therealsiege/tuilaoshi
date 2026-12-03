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
