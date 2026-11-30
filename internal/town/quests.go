package town

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The notice board: a reading request is a short notice or letter in
// Chinese with a question about it; answering right pays copper once, and
// a wrong answer closes it until tomorrow, so the reward follows reading
// rather than guessing. A writing request is graded by Claude, and a hunt
// sends the pilgrim after soldiers on the road.

// Closed is why a request can't be opened (done, or closed for today), or
// "" when it can.
func Closed(q journey.SideQuest, state wiki.QuestState) string {
	switch state {
	case wiki.QuestDone:
		return "Done. " + q.Giver + " thanks you again."
	case wiki.QuestLocked:
		return "Not today: read it again tomorrow."
	}
	return ""
}

// Shuffle is a reading request's choices in a new order, and where the
// right one (written first) went.
func Shuffle(q journey.SideQuest, rng *rand.Rand) (choices []string, right int) {
	order := rng.Perm(len(q.Choices))
	choices = make([]string, len(q.Choices))
	for i, j := range order {
		choices[i] = q.Choices[j]
		if j == 0 {
			right = i
		}
	}
	return choices, right
}

// Answer pays a right answer to a reading request once, and closes the
// request until tomorrow after a wrong one.
func Answer(s *wiki.Store, q journey.SideQuest, right bool, now time.Time) error {
	if right {
		return s.FinishQuest(q.ID, wiki.Wallet{Tongqian: q.Pay(1)})
	}
	return s.FailQuest(q.ID, now)
}

// Grader grades Chinese written for a task against criteria, 0-2, with
// feedback (claude.Client.GradeWriting).
type Grader func(ctx context.Context, task, criteria, answer string) (int, string, error)

// Grade asks the grader about an answer to a writing request.
func Grade(ctx context.Context, grade Grader, q journey.SideQuest, text string) (int, string, error) {
	return grade(ctx, q.Text+" ("+q.English+")", q.Criteria, text)
}

// PayWriting pays a writing request graded score; a score of 0 pays
// nothing and the answer can be improved and sent again.
func PayWriting(s *wiki.Store, q journey.SideQuest, score int) error {
	if score <= 0 {
		return nil
	}
	return s.FinishQuest(q.ID, wiki.Wallet{Tongqian: q.Pay(score)})
}

// HuntState is where a hunt stands, from the hunts accepted (id: soldiers
// beaten): not taken, under way, or ready to turn in.
func HuntState(hunts map[string]int, q journey.SideQuest) (taken bool, beaten int) {
	n, ok := hunts[q.ID]
	return ok, n
}

// Hunt accepts a hunt, or pays it once its soldiers are beaten. It says
// nothing while the hunt is under way.
func Hunt(s *wiki.Store, q journey.SideQuest) (string, error) {
	hunts, err := s.Hunts()
	if err != nil {
		return "", err
	}
	taken, beaten := HuntState(hunts, q)
	switch {
	case !taken:
		if err := s.AcceptHunt(q.ID); err != nil {
			return "", err
		}
		return fmt.Sprintf("Accepted. Look for %s on the road's wild ground.", q.Target), nil
	case beaten >= q.Count:
		if err := s.FinishQuest(q.ID, wiki.Wallet{Tongqian: q.Pay(1)}); err != nil {
			return "", err
		}
		return fmt.Sprintf("%s thanks you and pays %d 铜钱.", q.Giver, q.Pay(1)), nil
	}
	return "", nil
}
