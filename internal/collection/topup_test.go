package collection

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func addPage(t *testing.T, store *wiki.Store, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(store.Dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, store *wiki.Store) Book {
	t.Helper()
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func wallet(t *testing.T, store *wiki.Store) wiki.Wallet {
	t.Helper()
	w, err := store.Wallet()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func waterSet(t *testing.T, b Book) int {
	t.Helper()
	for i, s := range b.Sets[Characters] {
		if s.ID == "radical-氵" {
			return i
		}
	}
	t.Fatalf("no water set in %+v", b.Sets[Characters])
	return -1
}

// A claimed family pays 10 铜钱 for each character mastered since the claim,
// with no second 元宝, and never pays a character twice (Clint, Dec 6).
func TestAClaimedFamilyPaysTheCharactersMasteredSince(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md": charPage("河", "氵 water", "7"),
		"journey.yaml":      "cleared: {}\n",
	})
	b := load(t, store)
	if _, _, paid := Claim(store, b, Characters, waterSet(t, b)); !paid {
		t.Fatal("the one-character water family didn't pay")
	}
	addPage(t, store, "characters/hai3.md", charPage("海", "氵 water", "7"))
	addPage(t, store, "characters/hu2.md", charPage("湖", "氵 water", "7"))
	addPage(t, store, "characters/jiang1.md", charPage("江", "氵 water", "1"))
	b = load(t, store)
	i := waterSet(t, b)
	if owed := b.Owed(Characters, b.Sets[Characters][i]); len(owed) != 2 {
		t.Errorf("owed %v: want 海 and 湖", owed)
	}
	before := wallet(t, store)
	note, isErr, paid := Claim(store, b, Characters, i)
	after := wallet(t, store)
	if isErr || !paid || !strings.Contains(note, "2 mastered") || after.Tongqian-before.Tongqian != 20 || after.Yuanbao != before.Yuanbao {
		t.Errorf("top-up %q: wallet %+v -> %+v", note, before, after)
	}
	if note, _, paid := Claim(store, b, Characters, i); paid || note != "Already claimed." { // a stale book
		t.Errorf("paid twice: %q", note)
	}
	b = load(t, store)
	if owed := b.Owed(Characters, b.Sets[Characters][waterSet(t, b)]); len(owed) != 0 {
		t.Errorf("still owed %v", owed)
	}
}

// A family claimed before its characters were kept counts as paid for the
// ones mastered now, and pays only for those mastered from here on.
func TestAnOldClaimPaysOnlyFromNowOn(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "氵 water", "7"),
		"journey.yaml":       "cleared: {}\nclaimed: [radical-氵]\n",
	})
	b := load(t, store)
	if owed := b.Owed(Characters, b.Sets[Characters][waterSet(t, b)]); len(owed) != 0 {
		t.Errorf("an old claim owes %v", owed)
	}
	addPage(t, store, "characters/hu2.md", charPage("湖", "氵 water", "7"))
	b = load(t, store)
	if owed := b.Owed(Characters, b.Sets[Characters][waterSet(t, b)]); strings.Join(owed, "") != "湖" {
		t.Errorf("owed %v: want 湖 alone", owed)
	}
}

// Enemy sets are fixed and never pay again.
func TestEnemySetsOweNothing(t *testing.T) {
	b := Book{Claimed: []string{"enemies-13"}, Got: [2]map[string]bool{{"熊山君": true}}}
	if owed := b.Owed(Enemies, journey.CardSet{ID: "enemies-13", Members: []string{"熊山君"}}); owed != nil {
		t.Errorf("owed %v", owed)
	}
}
