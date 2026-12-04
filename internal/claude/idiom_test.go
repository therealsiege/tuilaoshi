package claude

import (
	"errors"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/claude/claudetest"
)

// A duel's reply that can't be read is a failed call: it may not cost the
// learner a life, win them the duel, or open it on no idiom at all.
func TestAnIdiomReplyThatCannotBeRead(t *testing.T) {
	const yes, no = "VALID: yes\nNOTE: ok\nPLAYED: 意气风发 | yì qì fēng fā | spirited\n", "VALID: no\nNOTE: no such idiom\nPLAYED: none\n"
	const reply = "REPLY: 发扬光大 | fā yáng guāng dà | carry forward"
	chain := []string{"一心一意"}
	for _, tc := range []struct {
		name    string
		chain   []string
		hint    bool
		reply   string
		unread  bool
		valid   bool
		replied string
	}{
		{"a verdict and a reply", chain, false, yes + reply, false, true, "发扬光大"},
		{"labels in bold", chain, false, "**VALID:** yes\n**REPLY:** 发扬光大 | fā yáng guāng dà | carry forward", false, true, "发扬光大"},
		{"stumped", chain, false, yes + "REPLY: none.", false, true, ""},
		{"wrong, with no reply", chain, false, no, false, false, ""},
		{"no verdict", chain, false, "That chains well!\n" + reply, true, false, ""},
		{"a verdict that is neither", chain, false, "VALID: maybe\n" + reply, true, false, ""},
		{"right, cut off before the reply", chain, false, yes, true, false, ""},
		{"right, cut off in the reply", chain, false, yes + "REPLY:", true, false, ""},
		{"an opening", nil, false, "VALID: yes\n" + reply, false, true, "发扬光大"},
		{"an opening with no idiom", nil, false, "VALID: yes\nREPLY: none", true, false, ""},
		{"a hint", chain, true, reply, false, false, "发扬光大"},
		{"no hint to give", chain, true, "REPLY: none", false, false, ""},
		{"a hint cut off", chain, true, "VALID: yes\nPLAYED: none", true, false, ""},
	} {
		c := NewServer(claudetest.New(t, tc.reply).URL, "token", nil)
		got, err := c.IdiomMove(t.Context(), "悟空", tc.chain, "意气风发", tc.hint)
		if errors.Is(err, ErrNoVerdict) != tc.unread || (err != nil) != tc.unread {
			t.Errorf("%s: %v", tc.name, err)
		}
		if got.Valid != tc.valid || got.Reply.Text != tc.replied {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
}

// A full-width ｜ between an idiom's fields, as Claude may write in a
// Chinese line, splits them as | does.
func TestParseIdiomFullWidthBar(t *testing.T) {
	got := parseIdiom("发扬光大｜fā yáng guāng dà ｜ carry forward")
	if got != (Idiom{Text: "发扬光大", Pinyin: "fā yáng guāng dà", Meaning: "carry forward"}) {
		t.Errorf("got %+v", got)
	}
}

// An empty field keeps its place: the meaning stays the meaning.
func TestParseIdiomEmptyPinyin(t *testing.T) {
	if got := parseIdiom("发扬光大 ｜ ｜ carry forward"); got.Pinyin != "" || got.Meaning != "carry forward" {
		t.Errorf("got %+v", got)
	}
}
