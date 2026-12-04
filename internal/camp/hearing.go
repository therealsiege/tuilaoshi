package camp

import (
	"errors"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Hearing a told chapter (听书), shared by the Mac's reader and the
// phone's: its text is hidden while it is read aloud, and its questions
// are answered from what was heard; then the text opens for checking.
// The same questions can be answered after reading it.

// ErrNoQuestions is a chapter told before questions came with it.
var ErrNoQuestions = errors.New("this chapter was told before questions came with it")

// Hearing is a chapter's questions being answered.
type Hearing struct {
	Chapter wiki.StoryChapter `json:"chapter"`
	Q       int               `json:"q"`      // the question being asked
	Order   [][]int           `json:"order"`  // each question's choices as shown: indices, 0 the right one
	Picked  int               `json:"picked"` // the shown choice picked for the question, -1 until answered
	Right   int               `json:"right"`  // questions answered right
}

// Hear starts a chapter's questions, each one's choices in the order
// perm gives (rand.Perm), so the right one isn't always first.
func Hear(c wiki.StoryChapter, perm func(n int) []int) (*Hearing, error) {
	if len(c.Questions) == 0 {
		return nil, ErrNoQuestions
	}
	h := &Hearing{Chapter: c, Picked: -1}
	for _, q := range c.Questions {
		h.Order = append(h.Order, perm(len(q.Choices)))
	}
	return h, nil
}

// Done reports whether every question has been answered and passed.
func (h *Hearing) Done() bool { return h.Q >= len(h.Chapter.Questions) }

// Answered reports whether the question being asked has its answer.
func (h *Hearing) Answered() bool { return !h.Done() && h.Picked >= 0 }

// Question is the question being asked and its choices as shown.
func (h *Hearing) Question() (ask string, choices []string) {
	if h.Done() {
		return "", nil
	}
	q := h.Chapter.Questions[h.Q]
	for _, i := range h.Order[h.Q] {
		choices = append(choices, q.Choices[i])
	}
	return q.Ask, choices
}

// RightChoice is the shown index of the question's right answer.
func (h *Hearing) RightChoice() int {
	if h.Done() {
		return -1
	}
	for i, c := range h.Order[h.Q] {
		if c == 0 {
			return i
		}
	}
	return -1
}

// Answer picks shown choice i for the question being asked, once, and
// reports whether it was taken and was right.
func (h *Hearing) Answer(i int) (taken, right bool) {
	if h.Done() || h.Picked >= 0 || i < 0 || i >= len(h.Order[h.Q]) {
		return false, false
	}
	h.Picked = i
	right = h.Order[h.Q][i] == 0
	if right {
		h.Right++
	}
	return true, right
}

// Next goes on to the next question once this one is answered.
func (h *Hearing) Next() {
	if h.Answered() {
		h.Q, h.Picked = h.Q+1, -1
	}
}
