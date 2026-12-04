package camp

import (
	"errors"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestHearingAsksEachQuestionAndCountsTheRightOnes(t *testing.T) {
	c := wiki.StoryChapter{Number: 1, Questions: []wiki.StoryQuestion{
		{Ask: "猴子从哪里来？", Choices: []string{"石头", "水", "天"}},
		{Ask: "猴子住在哪里？", Choices: []string{"花果山", "长安"}},
	}}
	reversed := func(n int) []int {
		p := make([]int, n)
		for i := range p {
			p[i] = n - 1 - i
		}
		return p
	}
	h, err := Hear(c, reversed)
	if err != nil {
		t.Fatal(err)
	}
	ask, choices := h.Question()
	if ask != "猴子从哪里来？" || len(choices) != 3 || choices[2] != "石头" || h.RightChoice() != 2 {
		t.Fatalf("first question %q %v, right at %d", ask, choices, h.RightChoice())
	}
	h.Next() // nothing happens before an answer
	if h.Q != 0 {
		t.Fatal("moved on before answering")
	}
	if taken, right := h.Answer(2); !taken || !right {
		t.Fatalf("the right choice: taken %v right %v", taken, right)
	}
	if taken, _ := h.Answer(0); taken {
		t.Error("a question takes one answer")
	}
	h.Next()
	if taken, right := h.Answer(0); !taken || right {
		t.Errorf("the wrong choice: taken %v right %v", taken, right)
	}
	if taken, _ := h.Answer(5); taken {
		t.Error("an answer out of range was taken")
	}
	h.Next()
	if !h.Done() || h.Right != 1 || h.RightChoice() != -1 {
		t.Errorf("done %v, right %d", h.Done(), h.Right)
	}
	if _, err := Hear(wiki.StoryChapter{Number: 2}, reversed); !errors.Is(err, ErrNoQuestions) {
		t.Errorf("a chapter without questions: %v", err)
	}
}
