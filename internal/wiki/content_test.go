package wiki

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Downloaded content (the phone's copy from the server) is read over the
// bundled wiki, course by course; a course only the bundle has still reads.
func TestDownloadedContentIsReadOverTheWiki(t *testing.T) {
	s := NewStore(t.TempDir())
	s.Content = t.TempDir()
	writeFiles(t, s.Dir, map[string]string{
		"private/courses/alpha/episodes/a1/zh.srt": "1\n00:00:01,000 --> 00:00:02,000\n旧的\n",
		"private/courses/beta/episodes/b1/zh.srt":  "1\n00:00:01,000 --> 00:00:02,000\n只有包里\n",
		"private/courses/alpha/vocabulary/l01.md":  "---\ntype: vocabulary\n---\n# Old\n",
	})
	writeFiles(t, s.Content, map[string]string{
		"private/courses/alpha/episodes/a1/zh.srt": "1\n00:00:01,000 --> 00:00:02,000\n新的\n",
		"private/courses/alpha/episodes/a2/zh.srt": "1\n00:00:01,000 --> 00:00:02,000\n第二\n",
		"private/courses/alpha/vocabulary/l01.md":  "---\ntype: vocabulary\n---\n# New\n",
		"private/courses/alpha/vocabulary/l02.md":  "---\ntype: vocabulary\n---\n# Two\n",
	})

	eps, err := s.CourseEpisodes()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range eps {
		got = append(got, e.Lines[0].Chinese)
	}
	if want := []string{"新的", "第二", "只有包里"}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("episodes = %v, want %v", got, want)
	}

	page, err := s.ReadPage("private/courses/alpha/vocabulary/l01.md")
	if err != nil || page.Title != "New" {
		t.Errorf("ReadPage = %q, %v; want the downloaded page", page.Title, err)
	}
	pages, err := s.ListPagesByType("vocabulary")
	if err != nil || len(pages) != 2 {
		t.Errorf("listed %d vocabulary pages, %v; want the downloaded two, once each", len(pages), err)
	}
}

// With no Content, or a Content folder not yet made, the wiki reads as before.
func TestMissingContentFallsBackToTheWiki(t *testing.T) {
	s := NewStore(t.TempDir())
	s.Content = filepath.Join(t.TempDir(), "not-yet")
	writeFiles(t, s.Dir, map[string]string{"private/courses/alpha/episodes/a1/zh.srt": "1\n00:00:01,000 --> 00:00:02,000\n包里\n"})
	if eps, err := s.CourseEpisodes(); err != nil || len(eps) != 1 {
		t.Errorf("episodes %d, %v", len(eps), err)
	}
	if _, err := s.ListPages(); err != nil {
		t.Errorf("ListPages with no content folder: %v", err)
	}
}
