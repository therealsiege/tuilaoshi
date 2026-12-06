package collection

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func testWiki(t *testing.T, files map[string]string) *wiki.Store {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return wiki.NewStore(dir)
}

func charPage(ch, rad, interval string) string {
	return "---\ntype: character\nreview_interval: " + interval + "\n---\n\n# " + ch + "\n\n- **Character**: " + ch + "\n- **Radical**: " + rad + "\n"
}

func TestACompleteSetIsClaimedOnce(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/he2.md":  charPage("河", "氵 water", "7"),
		"characters/hai3.md": charPage("海", "氵 water", "1"),
		"characters/huo3.md": charPage("火", "火 fire", "7"),
		"journey.yaml":       "cleared: {}\ndefeated: [熊山君]\n",
	})
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Got[Enemies]["熊山君"] || len(b.Sets[Characters]) != 2 || b.Sets[Characters][0].ID != "radical-氵" {
		t.Fatalf("book %+v", b)
	}
	if note, isErr, paid := Claim(store, b, Characters, 0); !isErr || paid || !strings.Contains(note, "1 more") {
		t.Errorf("an incomplete set: %q", note)
	}
	note, isErr, paid := Claim(store, b, Characters, 1)
	if isErr || !paid || !strings.Contains(note, "10 铜钱 + 1 元宝") {
		t.Fatalf("claiming fire: %q", note)
	}
	if b, err = Load(store); err != nil {
		t.Fatal(err)
	}
	if have, complete, claimed := b.Status(Characters, b.Sets[Characters][1]); have != 1 || !complete || !claimed {
		t.Errorf("fire: have %d complete %v claimed %v", have, complete, claimed)
	}
	if note, _, paid := Claim(store, b, Characters, 1); paid || note != "Already claimed." {
		t.Errorf("claimed twice: %q", note)
	}
	if w, err := store.Wallet(); err != nil || w.Yuanbao != 1 || w.Tongqian != 10 {
		t.Errorf("purse %+v %v", w, err)
	}
	if b.Done(Characters) != 1 {
		t.Errorf("done %d", b.Done(Characters))
	}
}

// A Book loaded before the set was claimed elsewhere (another window, a
// second tap) doesn't report a payment that didn't happen.
func TestAStaleBookDoesntPayTwice(t *testing.T) {
	store := testWiki(t, map[string]string{
		"characters/huo3.md": charPage("火", "火 fire", "7"),
		"journey.yaml":       "cleared: {}\n",
	})
	b, err := Load(store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, paid := Claim(store, b, Characters, 0); !paid {
		t.Fatal("the first claim didn't pay")
	}
	if note, isErr, paid := Claim(store, b, Characters, 0); paid || isErr || note != "Already claimed." {
		t.Errorf("a stale book claimed again: %q, error %v, paid %v", note, isErr, paid)
	}
	if w, err := store.Wallet(); err != nil || w.Yuanbao != 1 || w.Tongqian != 10 {
		t.Errorf("purse %+v %v", w, err)
	}
}
