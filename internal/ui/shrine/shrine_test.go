package shrine

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/ui/uitest"
	"github.com/therealsiege/tuilaoshi/internal/wiki"

	_ "modernc.org/sqlite"
)

func shrineWith(t *testing.T, copper int) Model {
	t.Helper()
	store := uitest.Wiki(t, map[string]string{"journey.yaml": "cleared: {}\n"})
	if err := store.Earn(wiki.Wallet{Tongqian: copper}); err != nil {
		t.Fatal(err)
	}
	return New(store).SetSize(100, 40).Refresh()
}

// pick moves the cursor to an item by id.
func pick(t *testing.T, m Model, id string) Model {
	t.Helper()
	for i, g := range m.items {
		if g.ID == id {
			m.cursor = i
			return m
		}
	}
	t.Fatalf("no item %s", id)
	return m
}

var enter = tea.KeyMsg{Type: tea.KeyEnter}

func TestShrineScreen(t *testing.T) {
	uitest.Golden(t, "shrine", shrineWith(t, 100).View())
}

func TestBuyWearAndTakeOff(t *testing.T) {
	m := pick(t, shrineWith(t, 100), "peach-staff")
	m, _ = m.Update(enter)
	if m.noteErr || m.shelf.Kit.Worn["weapon"] != "peach-staff" || m.shelf.Wallet.Tongqian != 20 {
		t.Fatalf("after buying the staff: %q, worn %v, purse %+v", m.note, m.shelf.Kit.Worn, m.shelf.Wallet)
	}
	if !strings.Contains(m.View(), "+3 damage per hit") {
		t.Errorf("character sheet doesn't show the staff:\n%s", m.View())
	}
	m, _ = m.Update(enter)
	if m.shelf.Kit.Worn["weapon"] != "" || m.shelf.Wallet.Tongqian != 20 {
		t.Fatalf("enter on worn gear should take it off for free: worn %v, purse %+v", m.shelf.Kit.Worn, m.shelf.Wallet)
	}
	m = pick(t, m, "talisman")
	m, _ = m.Update(enter)
	if !m.noteErr || !strings.Contains(m.note, "100 more 铜钱") || len(m.shelf.Kit.Owned) != 1 {
		t.Errorf("buying beyond the purse: %q, owned %v", m.note, m.shelf.Kit.Owned)
	}
	m = pick(t, m, "demon-mirror")
	m, _ = m.Update(enter)
	if !m.noteErr || !strings.Contains(m.note, "after tribulation 25") {
		t.Errorf("an item not yet on the shelf: %q", m.note)
	}
}

func TestCraftFromMaterials(t *testing.T) {
	m := pick(t, shrineWith(t, 100), "hide-vest")
	m, _ = m.Update(enter)
	if !m.noteErr || !strings.Contains(m.note, "3 兽皮") {
		t.Fatalf("crafting without hides: %q", m.note)
	}
	if err := m.store.AddMaterials([]string{"hide", "hide", "hide"}); err != nil {
		t.Fatal(err)
	}
	m = m.Refresh()
	m, _ = m.Update(enter)
	if m.noteErr || m.shelf.Kit.Worn["robe"] != "hide-vest" || m.shelf.Wallet.Tongqian != 80 {
		t.Errorf("crafted: %q, worn %v, purse %+v", m.note, m.shelf.Kit.Worn, m.shelf.Wallet)
	}
}

// Bought but not put on (the second save failed): the screen shows what
// was spent and that the item is owned, not the old purse and its price,
// as well as why it isn't worn (#744).
func TestPaidButNotPutOnShowsThePurchase(t *testing.T) {
	m := shrineWith(t, 100)
	db, err := sql.Open("sqlite", "file:"+filepath.Join(m.store.Dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })                  //nolint:errcheck // test
	for _, op := range []string{"INSERT", "UPDATE"} { // putting it on can't be saved
		if _, err := db.Exec(`CREATE TRIGGER full_` + op + ` BEFORE ` + op + ` ON docs WHEN NEW.body LIKE '%weapon: peach-staff%' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = pick(t, m, "peach-staff").Update(enter)
	if !m.noteErr || !strings.Contains(m.note, "disk full") {
		t.Errorf("note %q (err %v), want the failed save", m.note, m.noteErr)
	}
	if m.shelf.Wallet.Tongqian != 20 || !m.shelf.Owns("peach-staff") {
		t.Errorf("the screen shows %d 铜钱, owns the staff %v; want 20 and owned", m.shelf.Wallet.Tongqian, m.shelf.Owns("peach-staff"))
	}
}
