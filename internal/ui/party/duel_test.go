package party

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	"github.com/therealsiege/tuilaoshi/internal/claude"
	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
)

func TestALateMoveIsNotTakenByTheNextDuel(t *testing.T) {
	m := partyWith(t, "cleared: {}\n")
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		return claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}}, nil
	}
	m, first := m.Update(press("i"))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc}) // left while the referee thinks
	m, _ = m.Update(press("i"))
	if m.duel == nil || !m.duel.waiting {
		t.Fatal("no new duel waiting on its opening")
	}
	m = m.onDuel(first().(tea.BatchMsg)[0]().(duelMsg))
	d := m.duel
	if !d.waiting || len(d.Chain) != 0 || d.Lives != bonds.DuelLives || d.Links != 0 {
		t.Errorf("the new duel took the old one's move: waiting %v, chain %v, lives %d, links %d", d.waiting, d.Chain, d.Lives, d.Links)
	}
}

// An opening move that fails ends the duel, or the learner's first idiom
// would be taken for the opener and dropped (#543).
func TestAFailedOpenerEndsTheDuel(t *testing.T) {
	m := partyWith(t, "cleared: {}\n")
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		return claude.IdiomTurn{}, errors.New("offline")
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	if m.duel != nil {
		t.Fatalf("the duel stayed open on an empty chain: %+v", m.duel.Duel)
	}
	if !strings.Contains(m.note, "offline") {
		t.Errorf("note %q doesn't say why", m.note)
	}
}

// An idiom whose referee call fails is given back to type again, not
// lost (#639).
func TestAFailedMoveGivesTheIdiomBack(t *testing.T) {
	m := partyWith(t, "cleared: {}\n")
	fail := false
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		if fail {
			return claude.IdiomTurn{}, errors.New("offline")
		}
		return claude.IdiomTurn{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}}, nil
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	fail = true
	m.input.SetValue("意气风发")
	m, move := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(move().(duelMsg))
	if got := m.input.Value(); got != "意气风发" {
		t.Errorf("input after a failed move = %q, want the idiom back", got)
	}
	if m.duel == nil || !strings.Contains(m.duel.Note, "offline") {
		t.Errorf("the failure isn't shown: %+v", m.duel)
	}
}

// A duel won while its session can't be saved says so, and esc saves it
// again: the session once, and the win's pay once (#584).
func TestADuelThatCantBeSavedIsToldAndSavedOnEsc(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"journey.yaml": "cleared: {}\n",
		"sessions":     "a file where the sessions folder should be",
	})
	m := New(store, nil, nil).SetSize(100, 30).Refresh()
	turns := []claude.IdiomTurn{
		{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}},
		{Valid: true, Played: claude.Idiom{Text: "意气风发", Pinyin: "yì qì fēng fā", Meaning: "high-spirited"}}, // stumped: no reply
	}
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		turn := turns[0]
		turns = turns[1:]
		return turn, nil
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	m.input.SetValue("意气风发")
	m, move := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(move().(duelMsg))
	if m.duel == nil || !m.duel.Won {
		t.Fatalf("the duel wasn't won: %+v", m.duel)
	}
	if v := m.View(); !strings.Contains(v, "Could not save") {
		t.Errorf("the duel screen doesn't say the save failed:\n%s", v)
	}

	if err := os.Remove(filepath.Join(store.Dir, "sessions")); err != nil {
		t.Fatal(err)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.duel != nil {
		t.Fatal("esc didn't leave the duel once it saved")
	}
	files, err := os.ReadDir(filepath.Join(store.Dir, "sessions"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d session files saved (%v), want 1", len(files), err)
	}
	w, err := store.Wallet()
	if want := bonds.DuelWinPay + 1; err != nil || w.Tongqian != want { // the win, and the idiom recalled
		t.Errorf("purse %d (%v), want %d", w.Tongqian, err, want)
	}
	if strings.Contains(m.View(), "Could not save") {
		t.Errorf("a save that worked is still reported:\n%s", m.View())
	}
}

// A duel left with esc while its save still fails is told on the party
// screen, not dropped in silence (#584).
func TestADuelLeftUnsavedIsToldOnTheParty(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"journey.yaml": "cleared: {}\n",
		"sessions":     "a file where the sessions folder should be",
	})
	m := New(store, nil, nil).SetSize(100, 30).Refresh()
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		return claude.IdiomTurn{Valid: false, Reply: claude.Idiom{Text: "一心一意"}, Note: "no"}, nil
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	m.input.SetValue("画蛇添足")
	m, move := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(move().(duelMsg)) // a miss: the session owes one answer
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.duel != nil {
		t.Fatal("esc didn't leave the duel")
	}
	if v := m.View(); !strings.Contains(v, "Could not save") {
		t.Errorf("the party doesn't say the duel wasn't saved:\n%s", v)
	}
}

