package claude

import (
	"errors"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// A blank reply is a failed call: kept in a talk it would be an empty
// message, and judged as an idiom it would be a wrong one.
func TestABlankReplyIsAnError(t *testing.T) {
	for _, blank := range []string{"", " \n"} {
		c := NewServer(claudetest.New(t, blank).URL, "token", nil)
		if _, err := c.ChatAs(t.Context(), "system", nil, "你好"); !errors.Is(err, ErrNoReply) {
			t.Errorf("chat %q: %v", blank, err)
		}
		if _, err := c.Explain(t.Context(), "把"); !errors.Is(err, ErrNoReply) {
			t.Errorf("explain %q: %v", blank, err)
		}
		if _, err := c.IdiomMove(t.Context(), "悟空", []string{"一心一意"}, "意气风发", false); !errors.Is(err, ErrNoReply) {
			t.Errorf("idiom %q: %v", blank, err)
		}
	}
}
