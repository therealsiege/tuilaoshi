package uitest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlainStripsANSI(t *testing.T) {
	input := "\x1b[31mhello\x1b[0m \x1b[1;32mworld\x1b[0m"
	got := Plain(input)
	if got != "hello world" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "hello world")
	}
}

func TestPlainTrimsTrailingSpaces(t *testing.T) {
	input := "hello   \nworld   "
	got := Plain(input)
	if got != "hello\nworld" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "hello\nworld")
	}
}

func TestPlainCombinedANSIAndSpaces(t *testing.T) {
	input := "\x1b[33mfoo\x1b[0m   \n\x1b[34mbar\x1b[0m  "
	got := Plain(input)
	if got != "foo\nbar" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "foo\nbar")
	}
}

func TestPlainEmptyString(t *testing.T) {
	got := Plain("")
	if got != "" {
		t.Errorf("Plain(%q) = %q, want empty", "", got)
	}
}

func TestPlainNoANSI(t *testing.T) {
	input := "plain text"
	got := Plain(input)
	if got != "plain text" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "plain text")
	}
}

func TestPlainCursorCodes(t *testing.T) {
	// CSI sequences with ? (e.g. \x1b[?25l to hide cursor)
	input := "\x1b[?25lhidden cursor\x1b[?25h"
	got := Plain(input)
	if got != "hidden cursor" {
		t.Errorf("Plain(%q) = %q, want %q", input, got, "hidden cursor")
	}
}

func TestGoldenCreatesFileOnUpdate(t *testing.T) {
	dir := t.TempDir()
	orig := os.Getenv("UPDATE_GOLDEN")
	t.Setenv("UPDATE_GOLDEN", "1")
	defer func() {
		if orig == "" {
			os.Unsetenv("UPDATE_GOLDEN")
		} else {
			os.Setenv("UPDATE_GOLDEN", orig)
		}
	}()

	// Golden writes to testdata/<name>.golden relative to cwd, so chdir
	// to a temp directory.
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	Golden(t, "example", "\x1b[31mhello\x1b[0m   ")
	data, err := os.ReadFile(filepath.Join(dir, "testdata", "example.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("golden file = %q, want %q", data, "hello")
	}
}

func TestGoldenMatchesExisting(t *testing.T) {
	dir := t.TempDir()
	testdata := filepath.Join(dir, "testdata")
	if err := os.MkdirAll(testdata, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(testdata, "match.golden"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	// Should not fail because the screen output matches the golden file.
	Golden(t, "match", "hello")
}

func TestWikiCreatesStore(t *testing.T) {
	pages := map[string]string{
		"vocabulary/test.md": "---\ntype: vocabulary\nlevel: HSK1\n---\n\n# Test\n",
		"grammar/test.md":    "---\ntype: grammar\nlevel: HSK2\n---\n\n# Grammar\n",
	}
	store := Wiki(t, pages)
	if store == nil {
		t.Fatal("Wiki returned nil store")
	}
}

func TestWikiCreatesNestedDirectories(t *testing.T) {
	pages := map[string]string{
		"deep/nested/page.md": "content",
	}
	store := Wiki(t, pages)
	if store == nil {
		t.Fatal("Wiki returned nil store for nested dirs")
	}
}

func TestMockTestPagesReturnsExpectedKeys(t *testing.T) {
	pages := MockTestPages()

	// Should have 2 word pages + 1 common page + 4 line pages = 7
	if len(pages) != 7 {
		t.Errorf("MockTestPages() returned %d pages, want 7", len(pages))
	}

	expectedKeys := []string{
		"vocabulary/words-1.md",
		"vocabulary/words-2.md",
		"vocabulary/common.md",
		"vocabulary/lines-1.md",
		"vocabulary/lines-2.md",
		"vocabulary/lines-3.md",
		"vocabulary/lines-4.md",
	}
	for _, k := range expectedKeys {
		if _, ok := pages[k]; !ok {
			t.Errorf("MockTestPages() missing key %q", k)
		}
	}
}

func TestMockTestPagesWordPagesHaveFrontmatter(t *testing.T) {
	pages := MockTestPages()
	for _, key := range []string{"vocabulary/words-1.md", "vocabulary/words-2.md"} {
		content := pages[key]
		if !strings.Contains(content, "type: vocabulary") {
			t.Errorf("%s missing vocabulary type in frontmatter", key)
		}
		if !strings.Contains(content, "level: HSK4") {
			t.Errorf("%s missing HSK4 level in frontmatter", key)
		}
	}
}

func TestMockTestPagesWordPagesHaveTableRows(t *testing.T) {
	pages := MockTestPages()
	for _, key := range []string{"vocabulary/words-1.md", "vocabulary/words-2.md"} {
		content := pages[key]
		// Each word page should have 10 vocabulary rows (pipe-separated lines
		// after the header divider).
		lines := strings.Split(content, "\n")
		dataRows := 0
		pastHeader := false
		for _, line := range lines {
			if strings.HasPrefix(line, "|---|") {
				pastHeader = true
				continue
			}
			if pastHeader && strings.HasPrefix(line, "| ") {
				dataRows++
			}
		}
		if dataRows != 10 {
			t.Errorf("%s has %d data rows, want 10", key, dataRows)
		}
	}
}

func TestMockTestPagesCommonPageHasHSK3(t *testing.T) {
	pages := MockTestPages()
	common := pages["vocabulary/common.md"]
	if !strings.Contains(common, "level: HSK3") {
		t.Error("common page missing HSK3 level")
	}
}

func TestMockTestPagesLinePagesHaveExamples(t *testing.T) {
	pages := MockTestPages()
	for i := 1; i <= 4; i++ {
		key := "vocabulary/lines-" + string(rune('0'+i)) + ".md"
		content := pages[key]
		if !strings.Contains(content, "Example Sentences") {
			t.Errorf("%s missing Example Sentences heading", key)
		}
		// Each line page should have 5 example sentences (list items).
		count := strings.Count(content, "\n- ")
		if count != 5 {
			t.Errorf("%s has %d example lines, want 5", key, count)
		}
	}
}

func TestOverdueCharacterHasFrontmatter(t *testing.T) {
	if !strings.Contains(OverdueCharacter, "type: character") {
		t.Error("OverdueCharacter missing type: character")
	}
	if !strings.Contains(OverdueCharacter, "level: HSK1") {
		t.Error("OverdueCharacter missing level: HSK1")
	}
	if !strings.Contains(OverdueCharacter, "书") {
		t.Error("OverdueCharacter missing character 书")
	}
}
