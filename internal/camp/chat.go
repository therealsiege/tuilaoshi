package camp

import (
	"errors"
	"strings"
	"unicode"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

// The tutor chat (对话), shared by the Mac's chat screen and the phone's:
// the learner writes in Chinese or English, the tutor (claude.Client.Chat,
// with its own prompt) answers with the whole conversation in view, and the
// Chinese of each answer is read aloud.

// ChatLimit is the most characters one message may have.
const ChatLimit = 500

// ChatText is a message ready to send: trimmed, and not empty or too long.
func ChatText(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", errors.New("write a message first")
	case len([]rune(s)) > ChatLimit:
		return "", errors.New("a message is at most 500 characters")
	}
	return s, nil
}

// ChatHistory checks a conversation sent back by the phone: each message is
// the learner's or the tutor's, taking turns, the learner first.
func ChatHistory(h []claude.ChatMessage) error {
	for i, m := range h {
		want := "user"
		if i%2 == 1 {
			want = "assistant"
		}
		if m.Role != want {
			return errors.New("the conversation's turns are out of order")
		}
	}
	return nil
}

// SpokenChinese pulls the runs of Chinese out of mixed text for the
// Chinese voice, joined by pauses, so it doesn't read the English. Runs of
// a single character are left out.
func SpokenChinese(text string) string {
	var segments []string
	var current strings.Builder
	inChinese := false
	han := 0 // characters in the run; punctuation after them doesn't count
	flush := func() {
		if han >= 2 {
			segments = append(segments, strings.TrimSpace(current.String()))
		}
		current.Reset()
		han = 0
	}
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.P, r) && inChinese { // keep Chinese punctuation
			if unicode.Is(unicode.Han, r) {
				han++
			}
			current.WriteRune(r)
			inChinese = true
			continue
		}
		if inChinese {
			flush()
		}
		inChinese = false
	}
	flush()
	return strings.Join(segments, "。")
}
