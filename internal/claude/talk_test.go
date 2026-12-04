package claude

import (
	"fmt"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// However long a talk grows, what is sent stays within what the game's
// server takes, starts with the learner and ends with the newest message.
func TestALongTalkStaysWithinWhatTheServerTakes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		messages int
		content  string
		sent     int
	}{
		{"short, sent whole", 10, "好", 11},
		{"many messages", 300, "好", 181},
		{"long messages", 100, strings.Repeat("好", 30_000), 7},
		{"a cut that falls on a reply", 100, strings.Repeat("好", 39_000), 5},
	} {
		srv := claudetest.New(t, "嗯")
		c := NewServer(srv.URL, "token", nil)
		var history []ChatMessage
		for i := range tc.messages {
			role := "user"
			if i%2 == 1 {
				role = "assistant"
			}
			history = append(history, ChatMessage{Role: role, Content: fmt.Sprint(i, tc.content)})
		}
		if _, err := c.ChatAs(t.Context(), "system", history, "最新"); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		sent := srv.Requests()[0].Body["messages"].([]any)
		first, last := fmt.Sprint(sent[0]), fmt.Sprint(sent[len(sent)-1])
		if len(sent) != tc.sent || !strings.Contains(first, "role:user") || !strings.Contains(last, "最新") {
			t.Errorf("%s: %d messages sent, first %.60s, last %.60s", tc.name, len(sent), first, last)
		}
	}
}
