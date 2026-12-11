package camp

import (
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

func TestChatText(t *testing.T) {
	if s, err := ChatText("  你好 "); err != nil || s != "你好" {
		t.Errorf("got %q %v", s, err)
	}
	if _, err := ChatText(" "); err == nil {
		t.Error("an empty message passed")
	}
	if _, err := ChatText(strings.Repeat("好", ChatLimit+1)); err == nil {
		t.Error("a long message passed")
	}
	if ChatHistory([]claude.ChatMessage{{Role: "user"}, {Role: "assistant"}}) != nil || ChatHistory([]claude.ChatMessage{{Role: "assistant"}}) == nil {
		t.Error("history turns misread")
	}
}

func TestSpokenChinese(t *testing.T) {
	got := SpokenChinese("Good! 你好吗？ (nǐ hǎo ma) means how are you. 我 is me. 很好。")
	if got != "你好吗？。很好。" {
		t.Errorf("got %q", got)
	}
}
