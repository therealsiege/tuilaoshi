// Command contactsheet lays pictures out in a grid on one JPEG, so a batch
// of paintings can be audited at a glance:
//
//	contactsheet -out sheet.jpg -cols 5 -cell 380 -label scene/*.png
//	contactsheet -out pairs.jpg -pairs scene/*.png   each NAME.before.png beside NAME.png
//
// Each picture is scaled to -cell pixels wide, its height kept to its own
// shape; -label writes its file name under it. Drafts (*.before.png,
// *.tryN.png, *.flared.png) are left out unless -drafts. -pairs shows each
// finished picture beside its NAME.before.png, captioned with the name;
// -cols then counts pairs. -page N puts at most N cells on a sheet
// and writes OUT-1.jpg, OUT-2.jpg and so on when there are more.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // the paintings are PNG
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// cjkFonts are macOS fonts with Chinese, tried in order for labels, since
// names like 孙悟空 are common; the Go font (no Chinese) is the fallback.
var cjkFonts = []string{
	"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
	"/System/Library/Fonts/Hiragino Sans GB.ttc",
	"/System/Library/Fonts/STHeiti Medium.ttc",
}

// draft matches the names of pictures that are not finished: originals,
// discarded tries and old versions.
var draft = regexp.MustCompile(`\.(before|try[0-9]+|flared)\.png$`)

const (
	gap     = 8  // pixels between cells and round the edge
	labelPx = 20 // label text size
)

var (
	background = color.RGBA{0x22, 0x22, 0x22, 0xff}
	ink        = color.RGBA{0xee, 0xee, 0xee, 0xff}
	empty      = color.RGBA{0x44, 0x44, 0x44, 0xff}
)

// cell is one place on the sheet: one picture, or a pair side by side,
// and the caption under it.
type cell struct {
	pics    []string // paths; "" leaves a blank where a picture is missing
	caption string
}

func main() {
	out := flag.String("out", "", "the JPEG to write (required)")
	cols := flag.Int("cols", 5, "cells per row")
	cellPx := flag.Int("cell", 380, "width of each picture in pixels")
	label := flag.Bool("label", false, "write each file's name under it")
	pairs := flag.Bool("pairs", false, "show each NAME.before.png beside NAME.png, captioned with NAME")
	drafts := flag.Bool("drafts", false, "keep drafts (*.before.png, *.tryN.png, *.flared.png) given as files; -pairs never shows them alone")
	page := flag.Int("page", 0, "at most this many cells on one sheet (0: all on one)")
	fontFile := flag.String("font", "", "TTF/TTC font for labels (default: a macOS font with Chinese, else Go's)")
	quality := flag.Int("quality", 85, "JPEG quality")
	flag.Parse()
	if *out == "" || flag.NArg() == 0 || *cols < 1 || *cellPx < 16 {
		fmt.Fprintln(os.Stderr, "usage: contactsheet -out FILE.jpg [-cols N] [-cell PX] [-label] [-pairs] [-page N] files...")
		os.Exit(2)
	}
	files := flag.Args()
	if !*drafts || *pairs {
		files = finished(files)
	}
	cells := plain(files, *label)
	if *pairs {
		cells = paired(files)
	}
	if len(cells) == 0 {
		fail(fmt.Errorf("no pictures to lay out"))
	}
	face, err := loadFace(*fontFile)
	if err != nil {
		fail(err)
	}
	pages := split(cells, *page)
	for i, cs := range pages {
		img, err := layout(cs, *cols, *cellPx, face)
		if err != nil {
			fail(err)
		}
		path := pageName(*out, i, len(pages))
		if err := writeJPEG(path, img, *quality); err != nil {
			fail(err)
		}
		fmt.Printf("%s: %d cells, %dx%d\n", path, len(cs), img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "contactsheet:", err)
	os.Exit(1)
}

// plain is one cell per file, captioned with its name when label is set.
func plain(files []string, label bool) []cell {
	var cs []cell
	for _, f := range files {
		c := cell{pics: []string{f}}
		if label {
			c.caption = filepath.Base(f)
		}
		cs = append(cs, c)
	}
	return cs
}

// finished drops drafts from files, so a glob like scene/*.png shows only
// the pictures in use.
func finished(files []string) []string {
	var out []string
	for _, f := range files {
		if !draft.MatchString(f) {
			out = append(out, f)
		}
	}
	return out
}

// paired is one cell per finished picture: its NAME.before.png (blank when
// there is none) and then the picture, captioned with NAME.
func paired(files []string) []cell {
	var cs []cell
	for _, f := range files {
		if !strings.HasSuffix(f, ".png") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(f), ".png")
		before := strings.TrimSuffix(f, ".png") + ".before.png"
		caption := name
		if _, err := os.Stat(before); err != nil {
			before = ""
			caption += " (no before)"
		}
		cs = append(cs, cell{pics: []string{before, f}, caption: caption})
	}
	return cs
}

