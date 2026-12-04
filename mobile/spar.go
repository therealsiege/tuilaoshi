package mobile

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	campnews "github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/segment"
)

// The tutor chat (with the Mac's prompts, internal/camp) and the list of
// companions to spar with on the phone. Like the other Claude calls each
// takes the server and the token, and a call that can't be made (signed
// out, a message that can't be sent) is refused before anything is asked
// of Claude.

type chatReply struct {
	Reply  string        `json:"reply"`
	Spoken string        `json:"spoken"` // the reply's Chinese, for the voice
	Lines  []readingLine `json:"lines"`  // the reply split into words and glossed
}

// Chat sends a message to the tutor with the conversation so far (JSON
// [{role, content}], the learner first) and returns the tutor's answer as
// JSON: the reply, its Chinese to read aloud, and its lines glossed word by
// word for pinyin over the characters.
func (c *Core) Chat(server, token, historyJSON, message string) (string, error) {
	text, err := campnews.ChatText(message)
	if err != nil {
		return "", err
	}
	var history []claude.ChatMessage
	if strings.TrimSpace(historyJSON) != "" {
		var turns []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal([]byte(historyJSON), &turns); err != nil {
			return "", fmt.Errorf("reading the conversation: %w", err)
		}
		for _, t := range turns {
			history = append(history, claude.ChatMessage{Role: t.Role, Content: t.Content})
		}
	}
	if err := campnews.ChatHistory(history); err != nil {
		return "", err
	}
	cl, err := claudeVia(server, token)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	reply, err := cl.Chat(ctx, history, text)
	if err != nil {
		return "", err
	}
	out := chatReply{Reply: reply, Spoken: campnews.SpokenChinese(reply), Lines: textLines(reply)}
	gloss, err := c.glosser(journey.StoryGlossary(), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	for i := range out.Lines {
		out.Lines[i].Tokens = gloss(out.Lines[i].Tokens[0].Text, out.Lines[i].Pinyin)
	}
	readCommon(out.Lines)
	data, err := json.Marshal(out)
	return string(data), err
}

// textLines is text as reading lines, one token each, blank lines dropped.
func textLines(text string) []readingLine {
	lines := []readingLine{}
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, readingLine{Tokens: []token{{Text: l}}})
		}
	}
	return lines
}

// commonPinyin is the usual reading of each common character.
var commonPinyin = func() map[string]string {
	m := map[string]string{}
	for _, c := range segment.CommonChars {
		if _, ok := m[c.Char]; !ok {
			m[c.Char] = c.Pinyin
		}
	}
	return m
}()

// readCommon gives a common character the glossary didn't know its usual
// reading, so pinyin stands over most of a reply.
func readCommon(lines []readingLine) {
	for i := range lines {
		for j, t := range lines[i].Tokens {
			if t.Word && t.Pinyin == "" {
				lines[i].Tokens[j].Pinyin = commonPinyin[t.Text]
			}
		}
	}
}

type sparPartner struct {
	Name    string `json:"name"`
	English string `json:"english"`
	Joined  bool   `json:"joined"`
	Why     string `json:"why,omitempty"` // why they can't duel yet
}

// SparPartners lists the companions to duel as JSON: each with whether
// they've joined, and why one who can't duel yet can't. The duel itself is
// the party's (StartDuel, by bonds.Duel), reached from here as from the
// party screen.
func (c *Core) SparPartners() (string, error) {
	members, err := bonds.Members(c.store)
	if err != nil {
		return "", err
	}
	out := []sparPartner{}
	for _, m := range members {
		out = append(out, sparPartner{Name: m.Name, English: m.English, Joined: m.Unlocked, Why: bonds.DuelRefusal(m)})
	}
	data, err := json.Marshal(out)
	return string(data), err
}
