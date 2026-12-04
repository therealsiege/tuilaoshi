package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	campnews "github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// A told chapter's questions on the phone, by the Mac's rules
// (camp.Hearing): heard first with the text hidden, or answered after
// reading it. Each question takes one answer; the count of right ones is
// all there is to it, as on the Mac.

type hearingView struct {
	Number      int      `json:"number"`
	Title       string   `json:"title"`
	Text        string   `json:"text"` // the chapter, to read aloud
	Question    int      `json:"question"`
	Of          int      `json:"of"`
	Ask         string   `json:"ask"`
	Choices     []string `json:"choices"`
	Picked      int      `json:"picked"`      // -1 until answered
	RightChoice int      `json:"rightChoice"` // the right one once answered, else -1
	Right       int      `json:"right"`
	Done        bool     `json:"done"`
}

func viewHearing(h *campnews.Hearing) (string, error) {
	ask, choices := h.Question()
	v := hearingView{Number: h.Chapter.Number, Title: h.Chapter.Title, Text: h.Chapter.Text,
		Question: h.Q + 1, Of: len(h.Chapter.Questions), Ask: ask, Choices: choices,
		Picked: h.Picked, RightChoice: -1, Right: h.Right, Done: h.Done()}
	if choices == nil {
		v.Choices = []string{}
	}
	if h.Answered() {
		v.RightChoice = h.RightChoice()
	}
	if v.Done {
		v.Question = v.Of
	}
	data, err := json.Marshal(v)
	return string(data), err
}

// HearChapter starts the questions of a told chapter ("story:N", as
// Storyteller lists it), its choices shuffled, and returns them as JSON
// (number, title, text, question, of, ask, choices, picked, rightChoice,
// right, done). A chapter told before questions came with it says so.
func (c *Core) HearChapter(id string) (string, error) {
	n, err := strconv.Atoi(strings.TrimPrefix(id, "story:"))
	if err != nil {
		return "", fmt.Errorf("no chapter %q", id)
	}
	told, err := c.store.StoryChaptersTold()
	if err != nil {
		return "", err
	}
	for _, ch := range told {
		if ch.Number != n {
			continue
		}
		h, err := campnews.Hear(ch, rand.Perm)
		if errors.Is(err, campnews.ErrNoQuestions) {
			return "", errors.New("this chapter was told before questions came with it; it can still be heard and read")
		} else if err != nil {
			return "", err
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		c.hearing = h
		return viewHearing(h)
	}
	return "", fmt.Errorf("第%d回 hasn't been told", n)
}

var errNoHearing = errors.New("no chapter's questions are being answered")

// AnswerChapter picks shown choice i for the question being asked, once.
func (c *Core) AnswerChapter(i int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hearing == nil {
		return "", errNoHearing
	}
	c.hearing.Answer(i)
	return viewHearing(c.hearing)
}

// NextChapterQuestion goes on once the question is answered.
func (c *Core) NextChapterQuestion() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hearing == nil {
		return "", errNoHearing
	}
	c.hearing.Next()
	return viewHearing(c.hearing)
}

// TellSampleChapter keeps a fixed first chapter with a question, told
// today, for UI tests that read and hear it without Claude.
func (c *Core) TellSampleChapter() error {
	told, err := c.store.StoryChaptersTold()
	if err != nil || len(told) > 0 {
		return err
	}
	sample := func(context.Context, int, []string) (claude.Chapter, error) {
		return claude.Chapter{Title: "石猴出世", Text: "花果山上有一块石头。石头里出来一只猴子。\n" + claude.StoryEnding,
			English: "A stone monkey is born on the Mountain of Flowers and Fruit.",
			Questions: []claude.Question{
				{Ask: "猴子是从哪里出来的？", Choices: []string{"石头里", "水里", "天上"}},
				{Ask: "石头在什么山上？", Choices: []string{"花果山", "五行山", "火焰山"}},
			}}, nil
	}
	_, err = campnews.TellStory(context.Background(), c.store, sample, 1, nil, time.Now())
	return err
}

// storyQuestions is how many questions a told chapter has, for the shelf.
func storyQuestions(ch wiki.StoryChapter) int { return len(ch.Questions) }
