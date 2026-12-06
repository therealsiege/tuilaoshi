package world

import (
	"context"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// sentRequest is a town whose writing request was answered (the grade is
// in cmd), with the request's index.
func sentRequest(t *testing.T, score int) (Model, tea.Cmd, int) {
	t.Helper()
	m := worldAt(t, 11)
	m.grader = func(context.Context, string, string, string) (int, string, error) { return score, "好", nil }
	for i, q := range m.towns[m.town].Quests {
		if q.Writing() {
			m.quest = i
		}
	}
	at := m.quest
	m, _ = m.Update(enter)
	m.input.SetValue("大便宜")
	m, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("not sent")
	}
	return m, cmd, at
}

func TestALateGradePaysTheRequestItAnswers(t *testing.T) {
	m, grade, at := sentRequest(t, 2)
	m, _ = m.Update(esc)
	m.quest = 0
	m, _ = m.Update(enter) // another request
	other, wrote := m.towns[m.town].Quests[0], m.towns[m.town].Quests[at]
	m, _ = m.Update(grade())
	if m.answered >= 0 {
		t.Error("the open request was answered by another's grade")
	}
	w, err := m.store.Wallet()
	if err != nil || w.Tongqian != wrote.Pay(2) || m.states[wrote.ID] != wiki.QuestDone || m.states[other.ID] == wiki.QuestDone {
		t.Errorf("purse %+v %v, states %v", w, err, m.states)
	}
}

func TestALateMissLeavesAReopenedRequestAlone(t *testing.T) {
	m, grade, at := sentRequest(t, 0)
	m, _ = m.Update(esc)
	m.quest = at
	m, _ = m.Update(enter)
	if m.grading {
		t.Fatal("a reopened request can't be sent")
	}
	if m, _ = m.Update(grade()); m.feedback != "" {
		t.Errorf("another visit's feedback shown: %q", m.feedback)
	}
}

func TestAGradeFromAnotherJourneyPaysNothing(t *testing.T) {
	m, grade, _ := sentRequest(t, 2)
	m, _ = m.NewJourney().Update(grade())
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != 0 {
		t.Errorf("purse %+v %v", w, err)
	}
}

func TestALateMerchantDoesNotPriceTheNextHaggle(t *testing.T) {
	m := worldAt(t, 11)
	m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		return "好吧。\nEN: All right.\nPRICE: 1", nil
	}
	m, _ = m.Update(press("h"))
	m.input.SetValue("便宜一点儿吧。")
	m, reply := m.Update(enter)
	m, _ = m.Update(esc)
	m, _ = m.Update(press("h"))
	price, lines := m.haggle.Price, len(m.haggle.Lines)
	if m, _ = m.Update(reply()); m.haggle.Price != price || len(m.haggle.Lines) != lines {
		t.Errorf("price %d -> %d", price, m.haggle.Price)
	}
}

// Bought while the merchant was still answering: his answer comes too
// late to change the price that was paid.
func TestAMerchantWhoAnswersAfterTheSaleDoesNotReprice(t *testing.T) {
	m := worldAt(t, 11)
	m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		return "好吧。\nEN: All right.\nPRICE: 1", nil
	}
	if err := m.store.Earn(wiki.Wallet{Tongqian: 1000}); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(press("h"))
	m.input.SetValue("便宜一点儿吧。")
	m, reply := m.Update(enter)
	paid := m.haggle.Price
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	if !m.haggle.Bought {
		t.Fatalf("not bought: %q", m.note)
	}
	lines := len(m.haggle.Lines)
	if m, _ = m.Update(reply()); m.haggle.Price != paid || len(m.haggle.Lines) != lines {
		t.Errorf("paid %d, price now %d; lines %d -> %d", paid, m.haggle.Price, lines, len(m.haggle.Lines))
	}
}

func TestALateVillagerDoesNotAnswerInANewMystery(t *testing.T) {
	var prompts []string
	m := villagersAt(t, &prompts)
	ask := func() tea.Cmd {
		m, _ = m.Update(press("1"))
		m.input.SetValue("你昨天在哪儿？")
		var cmd tea.Cmd
		m, cmd = m.Update(enter)
		return cmd
	}
	old := ask()
	m.eyes.Town = "elsewhere" // the mystery here is another
	m, _ = m.Update(esc)
	m, _ = m.Update(esc)
	m, _ = m.Update(press("f"))
	ask()
	if m, _ = m.Update(old()); !m.eyes.waiting {
		t.Error("an old answer was taken for the new question's")
	}
}

// A late grade that pays the request open again on the screen shows it
// paid, with what it paid, and the reopened visit's own grade then changes
// nothing (#487).
func TestALatePassShowsOnTheReopenedRequest(t *testing.T) {
	m, first, at := sentRequest(t, 3)
	m, _ = m.Update(esc)
	m.quest = at
	m, _ = m.Update(enter)
	m.grader = func(context.Context, string, string, string) (int, string, error) { return 0, "不对", nil }
	m.input.SetValue("大便宜！")
	m, second := m.Update(enter)
	if second == nil {
		t.Fatal("the reopened request wasn't sent")
	}
	q := m.towns[m.town].Quests[at]
	m, _ = m.Update(first())
	if m.answered != 3 || m.grading || !strings.Contains(m.View(), fmt.Sprintf("pays you %d 铜钱", q.Pay(3))) {
		t.Fatalf("the late pass isn't shown: answered %d\n%s", m.answered, m.View())
	}
	m, _ = m.Update(second())
	if m.answered != 3 || strings.Contains(m.View(), "Not yet") || !strings.Contains(m.View(), fmt.Sprintf("pays you %d 铜钱", q.Pay(3))) {
		t.Errorf("the reopened visit's grade changed it: answered %d\n%s", m.answered, m.View())
	}
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != q.Pay(3) {
		t.Errorf("purse %+v %v", w, err)
	}
}

// Two sends of a request left before either was read: the first late pass
// pays and says so; the second finds it paid and claims no pay it didn't
// make.
func TestASecondLatePassDoesNotClaimToPay(t *testing.T) {
	m, first, at := sentRequest(t, 3)
	m, _ = m.Update(esc)
	m.quest = at
	m, _ = m.Update(enter)
	m.input.SetValue("大便宜！")
	m, second := m.Update(enter)
	if second == nil {
		t.Fatal("the reopened request wasn't sent")
	}
	m, _ = m.Update(esc)
	q := m.towns[m.town].Quests[at]
	m, _ = m.Update(first())
	if !strings.Contains(m.View(), fmt.Sprintf("pays you %d 铜钱", q.Pay(3))) {
		t.Fatalf("the first late pass isn't told:\n%s", m.View())
	}
	m.note = ""
	m, _ = m.Update(second())
	if strings.Contains(m.View(), "pays you") {
		t.Errorf("the second late pass claims a pay it didn't make:\n%s", m.View())
	}
	if w, err := m.store.Wallet(); err != nil || w.Tongqian != q.Pay(3) {
		t.Errorf("purse %+v %v", w, err)
	}
}
