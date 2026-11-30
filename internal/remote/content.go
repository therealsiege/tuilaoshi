package remote

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Course content: the files of wiki/private/courses, by their path there
// (the course's folder first), kept on the server for allow-listed
// accounts only (web/app/api/content). The Mac publishes them; the phone
// downloads them into its own container.

// contentExts are the kinds of file the server takes, as in
// web/lib/content.ts.
var contentExts = map[string]bool{
	".md": true, ".srt": true, ".vtt": true, ".txt": true, ".yaml": true, ".json": true,
	".mp3": true, ".m4a": true, ".aac": true, ".wav": true, ".ogg": true,
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
}

var contentSegment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]{0,99}$`)

// ContentPath reports whether rel (slash-separated) is a path the server
// takes: two to eight plain segments ending in a known extension.
func ContentPath(rel string) bool {
	parts := strings.Split(rel, "/")
	if len(rel) > 255 || len(parts) < 2 || len(parts) > 8 || parts[0] == "manifest" {
		return false
	}
	for _, p := range parts {
		if !contentSegment.MatchString(p) {
			return false
		}
	}
	return contentExts[strings.ToLower(path.Ext(rel))]
}

// ContentFile is one file in the server's manifest.
type ContentFile struct {
	Path        string `json:"path"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
	ContentType string `json:"contentType"`
	Updated     string `json:"updated"`
}

func contentURL(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return "/api/content/" + strings.Join(parts, "/")
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Manifest lists the content on the server.
func (c Client) Manifest(ctx context.Context) ([]ContentFile, error) {
	var m struct {
		Files []ContentFile `json:"files"`
	}
	err := c.call(ctx, "GET", "/api/content/manifest", nil, &m)
	return m.Files, err
}

// PutContent uploads one file.
func (c Client) PutContent(ctx context.Context, rel string, data []byte) error {
	_, _, err := c.send(ctx, "PUT", contentURL(rel), data, map[string]string{
		"Content-Type": "application/octet-stream", "X-Content-SHA256": hashOf(data),
	})
	return err
}

// DeleteContent removes one file from the server.
func (c Client) DeleteContent(ctx context.Context, rel string) error {
	_, _, err := c.send(ctx, "DELETE", contentURL(rel), nil, nil)
	return err
}

// GetContent downloads one file, checking it against want, its hash.
func (c Client) GetContent(ctx context.Context, rel, want string) ([]byte, error) {
	data, _, err := c.send(ctx, "GET", contentURL(rel), nil, nil)
	if err != nil {
		return nil, err
	}
	if got := hashOf(data); got != want {
		return nil, fmt.Errorf("content %s: downloaded file doesn't match its hash", rel)
	}
	return data, nil
}

// Progress hears how far a publish or download has got, in files.
type Progress func(done, total int)

// localContent hashes the content files under root by relative path,
// leaving out what the server wouldn't take (counted in skipped).
func localContent(root string) (files map[string]string, skipped int, err error) {
	files = map[string]string{}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) && p == root {
			return fs.SkipAll
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !ContentPath(rel) {
			skipped++
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[rel] = hashOf(data)
		return nil
	})
	return files, skipped, err
}

// PublishResult counts what a publish did.
type PublishResult struct {
	Uploaded, Unchanged, Deleted, Skipped int
}

// Publish uploads the content under root (wiki/private/courses) whose
// hash the server doesn't already have. With prune it also deletes files
// the server has that root no longer does.
func (c Client) Publish(ctx context.Context, root string, prune bool, progress Progress) (PublishResult, error) {
	var r PublishResult
	local, skipped, err := localContent(root)
	if err != nil {
		return r, err
	}
	r.Skipped = skipped
	server, err := c.Manifest(ctx)
	if err != nil {
		return r, err
	}
	have := map[string]string{}
	for _, f := range server {
		have[f.Path] = f.SHA256
	}
	paths := make([]string, 0, len(local))
	for rel := range local {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	var gone []string
	if prune {
		for _, f := range server {
			if _, ok := local[f.Path]; !ok {
				gone = append(gone, f.Path)
			}
		}
	}
	total := len(paths) + len(gone)
	for i, rel := range paths {
		if have[rel] == local[rel] {
			r.Unchanged++
		} else {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				return r, err
			}
			if err := c.PutContent(ctx, rel, data); err != nil {
				return r, fmt.Errorf("upload %s: %w", rel, err)
			}
			r.Uploaded++
		}
		if progress != nil {
			progress(i+1, total)
		}
	}
	for i, rel := range gone {
		if err := c.DeleteContent(ctx, rel); err != nil {
			return r, fmt.Errorf("delete %s: %w", rel, err)
		}
		r.Deleted++
		if progress != nil {
			progress(len(paths)+i+1, total)
		}
	}
	return r, nil
}

// DownloadResult counts what a download did.
type DownloadResult struct {
	Downloaded int   `json:"downloaded"`
	Unchanged  int   `json:"unchanged"`
	Removed    int   `json:"removed"`
	Total      int   `json:"total"`
	Bytes      int64 `json:"bytes"`
}

// Download brings dest (the device's copy of wiki/private/courses) level
// with the server: files whose hash differs are fetched, each written
// whole before it replaces the old one, and files the server no longer
// lists are removed. Nothing outside dest is touched.
func (c Client) Download(ctx context.Context, dest string, progress Progress) (DownloadResult, error) {
	var r DownloadResult
	files, err := c.Manifest(ctx)
	if err != nil {
		return r, err
	}
	local, _, err := localContent(dest)
	if err != nil {
		return r, err
	}
	keep := map[string]bool{}
	for _, f := range files {
		if !ContentPath(f.Path) {
			return r, fmt.Errorf("content: the server listed a path it shouldn't: %q", f.Path)
		}
		keep[f.Path] = true
	}
	r.Total = len(files)
	for i, f := range files {
		if local[f.Path] == f.SHA256 {
			r.Unchanged++
		} else {
			data, err := c.GetContent(ctx, f.Path, f.SHA256)
			if err != nil {
				return r, err
			}
			if err := writeWhole(filepath.Join(dest, filepath.FromSlash(f.Path)), data); err != nil {
				return r, err
			}
			r.Downloaded++
			r.Bytes += int64(len(data))
		}
		if progress != nil {
			progress(i+1, len(files))
		}
	}
	for rel := range local {
		if !keep[rel] {
			if err := os.Remove(filepath.Join(dest, filepath.FromSlash(rel))); err != nil {
				return r, err
			}
			r.Removed++
		}
	}
	return r, nil
}

// writeWhole writes data beside path, then renames it into place.
func writeWhole(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // gone after the rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close() //nolint:errcheck,gosec // the write error is the one to report
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}
