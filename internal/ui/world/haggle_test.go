package world

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/town"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestHagglingForASack(t *testing.T) {
	m := worldAt(t, 11)
	m.talker = nil
	if m, _ = m.Update(press("h")); !strings.Contains(m.note, "ANTHROPIC_API_KEY") {
		t.Fatalf("no Claude: %q", m.note)
	}
	m.talker = func(_ context.Context, system string, _ []claude.ChatMessage, said string) (string, error) {
		if !strings.Contains(system, "never go below") || said != "我们是出家人，便宜一点儿吧。" {
			t.Errorf("merchant asked %q with %q", said, system)
		}
		return "出家人啊，那就二十五个吧。\nEN: Monks, eh? Then 25.\nPRICE: 25", nil
	}
	m, _ = m.Update(press("h"))
	base := m.towns[m.town].Price(journey.FoodPrice) * town.HaggleBundle / journey.FoodBundle
	if m.screen != screenHaggle || m.haggle.Price != base*town.HaggleAsk/100 {
		t.Fatalf("asking price %d", m.haggle.Price)
	}
	m.input.SetValue("我们是出家人，便宜一点儿吧。")
	m, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("nothing said")
	}
	m, _ = m.Update(cmd())
	uitest.Golden(t, "haggle", m.View())
	if m.haggle.Price != 25 || !strings.Contains(m.View(), "Monks, eh?") {
		t.Fatalf("price %d\n%s", m.haggle.Price, m.View())
	}
	if err := m.store.Earn(wiki.Wallet{Tongqian: 30}); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	tr, _, err := journey.LoadTrail(m.store, nil)
	w, werr := m.store.Wallet()
	if err != nil || werr != nil || tr.Food != journey.StartFood+town.HaggleBundle || w.Tongqian != 5 {
		t.Errorf("bought: food %d purse %+v (%v %v)", tr.Food, w, err, werr)
	}
}

// A failed or blank reply takes back what was said: no round is spent. One
// that lands on a haggle not waiting for it changes nothing.
func TestAFailedHaggleCostsNoRound(t *testing.T) {
	m := worldAt(t, 11)
	m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		return "", claude.ErrNoReply
	}
	m, _ = m.Update(press("h"))
	price, lines, history := m.haggle.Price, len(m.haggle.Lines), len(m.haggle.History)
	m.input.SetValue("便宜一点儿吧。")
	m, cmd := m.Update(enter)
	if cmd == nil || m.haggle.Rounds != 1 {
		t.Fatalf("nothing said: %+v", m.haggle)
	}
	msg := cmd()
	for range 2 { // the second finds nothing waiting
		m, _ = m.Update(msg)
		if h := m.haggle; h.waiting || h.Rounds != 0 || h.Price != price || len(h.Lines) != lines || len(h.History) != history {
			t.Fatalf("after a blank reply: %d rounds, %d lines, %d in history", h.Rounds, len(h.Lines), len(h.History))
		}
	}
	if !strings.Contains(m.note, claude.ErrNoReply.Error()) {
		t.Errorf("note %q", m.note)
	}
}

// Read aloud while the merchant answers, the line is still the merchant's,
// not the learner's own.
func TestHearingAHaggleReadsTheMerchant(t *testing.T) {
	m := worldAt(t, 11)
	m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		return "那就二十五个吧。\nEN: Then 25.\nPRICE: 25", nil
	}
	m, _ = m.Update(press("h"))
	opening := m.haggle.Lines[0].Zh
	m.input.SetValue("便宜一点儿吧。")
	m, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("nothing said")
	}
	if got := m.Hear(); got != opening {
		t.Errorf("while the merchant answers, heard %q, want %q", got, opening)
	}
	m, _ = m.Update(cmd())
	if got := m.Hear(); got != "那就二十五个吧。" {
		t.Errorf("after the answer, heard %q", got)
	}
}
