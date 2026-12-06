package shrine

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func shrineWith(t *testing.T, copper int) *wiki.Store {
	t.Helper()
	store, _ := shrineIn(t, copper)
	return store
}

func shrineIn(t *testing.T, copper int) (*wiki.Store, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "journey.yaml"), []byte("cleared: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := wiki.NewStore(dir)
	if err := store.Earn(wiki.Wallet{Tongqian: copper}); err != nil {
		t.Fatal(err)
	}
	return store, dir
}

func item(t *testing.T, id string) journey.Gear {
	t.Helper()
	g := journey.GearByID(id)
	if g == nil {
		t.Fatalf("no item %s", id)
	}
	return *g
}

func load(t *testing.T, store *wiki.Store) Shelf {
	t.Helper()
	sh, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	return sh
}

func TestBuyWearTakeOffAndWait(t *testing.T) {
	store := shrineWith(t, 100)
	sh := load(t, store)
	if sh.State(item(t, "peach-staff")) != "sale" || sh.State(item(t, "demon-mirror")) != "later" || sh.State(item(t, "hide-vest")) != "craft" {
		t.Fatal("a new pilgrim's shelf")
	}
	base := sh.Sheet()
	if note, isErr, coins := Act(store, sh, item(t, "peach-staff")); isErr || !coins || !strings.Contains(note, "Bought and put on") {
		t.Fatalf("buying the staff: %q", note)
	}
	sh = load(t, store)
	if sh.State(item(t, "peach-staff")) != "worn" || sh.Wallet.Tongqian != 20 || sh.Sheet().Damage != base.Damage+3 {
		t.Fatalf("after buying: %+v, sheet %+v", sh.Wallet, sh.Sheet())
	}
	if note, _, coins := Act(store, sh, item(t, "peach-staff")); coins || !strings.Contains(note, "Took off") {
		t.Errorf("taking it off: %q", note)
	}
	if note, isErr, _ := Act(store, load(t, store), item(t, "talisman")); !isErr || !strings.Contains(note, "100 more 铜钱") {
		t.Errorf("beyond the purse: %q", note)
	}
	if note, isErr, _ := Act(store, sh, item(t, "demon-mirror")); !isErr || !strings.Contains(note, "after tribulation 25") {
		t.Errorf("not yet on the shelf: %q", note)
	}
}

func TestCraftFromMaterials(t *testing.T) {
	store := shrineWith(t, 100)
	if note, isErr, _ := Act(store, load(t, store), item(t, "hide-vest")); !isErr || !strings.Contains(note, "3 兽皮") {
		t.Fatalf("without hides: %q", note)
	}
	if err := store.AddMaterials([]string{"hide", "hide", "hide"}); err != nil {
		t.Fatal(err)
	}
	if note, isErr, _ := Act(store, load(t, store), item(t, "hide-vest")); isErr || !strings.Contains(note, "Crafted") {
		t.Fatalf("crafting: %q", note)
	}
	if sh := load(t, store); sh.Kit.Worn["robe"] != "hide-vest" || sh.Wallet.Tongqian != 80 {
		t.Errorf("crafted: worn %v, purse %+v", sh.Kit.Worn, sh.Wallet)
	}
}

// failSaves makes saves of the progress fail when the saved body matches
// like (an SQL LIKE pattern).
func failSaves(t *testing.T, dir, like string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "progress.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck // test
	for _, op := range []string{"INSERT", "UPDATE"} {
		if _, err := db.Exec(`CREATE TRIGGER full_` + op + ` BEFORE ` + op + ` ON docs WHEN NEW.body LIKE '` + like + `' BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
	}
}

// A craft that can't be saved says so, not that materials are missing.
func TestACraftThatCantBeSavedSaysSo(t *testing.T) {
	store, dir := shrineIn(t, 100)
	if err := store.AddMaterials([]string{"hide", "hide", "hide"}); err != nil {
		t.Fatal(err)
	}
	sh := load(t, store)
	failSaves(t, dir, "%")
	note, isErr, coins := Act(store, sh, item(t, "hide-vest"))
	if !isErr || coins || strings.Contains(note, "it takes") || !strings.Contains(note, "disk full") {
		t.Errorf("note %q, isErr %v, coins %v", note, isErr, coins)
	}
}

// Coins spent are reported even when putting the item on then fails.
func TestPaidButNotPutOnStillSpentCoins(t *testing.T) {
	for _, id := range []string{"hide-vest", "peach-staff"} {
		store, dir := shrineIn(t, 100)
		if err := store.AddMaterials([]string{"hide", "hide", "hide"}); err != nil {
			t.Fatal(err)
		}
		g := item(t, id)
		sh := load(t, store)
		failSaves(t, dir, "%"+g.Slot+": "+id+"%")
		note, isErr, coins := Act(store, sh, g)
		if !isErr || !coins || !strings.Contains(note, "disk full") {
			t.Errorf("%s: note %q, isErr %v, coins %v", id, note, isErr, coins)
		}
		if after := load(t, store); !after.Owns(id) {
			t.Errorf("%s: not owned after paying", id)
		}
	}
}
