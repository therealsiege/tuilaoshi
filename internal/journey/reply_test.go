package journey

import "testing"

func TestReplyField(t *testing.T) {
	for _, line := range []string{"EN: Hello: you", "**EN:** Hello: you", "**EN: Hello: you**", "en：Hello: you", "EN : Hello: you"} {
		if v, ok := ReplyField(line, "EN"); !ok || v != "Hello: you" {
			t.Errorf("%q: %q %v", line, v, ok)
		}
	}
	for _, line := range []string{"", "EN", "他说：EN: no", "ENOUGH: no", "好。"} {
		if v, ok := ReplyField(line, "EN"); ok {
			t.Errorf("%q read as EN %q", line, v)
		}
	}
}

func TestSplitReplyReadsADressedLabel(t *testing.T) {
	if zh, en := SplitReply("我没看见。\n**EN:** I saw nothing."); zh != "我没看见。" || en != "I saw nothing." {
		t.Errorf("%q %q", zh, en)
	}
}
