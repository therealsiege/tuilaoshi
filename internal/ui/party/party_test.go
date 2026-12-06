package party

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func partyWith(t *testing.T, journeyYAML string) Model {
	t.Helper()
	store := uitest.Wiki(t, map[string]string{"journey.yaml": journeyYAML})
	return New(store, nil, nil).SetSize(100, 30).Refresh()
}

func press(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestPartyScreen(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\nbonds: {孙悟空: 16}\n")
	uitest.Golden(t, "party", m.View())
}

func TestBondScenesOpenByRank(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\nbonds: {孙悟空: 6}\n") // 同行: the first scene
	if m.members[0].Name != "孙悟空" {
		t.Fatalf("first member %s", m.members[0].Name)
	}
	m, _ = m.Update(press("2"))
	if m.reading || !strings.Contains(m.note, "信任") {
		t.Fatalf("scene 2 at 6 points: reading %v, note %q", m.reading, m.note)
	}
	m, _ = m.Update(press("1"))
	if !m.reading || !strings.Contains(m.View(), "火眼金睛") {
		t.Fatalf("scene 1 didn't open:\n%s", m.View())
	}
	m, _ = m.Update(press("e"))
	if !strings.Contains(m.View(), "Fiery") && !strings.Contains(m.View(), "white cloud") {
		t.Errorf("e should show the translation:\n%s", m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.reading {
		t.Error("esc should close the scene")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(press("1"))
	if m.reading || !strings.Contains(m.note, "hasn't joined") {
		t.Errorf("a companion not yet joined: reading %v, note %q", m.reading, m.note)
	}
}

func TestTalkingRaisesTheBond(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n")
	var systems []string
	m.talker = func(_ context.Context, system string, history []claude.ChatMessage, msg string) (string, error) {
		systems = append(systems, system)
		if msg == journey.TalkOpener {
			return "小兄弟，今天走了多少路？\nBOND: 0", nil
		}
		return "不错！你还想走多远？\nBOND: 2", nil
	}
	m, cmd := m.Update(press("t"))
	if m.talk == nil || cmd == nil {
		t.Fatal("t didn't open a talk")
	}
	m = runTalk(t, m, cmd)
	if !strings.Contains(m.View(), "今天走了多少路") || strings.Contains(m.View(), "BOND") || strings.Contains(m.View(), journey.TalkOpener) {
		t.Fatalf("opener shown wrong:\n%s", m.View())
	}
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // empty input sends nothing
	if cmd != nil {
		t.Fatal("sent an empty message")
	}
	m.talk.History = append(m.talk.History, claude.ChatMessage{Role: "user", Content: "我们走了很远"})
	m = m.onReply(talkReplyMsg{of: m.talk, text: "不错！\nBOND: 2"})
	if points, err := m.store.BondPoints(); err != nil || points["孙悟空"] != 2 || !strings.Contains(m.note, "Bond +2") {
		t.Errorf("bond after a good reply: %v %v, note %q", points, err, m.note)
	}
	if !strings.Contains(systems[0], "孙悟空") {
		t.Errorf("the talk isn't in Wukong's voice")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.talk != nil {
		t.Error("esc should end the talk")
	}
}

// runTalk runs a talk command and delivers its reply.
func runTalk(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for _, msg := range flatten(cmd) {
		if r, ok := msg.(talkReplyMsg); ok {
			return m.onReply(r)
		}
	}
	t.Fatal("no reply")
	return m
}

// flatten runs a command and any batch inside it, skipping blink ticks.
func flatten(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Msg
		for _, c := range batch {
			if c == nil {
				continue
			}
			done := make(chan tea.Msg, 1)
			go func() { done <- c() }()
			select {
			case r := <-done:
				out = append(out, r)
			case <-time.After(100 * time.Millisecond):
			}
		}
		return out
	}
	return []tea.Msg{msg}
}

func TestIdiomDuel(t *testing.T) {
	m := partyWith(t, "cleared: {}\n") // nobody has joined; 孙悟空 still duels
	turns := []claude.IdiomTurn{
		{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}},
		{Valid: false, Note: "Not a real idiom."},
		{Valid: true, Played: claude.Idiom{Text: "意气风发", Pinyin: "yì qì fēng fā", Meaning: "high-spirited"}, Reply: claude.Idiom{}},
	}
	m.mover = func(_ context.Context, who string, chain []string, attempt string, hint bool) (claude.IdiomTurn, error) {
		if who != "孙悟空" {
			t.Errorf("duel with %s", who)
		}
		turn := turns[0]
		turns = turns[1:]
		return turn, nil
	}
	m, cmd := m.Update(press("i"))
	if m.duel == nil {
		t.Fatalf("no duel: %q", m.note)
	}
	m = m.onDuel(cmd().(tea.BatchMsg)[0]().(duelMsg))
	if m.duel.Last.Text != "一心一意" || !strings.Contains(m.View(), "一心一意") {
		t.Fatalf("opening not shown:\n%s", m.View())
	}
	m.input.SetValue("意思意思")
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(cmd().(duelMsg))
	if m.duel.Lives != bonds.DuelLives-1 || !strings.Contains(m.View(), "Not a real idiom") {
		t.Fatalf("a miss: lives %d\n%s", m.duel.Lives, m.View())
	}
	m.input.SetValue("意气风发")
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(cmd().(duelMsg))
	if !m.duel.Won || !m.duel.Over {
		t.Fatalf("stumping the companion should win: %+v", m.duel)
	}
	w, err := m.store.Wallet()
	points, berr := m.store.BondPoints()
	cards, cerr := m.store.DrillableCards()
	if err != nil || berr != nil || cerr != nil {
		t.Fatal(err, berr, cerr)
	}
	if w.Tongqian != bonds.DuelWinPay+1 || points["孙悟空"] != 1 {
		t.Errorf("after the win: purse %+v (want %d), bond %d (want 1)", w, bonds.DuelWinPay+1, points["孙悟空"])
	}
	idioms := 0
	for _, c := range cards {
		if c.Chinese == "一心一意" || c.Chinese == "意气风发" {
			idioms++
		}
	}
	if idioms != 2 {
		t.Errorf("%d of the idioms met joined the reviews, want 2", idioms)
	}
}

func TestALateReplyIsNotTakenByTheNextTalk(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n")
	m.talker = func(context.Context, string, []claude.ChatMessage, string) (string, error) {
		return "你好！\nBOND: 2", nil
	}
	m, old := m.Update(press("t"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = m.Update(press("t"))
	if m = runTalk(t, m, old); !m.talk.waiting {
		t.Error("the new talk took the old one's reply")
	}
}

// Down on a list that failed to load keeps the cursor on the list, so the
// party loaded later draws.
func TestDownOnAnEmptyListKeepsTheCursor(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n")
	m.members = nil // as a load that failed leaves it
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = m.Refresh()
	if m.cursor != 0 || !strings.Contains(m.View(), "孙悟空") {
		t.Errorf("cursor %d\n%s", m.cursor, m.View())
	}
}

// An opener Claude couldn't answer ends the talk with the reason, as on the
// iPhone: left open, the learner's first line would be taken for the opener,
// hidden and never credited. Opening it again talks as usual.
func TestAFailedOpenerEndsTheTalk(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n")
	offline := true
	m.talker = func(_ context.Context, _ string, _ []claude.ChatMessage, msg string) (string, error) {
		if offline {
			return "", errors.New("no network")
		}
		if msg == journey.TalkOpener {
			return "小兄弟，今天走了多少路？\nBOND: 0", nil
		}
		return "不错！\nBOND: 2", nil
	}
	m, cmd := m.Update(press("t"))
	m = runTalk(t, m, cmd)
	if m.talk != nil || !strings.Contains(m.note, "no network") || !strings.Contains(m.View(), "no network") {
		t.Fatalf("after a failed opener: talk %v, note %q", m.talk != nil, m.note)
	}
	offline = false
	m, cmd = m.Update(press("t"))
	m = runTalk(t, m, cmd)
	for _, r := range "你好" {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = runTalk(t, m, cmd)
	if !strings.Contains(m.View(), "你：") || !strings.Contains(m.View(), "你好") {
		t.Errorf("the learner's line isn't shown:\n%s", m.View())
	}
	if points, err := m.store.BondPoints(); err != nil || points["孙悟空"] != 2 {
		t.Errorf("bond after the reopened talk: %v %v, note %q", points, err, m.note)
	}
}

// A companion's long Chinese reply wraps to the window, as Chinese has no
// spaces to break at.
func TestALongChineseReplyKeepsToTheWindow(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n").SetSize(60, 30)
	reply := "小兄弟，今天我们走了很远的路，翻过了两座大山，又渡过了一条大河，师父说明天还要早起赶路，你累不累？"
	m.talker = func(_ context.Context, _ string, _ []claude.ChatMessage, msg string) (string, error) {
		return reply + "\nBOND: 0", nil
	}
	m, cmd := m.Update(press("t"))
	m = runTalk(t, m, cmd)
	view := m.View()
	for _, line := range strings.Split(view, "\n") {
		if w := lipgloss.Width(line); w > 60 {
			t.Errorf("a line %d wide in a 60-column window: %q", w, line)
		}
	}
	if shown := strings.Join(strings.Fields(ansi.Strip(view)), ""); !strings.Contains(shown, reply) {
		t.Errorf("the reply isn't all shown:\n%s", view)
	}
}

// A long line typed in a talk scrolls inside the window instead of
// running past it, in a window resized after the talk opened too.
func TestALongTypedLineKeepsToTheWindow(t *testing.T) {
	m := partyWith(t, "cleared: {8: \"2026-11-01\"}\n").SetSize(100, 30)
	m.talker = func(_ context.Context, _ string, _ []claude.ChatMessage, _ string) (string, error) {
		return "你好！\nBOND: 0", nil
	}
	m, cmd := m.Update(press("t"))
	m = runTalk(t, m, cmd)
	m = m.SetSize(60, 30)
	for range 120 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	}
	for _, line := range strings.Split(m.View(), "\n") {
		if w := lipgloss.Width(line); w > 60 {
			t.Errorf("a line %d wide in a 60-column window: %q", w, line)
		}
	}
}
