package uitest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlainStripsANSICodes(t *testing.T) {
	input := "\x1b[31mhello\x1b[0m"
	got := Plain(input)
	if got != "hello" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "hello")
	}
}

func TestPlainTrimsTrailingSpaces(t *testing.T) {
	input := "hello   \nworld   "
	got := Plain(input)
	if got != "hello\nworld" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "hello\nworld")
	}
}

func TestPlainHandlesMixedANSIAndTrailingSpaces(t *testing.T) {
	input := "\x1b[1;32mbold green\x1b[0m   \n\x1b[4munderlined\x1b[24m  "
	got := Plain(input)
	want := "bold green\nunderlined"
	if got != want {
		t.Errorf("Plain returned %q, want %q", got, want)
	}
}

func TestPlainReturnsEmptyForEmptyInput(t *testing.T) {
	got := Plain("")
	if got != "" {
		t.Errorf("Plain(%q) = %q, want %q", "", got, "")
	}
}

func TestPlainPreservesLeadingSpaces(t *testing.T) {
	input := "  indented"
	got := Plain(input)
	if got != "  indented" {
		t.Errorf("Plain(%q) = %q, want leading spaces preserved", input, got)
	}
}

func TestGoldenCreatesFileWhenUpdateSet(t *testing.T) {
	dir := t.TempDir()
	orig := os.Getenv("UPDATE_GOLDEN")
	t.Setenv("UPDATE_GOLDEN", "1")
	t.Cleanup(func() {
		if orig == "" {
			os.Unsetenv("UPDATE_GOLDEN")
		}
	})

	// Golden writes to testdata/<name>.golden relative to the working directory,
	// so chdir into our temp dir.
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(oldDir) })

	Golden(t, "sample", "hello world")

	data, err := os.ReadFile(filepath.Join(dir, "testdata", "sample.golden"))
	if err != nil {
		t.Fatalf("golden file not created: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("golden file content = %q, want %q", data, "hello world")
	}
}

func TestGoldenMatchesExistingFile(t *testing.T) {
	dir := t.TempDir()
	testdata := filepath.Join(dir, "testdata")
	if err := os.MkdirAll(testdata, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(testdata, "match.golden"), []byte("expected"), 0644); err != nil {
		t.Fatal(err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(oldDir) })

	// Should not fail when content matches.
	Golden(t, "match", "expected")
}

func TestWikiCreatesReadableStore(t *testing.T) {
	pages := map[string]string{
		"vocabulary/food.md": "---\ntype: vocabulary\nlevel: HSK1\n---\n\n# Food\n",
	}
	store := Wiki(t, pages)
	if store == nil {
		t.Fatal("Wiki returned nil store")
	}
	got, err := store.ListPages()
	if err != nil {
		t.Fatalf("ListPages: %v", err)
	}
	if len(got) == 0 {
		t.Error("Wiki store has no pages, want at least one")
	}
}

func TestWikiCreatesMultiplePages(t *testing.T) {
	pages := map[string]string{
		"vocabulary/a.md": "---\ntype: vocabulary\nlevel: HSK1\n---\n\n# A\n",
		"vocabulary/b.md": "---\ntype: vocabulary\nlevel: HSK2\n---\n\n# B\n",
	}
	store := Wiki(t, pages)
	got, err := store.ListPages()
	if err != nil {
		t.Fatalf("ListPages: %v", err)
	}
	if len(got) < 2 {
		t.Errorf("got %d pages, want at least 2", len(got))
	}
}

func TestMockTestPagesReturnsExpectedStructure(t *testing.T) {
	pages := MockTestPages()

	// Should have vocabulary/words-1.md and vocabulary/words-2.md
	for _, name := range []string{"vocabulary/words-1.md", "vocabulary/words-2.md"} {
		content, ok := pages[name]
		if !ok {
			t.Errorf("missing page %q", name)
			continue
		}
		if !strings.Contains(content, "type: vocabulary") {
			t.Errorf("%s missing vocabulary type frontmatter", name)
		}
		if !strings.Contains(content, "level: HSK4") {
			t.Errorf("%s missing HSK4 level", name)
		}
	}

	// Should have vocabulary/common.md
	if _, ok := pages["vocabulary/common.md"]; !ok {
		t.Error("missing vocabulary/common.md")
	}

	// Should have four lines pages
	for i := 1; i <= 4; i++ {
		name := "vocabulary/lines-" + string(rune('0'+i)) + ".md"
		if _, ok := pages[name]; !ok {
			t.Errorf("missing page %q", name)
		}
	}
}

func TestMockTestPagesWordCountPerPage(t *testing.T) {
	pages := MockTestPages()
	for _, name := range []string{"vocabulary/words-1.md", "vocabulary/words-2.md"} {
		content := pages[name]
		// Each word page has 10 vocabulary rows (pipe-delimited table rows
		// after the header and separator).
		rows := 0
		for _, line := range strings.Split(content, "\n") {
			if strings.HasPrefix(line, "|") && !strings.HasPrefix(line, "| Word") && !strings.HasPrefix(line, "|---") {
				rows++
			}
		}
		if rows != 10 {
			t.Errorf("%s: got %d word rows, want 10", name, rows)
		}
	}
}

func TestOverdueCharacterHasExpectedFields(t *testing.T) {
	c := OverdueCharacter
	for _, want := range []string{"type: character", "level: HSK1", "review_interval: 1", "last_reviewed: 2020-01-01", "书", "shū", "book"} {
		if !strings.Contains(c, want) {
			t.Errorf("OverdueCharacter missing %q", want)
		}
	}
}
