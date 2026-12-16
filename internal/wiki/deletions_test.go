package wiki

import (
	"testing"
	"time"
)

func TestDeletedSaveStaysDeleted(t *testing.T) {
	root := t.TempDir()
	phone, mac := newTestStore(t), newTestStore(t)
	const gone, played = "saves/gone.yaml", "saves/played.yaml"
	sync := func() {
		t.Helper()
		for range 2 {
			if err := phone.Sync(root, "phone"); err != nil {
				t.Fatal(err)
			}
			if err := mac.Sync(root, "mac"); err != nil {
				t.Fatal(err)
			}
		}
	}
	has := func(s *Store, name string) bool {
		t.Helper()
		_, ok, err := s.readDoc(name)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for _, name := range []string{gone, played} {
		if err := phone.writeDoc(name, []byte("name: x\n")); err != nil {
			t.Fatal(err)
		}
	}
	sync()
	if !has(mac, gone) || !has(mac, played) {
		t.Fatal("the saves didn't reach the Mac")
	}
	for _, id := range []string{"gone", "played"} {
		if err := phone.DeleteSave(id); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(1100 * time.Millisecond) // docs are stamped to the second
	if err := mac.writeDoc(played, []byte("name: y\n")); err != nil {
		t.Fatal(err)
	}
	sync()
	for name, s := range map[string]*Store{"phone": phone, "mac": mac} {
		if has(s, gone) {
			t.Errorf("%s: the deleted save came back", name)
		}
		if !has(s, played) {
			t.Errorf("%s: a save played after its deletion was lost", name)
		}
	}
	// Writing a save again after its deletion brings it to both.
	if err := mac.writeDoc(gone, []byte("name: z\n")); err != nil {
		t.Fatal(err)
	}
	sync()
	if !has(phone, gone) || !has(mac, gone) {
		t.Error("a save written again didn't reach both")
	}
}

// Another device's deletions touch nothing but saves.
func TestDeletionsOnlyReachSaves(t *testing.T) {
	s, dir := newTestStore(t), t.TempDir()
	if err := s.writeDoc("study.yaml", []byte("x: 1\n")); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Hour).Format(time.RFC3339)
	if err := writeExport(dir, exportDeleted, []byte("study.yaml: "+later+"\n")); err != nil {
		t.Fatal(err)
	}
	if err := s.importFolder(dir, true); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.readDoc("study.yaml"); err != nil || !ok {
		t.Error("the study doc was deleted:", err)
	}
}