// split cuts cells into pages of at most n (n <= 0: one page).
func split(cells []cell, n int) [][]cell {
	if n <= 0 || len(cells) <= n {
		return [][]cell{cells}
	}
	var pages [][]cell
	for len(cells) > n {
		pages = append(pages, cells[:n])
		cells = cells[n:]
	}
	return append(pages, cells)
}

// pageName is out itself for a single page, else out with -1, -2 ... before
// its extension.
func pageName(out string, i, n int) string {
	if n == 1 {
		return out
	}
	ext := filepath.Ext(out)
	return fmt.Sprintf("%s-%d%s", strings.TrimSuffix(out, ext), i+1, ext)
}

func loadFace(path string) (font.Face, error) {
	candidates := cjkFonts
	if path != "" {
		candidates = []string{path}
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err != nil {
			if path != "" {
				return nil, err
			}
			continue
		}
		f, err := parseFont(data)
		if err != nil {
			if path != "" {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			continue
		}
		return opentype.NewFace(f, &opentype.FaceOptions{Size: labelPx, DPI: 72, Hinting: font.HintingFull})
	}
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{Size: labelPx, DPI: 72, Hinting: font.HintingFull})
}

// parseFont reads a TTF or OTF, or the first font of a TTC collection.
func parseFont(data []byte) (*opentype.Font, error) {
	if f, err := opentype.Parse(data); err == nil {
		return f, nil
	}
	c, err := opentype.ParseCollection(data)
	if err != nil {
		return nil, err
	}
	return c.Font(0)
}

func decode(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

// placed is one decoded cell scaled to the sheet: its pictures (nil for a
// blank), the size each is drawn at, and its caption.
type placed struct {
	imgs    []image.Image
	w, h    int // the whole cell's pictures, side by side
	caption string
}

// layout decodes and scales every picture and draws the grid: cols cells
// to a row, each picture cellPx wide, each row as tall as its tallest cell
// plus a caption line when any cell has one.
func layout(cells []cell, cols, cellPx int, face font.Face) (*image.RGBA, error) {
	var ps []placed
	for _, c := range cells {
		p := placed{caption: c.caption}
		h := 0
		for _, path := range c.pics {
			if path == "" {
				p.imgs = append(p.imgs, nil)
				continue
			}
			img, err := decode(path)
			if err != nil {
				return nil, err
			}
			b := img.Bounds()
			if ph := b.Dy() * cellPx / b.Dx(); ph > h {
				h = ph
			}
			p.imgs = append(p.imgs, img)
		}
		if h == 0 {
			h = cellPx
		}
		p.w, p.h = len(c.pics)*cellPx+(len(c.pics)-1)*gap/2, h
		ps = append(ps, p)
	}
	captionH := 0
	for _, p := range ps {
		if p.caption != "" {
			captionH = labelPx + gap
		}
	}
	cellW := ps[0].w
	for _, p := range ps {
		cellW = max(cellW, p.w)
	}
	ncols := min(cols, len(ps))
	var rowH []int
	for i, p := range ps {
		if i%cols == 0 {
			rowH = append(rowH, 0)
		}
		r := len(rowH) - 1
		rowH[r] = max(rowH[r], p.h+captionH)
	}
	width := gap + ncols*(cellW+gap)
	height := gap
	for _, h := range rowH {
		height += h + gap
	}
	sheet := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	y := gap
	for r, h := range rowH {
		for c := 0; c < cols && r*cols+c < len(ps); c++ {
			p := ps[r*cols+c]
			x := gap + c*(cellW+gap)
			drawCell(sheet, p, x, y, cellPx, face)
		}
		y += h + gap
	}
	return sheet, nil
}

func drawCell(sheet *image.RGBA, p placed, x, y, cellPx int, face font.Face) {
	px := x
	for _, img := range p.imgs {
		if img == nil {
			r := image.Rect(px, y, px+cellPx, y+p.h)
			draw.Draw(sheet, r, image.NewUniform(empty), image.Point{}, draw.Src)
		} else {
			b := img.Bounds()
			r := image.Rect(px, y, px+cellPx, y+b.Dy()*cellPx/b.Dx())
			draw.CatmullRom.Scale(sheet, r, img, b, draw.Src, nil)
		}
		px += cellPx + gap/2
	}
	if p.caption == "" {
		return
	}
	d := font.Drawer{Dst: sheet, Src: image.NewUniform(ink), Face: face}
	d.Dot = fixed.P(x, y+p.h+labelPx)
	// Clip the caption to the cell, a character at a time.
	text := p.caption
	for text != "" && d.MeasureString(text).Ceil() > p.w {
		_, size := utf8.DecodeLastRuneInString(text)
		text = text[:len(text)-size]
	}
	d.DrawString(text)
}

func writeJPEG(path string, img image.Image, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: quality}); err != nil {
		return errors.Join(err, f.Close())
	}
	return f.Close()
}
