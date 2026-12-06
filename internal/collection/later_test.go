package collection

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func addChar(t *testing.T, root, file, ch string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "characters", file), []byte(charPage(ch, "氵 water", "7")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setIndex(t *testing.T, b Book, id string) int {
	t.Helper()
	for i, s := range b.Sets[Characters] {
		if s.ID == id {
			return i
		}
	}
	t.Fatalf("no set %s", id)
	return -1
}

// A claimed family pays for the characters mastered since (Clint): 10 铜钱
// each, no second 元宝, once.
func TestAClaimedFamilyPaysForCharactersMasteredSince(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "氵 water", "7"),
		"journey.yaml":       "cleared: {}\n",
	})
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, paid := Claim(store, b, Characters, setIndex(t, b, "radical-氵")); !paid {
		t.Fatal("the complete set didn't pay")
	}
	addChar(t, store.Dir, "hu2.md", "湖")
	if b, err = Load(store); err != nil {
		t.Fatal(err)
	}
	s := b.Sets[Characters][setIndex(t, b, "radical-氵")]
	if owed := b.Owed(Characters, s); len(owed) != 1 || owed[0] != "湖" {
		t.Fatalf("owed %v: want 湖", owed)
	}
	note, isErr, paid := Claim(store, b, Characters, setIndex(t, b, "radical-氵"))
	if isErr || !paid || !strings.Contains(note, "10 铜钱") || strings.Contains(note, "元宝") {
		t.Errorf("paying the new character: %q", note)
	}
	if b, err = Load(store); err != nil {
		t.Fatal(err)
	}
	if note, _, paid := Claim(store, b, Characters, setIndex(t, b, "radical-氵")); paid || note != "Already claimed." {
		t.Errorf("paid twice for 湖: %q", note)
	}
	if w, err := store.Wallet(); err != nil || w.Tongqian != 20+10 || w.Yuanbao != 1 {
		t.Errorf("purse %+v %v: want 30 铜钱 and 1 元宝", w, err)
	}
}

// A family claimed before claims kept their characters pays only for the
// characters mastered after it is first seen: nothing is paid twice.
func TestAnOldClaimPaysOnlyForLaterCharacters(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "氵 water", "7"),
		"journey.yaml":       "cleared: {}\nclaimed: [radical-水]\n",
	})
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	s := b.Sets[Characters][setIndex(t, b, "radical-氵")]
	if owed := b.Owed(Characters, s); len(owed) != 0 {
		t.Fatalf("owed %v for an old claim: want none", owed)
	}
	addChar(t, store.Dir, "hu2.md", "湖")
	if b, err = Load(store); err != nil {
		t.Fatal(err)
	}
	if owed := b.Owed(Characters, b.Sets[Characters][setIndex(t, b, "radical-氵")]); len(owed) != 1 || owed[0] != "湖" {
		t.Errorf("owed %v: want 湖", owed)
	}
}
