package shrine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func shrineWith(t *testing.T, copper int) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "journey.yaml"), []byte("cleared: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := wiki.NewStore(dir)
	if err := store.Earn(wiki.Wallet{Tongqian: copper}); err != nil {
		t.Fatal(err)
	}
	return store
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
