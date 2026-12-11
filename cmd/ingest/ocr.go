package main

import (
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Scanned books have no text to read, so their pages are rendered as
// images (pdftoppm, ddjvu) and read with macOS Vision by a small Swift
// tool (ocr.swift), compiled once into the cache. What Vision reads is
// kept in the cache too, a page a file, so a book is read only once.

//go:embed ocr.swift
var ocrSource []byte

// ocrPage is one page as Vision read it.
type ocrPage struct {
	File       string   `json:"file,omitempty"`
	Unreadable bool     `json:"unreadable,omitempty"` // the scan of the page is damaged
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	Obs        []ocrObs `json:"obs"`
}

// ocrObs is one stretch of text Vision found, its box in fractions of
// the page with the origin top left.
type ocrObs struct {
	T string  `json:"t"`
	C float32 `json:"c"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// ocrTool compiles ocr.swift into the cache, once per version of it.
func ocrTool(cache string) (string, error) {
	sum := sha1.Sum(ocrSource)
	bin := filepath.Join(cache, "ocr-"+hex.EncodeToString(sum[:6]))
	if _, err := os.Stat(bin); err == nil {
		return bin, nil
	}
	if err := os.MkdirAll(cache, 0700); err != nil {
		return "", err
	}
	src := bin + ".swift"
	if err := os.WriteFile(src, ocrSource, 0600); err != nil {
		return "", err
	}
	if _, err := run("swiftc", "-O", "-o", bin, src); err != nil {
		return "", err
	}
	return bin, nil
}

// scanned is a scanned book: a PDF or DjVu file whose pages are read.
type scanned struct {
	path  string
	tool  string // the compiled ocr tool
	cache string
}

func (s scanned) pageCache(page int) string {
	sum := sha1.Sum([]byte(s.path))
	return filepath.Join(s.cache, "ocr", hex.EncodeToString(sum[:8]), fmt.Sprintf("p%03d.json", page))
}

// pages reads pages from..to (from 1) of the book, from the cache where
// it can, rendering and reading the rest in batches. tmp is scratch.
func (s scanned) pages(from, to int, tmp string) ([]ocrPage, error) {
	out := make([]ocrPage, 0, to-from+1)
	var todo []int
	for p := from; p <= to; p++ {
		if !s.cached(p) {
			todo = append(todo, p)
		}
	}
	for start := 0; start < len(todo); start += 20 {
		if err := s.readBatch(todo[start:min(start+20, len(todo))], tmp); err != nil {
			return nil, err
		}
	}
	for p := from; p <= to; p++ {
		data, err := os.ReadFile(s.pageCache(p))
		if err != nil {
			return nil, err
		}
		var page ocrPage
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("page %d: %w", p, err)
		}
		out = append(out, page)
	}
	return out, nil
}

// readBatch renders pages as images, reads them, caches what was read and
// deletes the images. A page the book can't render (a damaged scan) is
// cached as unreadable, with nothing on it.
func (s scanned) readBatch(pages []int, tmp string) error {
	dir, err := os.MkdirTemp(tmp, "pages-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // scratch
	var images []string
	var rendered []int
	for _, p := range pages {
		img, err := s.render(p, dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ingest: page %d can't be rendered, left out: %v\n", p, err)
			if err := s.cachePage(p, ocrPage{Unreadable: true}); err != nil {
				return err
			}
			continue
		}
		images = append(images, img)
		rendered = append(rendered, p)
	}
	if len(images) == 0 {
		return nil
	}
	data, err := run(s.tool, images...)
	if err != nil {
		return err
	}
	var read []ocrPage
	if err := json.Unmarshal(data, &read); err != nil {
		return err
	}
	if len(read) != len(rendered) {
		return fmt.Errorf("ocr read %d pages of %d", len(read), len(rendered))
	}
	for i, p := range rendered {
		read[i].File = ""
		if err := s.cachePage(p, read[i]); err != nil {
			return err
		}
	}
	return nil
}

// cached reports whether page p was read and kept whole; a file cut off
// mid-write by an older version is read again.
func (s scanned) cached(p int) bool {
	data, err := os.ReadFile(s.pageCache(p))
	var page ocrPage
	return err == nil && json.Unmarshal(data, &page) == nil
}

func (s scanned) cachePage(p int, page ocrPage) error {
	b, err := json.Marshal(page)
	if err != nil {
		return err
	}
	return writeCache(s.pageCache(p), b)
}

// writeCache writes a cache file whole or not at all: to a file beside it,
// renamed over it once written, so ctrl-c can't leave half of one.
func writeCache(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // gone once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close() //nolint:errcheck,gosec // the write's error is the one to report
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// render writes one page as an image at 300 dpi.
func (s scanned) render(page int, dir string) (string, error) {
	n := strconv.Itoa(page)
	if strings.EqualFold(filepath.Ext(s.path), ".djvu") {
		img := filepath.Join(dir, "p"+n+".tiff")
		_, err := run("ddjvu", "-format=tiff", "-page="+n, s.path, img)
		return img, err
	}
	base := filepath.Join(dir, "p"+n)
	_, err := run("pdftoppm", "-r", "300", "-gray", "-png", "-singlefile", "-f", n, "-l", n, s.path, base)
	return base + ".png", err
}

// count is how many pages the book has, kept in the cache with its pages
// so a book read before needn't be downloaded to be read again.
func (s scanned) count() (int, error) {
	c := filepath.Join(filepath.Dir(s.pageCache(1)), "count")
	if data, err := os.ReadFile(c); err == nil {
		if n, err := strconv.Atoi(trim(string(data))); err == nil {
			return n, nil
		}
	}
	n, err := pageCount(s.path)
	if err != nil {
		return 0, err
	}
	return n, writeCache(c, []byte(strconv.Itoa(n)))
}

// pageCount asks the book how many pages it has.
func pageCount(path string) (int, error) {
	if strings.EqualFold(filepath.Ext(path), ".djvu") {
		out, err := run("djvused", "-e", "n", path)
		if err != nil {
			return 0, err
		}
		return strconv.Atoi(trim(string(out)))
	}
	out, err := run("pdfinfo", path)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "Pages:"); ok {
			return strconv.Atoi(trim(v))
		}
	}
	return 0, fmt.Errorf("pdfinfo: no page count for %s", filepath.Base(path))
}

// textLine is one line of a page, put together from what Vision found
// side by side: its pieces joined by tabs where the gap between them is
// wide (as the columns of a table are), by nothing where it is narrow.
type textLine struct {
	Text    string
	Conf    float32 // the lowest confidence of its pieces
	X, Y, H float64 // where it starts, its top, its height
}

// pageLines puts a page's pieces into lines, top to bottom: pieces whose
// boxes overlap most of their height sit on the same line.
func pageLines(p ocrPage) []textLine {
	obs := append([]ocrObs(nil), p.Obs...)
	sort.Slice(obs, func(i, j int) bool { return obs[i].Y+obs[i].H/2 < obs[j].Y+obs[j].H/2 })
	var rows [][]ocrObs
	for _, o := range obs {
		if trim(o.T) == "" {
			continue
		}
		placed := false
		if n := len(rows); n > 0 {
			last := rows[n-1]
			top, bottom := last[0].Y, last[0].Y+last[0].H
			for _, r := range last[1:] {
				top, bottom = min(top, r.Y), max(bottom, r.Y+r.H)
			}
			overlap := min(bottom, o.Y+o.H) - max(top, o.Y)
			if overlap > 0.5*min(o.H, bottom-top) {
				rows[n-1] = append(rows[n-1], o)
				placed = true
			}
		}
		if !placed {
			rows = append(rows, []ocrObs{o})
		}
	}
	lines := make([]textLine, 0, len(rows))
	for _, r := range rows {
		sort.Slice(r, func(i, j int) bool { return r[i].X < r[j].X })
		l := textLine{Conf: 1, X: r[0].X, Y: r[0].Y, H: r[0].H}
		var b strings.Builder
		for i, o := range r {
			if i > 0 {
				gap := o.X - (r[i-1].X + r[i-1].W)
				switch {
				case gap > 1.5*o.H:
					b.WriteByte('\t')
				case latinOf(o.T) > 0 && latinOf(r[i-1].T) > 0:
					b.WriteByte(' ')
				}
			}
			b.WriteString(trim(o.T))
			l.Conf = min(l.Conf, o.C)
			l.Y, l.H = min(l.Y, o.Y), max(l.H, o.H)
		}
		l.Text = b.String()
		lines = append(lines, l)
	}
	return lines
}