// A duel open when the screen is left another way, or the game quits,
// keeps its answers, as esc does (#592).
func TestLeavingAnOpenDuelSavesIt(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{"journey.yaml": "cleared: {}\n"})
	m := New(store, nil, nil).SetSize(100, 30).Refresh()
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		return claude.IdiomTurn{Valid: false, Reply: claude.Idiom{Text: "一心一意"}, Note: "no"}, nil
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	m.input.SetValue("画蛇添足")
	m, move := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(move().(duelMsg)) // a miss: the session owes one answer
	m = m.Leave()
	if m.duel != nil || m.SaveErr() != nil {
		t.Fatalf("leaving didn't close and save the duel: open %v, err %v", m.duel != nil, m.SaveErr())
	}
	files, err := os.ReadDir(filepath.Join(store.Dir, "sessions"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d session files saved (%v), want 1", len(files), err)
	}
}

// A won duel whose save failed is saved on leaving, its pay once; one that
// still can't be saved is reported (#592).
func TestLeavingAWonDuelSavesWhatFailed(t *testing.T) {
	store := uitest.Wiki(t, map[string]string{
		"journey.yaml": "cleared: {}\n",
		"sessions":     "a file where the sessions folder should be",
	})
	m := New(store, nil, nil).SetSize(100, 30).Refresh()
	turns := []claude.IdiomTurn{
		{Valid: true, Reply: claude.Idiom{Text: "一心一意", Pinyin: "yī xīn yī yì", Meaning: "wholeheartedly"}},
		{Valid: true, Played: claude.Idiom{Text: "意气风发", Pinyin: "yì qì fēng fā", Meaning: "high-spirited"}},
	}
	m.mover = func(context.Context, string, []string, string, bool) (claude.IdiomTurn, error) {
		turn := turns[0]
		turns = turns[1:]
		return turn, nil
	}
	m, open := m.Update(press("i"))
	m = m.onDuel(open().(tea.BatchMsg)[0]().(duelMsg))
	m.input.SetValue("意气风发")
	m, move := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m.onDuel(move().(duelMsg))
	if m.duel == nil || !m.duel.Won {
		t.Fatalf("the duel wasn't won: %+v", m.duel)
	}
	if left := m.Leave(); left.SaveErr() == nil {
		t.Error("a duel still unsaved on leaving isn't reported")
	}

	if err := os.Remove(filepath.Join(store.Dir, "sessions")); err != nil {
		t.Fatal(err)
	}
	m = m.Leave()
	if m.SaveErr() != nil {
		t.Fatalf("leaving: %v", m.SaveErr())
	}
	m = m.Leave() // nothing open: nothing saved twice
	files, err := os.ReadDir(filepath.Join(store.Dir, "sessions"))
	if err != nil || len(files) != 1 {
		t.Errorf("%d session files saved (%v), want 1", len(files), err)
	}
	w, err := store.Wallet()
	if want := bonds.DuelWinPay + 1; err != nil || w.Tongqian != want {
		t.Errorf("purse %d (%v), want %d", w.Tongqian, err, want)
	}
}
