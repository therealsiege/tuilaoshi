package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// writePNG writes a w×h picture of one colour to dir/name.
func writePNG(t *testing.T, dir, name string, w, h int, c color.Color) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func goFace(t *testing.T) font.Face {
	t.Helper()
	f, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: labelPx, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	return face
}

func TestLayoutGrid(t *testing.T) {
	dir := t.TempDir()
	red := color.RGBA{0xff, 0, 0, 0xff}
	var files []string
	for _, n := range []string{"a.png", "b.png", "c.png"} {
		files = append(files, writePNG(t, dir, n, 160, 90, red)) // 16:9
	}
	img, err := layout(plain(files, true), 2, 100, goFace(t))
	if err != nil {
		t.Fatal(err)
	}
	// Two columns of 100 px cells; two rows, each 56 px of picture
	// (90*100/160) plus a caption line.
	wantW := gap + 2*(100+gap)
	wantH := gap + 2*(56+labelPx+gap+gap)
	if b := img.Bounds(); b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("sheet is %dx%d, want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	// The middle of the first picture is red, the gap is background.
	if r, _, _, _ := img.At(gap+50, gap+28).RGBA(); r>>8 != 0xff {
		t.Errorf("first picture not drawn: %v", img.At(gap+50, gap+28))
	}
	if got := img.RGBAAt(gap/2, gap/2); got != background {
		t.Errorf("edge is %v, want background", got)
	}
	// The second row's second cell is empty: only three pictures.
	y := gap + 56 + labelPx + gap + gap + 28
	if got := img.RGBAAt(gap+100+gap+50, y); got != background {
		t.Errorf("missing fourth cell drawn: %v", got)
	}
}

func TestPairsFindBefores(t *testing.T) {
	dir := t.TempDir()
	blue := color.RGBA{0, 0, 0xff, 0xff}
	green := color.RGBA{0, 0xff, 0, 0xff}
	writePNG(t, dir, "hit.before.png", 200, 100, blue)
	hit := writePNG(t, dir, "hit.png", 200, 100, green)
	alone := writePNG(t, dir, "alone.png", 200, 100, green)
	try := writePNG(t, dir, "hit.try2.png", 200, 100, green)

	cs := paired(finished([]string{filepath.Join(dir, "hit.before.png"), hit, try, alone}))
	if len(cs) != 2 {
		t.Fatalf("got %d pairs, want 2 (drafts skipped): %+v", len(cs), cs)
	}
	if cs[0].caption != "hit" || cs[0].pics[0] != filepath.Join(dir, "hit.before.png") {
		t.Errorf("first pair = %+v", cs[0])
	}
	if cs[1].caption != "alone (no before)" || cs[1].pics[0] != "" {
		t.Errorf("second pair = %+v", cs[1])
	}

	img, err := layout(cs, 1, 100, goFace(t))
	if err != nil {
		t.Fatal(err)
	}
	// Before on the left (blue), after on the right (green), 50 px tall.
	if got := img.RGBAAt(gap+50, gap+25); got != blue {
		t.Errorf("before is %v, want blue", got)
	}
	if got := img.RGBAAt(gap+100+gap/2+50, gap+25); got != green {
		t.Errorf("after is %v, want green", got)
	}
	// The missing before is a blank, not background.
	y := gap + 50 + labelPx + gap + gap + 25
	if got := img.RGBAAt(gap+50, y); got != empty {
		t.Errorf("missing before is %v, want the blank colour", got)
	}
}

func TestPages(t *testing.T) {
	cs := make([]cell, 12)
	pages := split(cs, 5)
	if len(pages) != 3 || len(pages[0]) != 5 || len(pages[2]) != 2 {
		t.Fatalf("split 12 by 5 = %d pages", len(pages))
	}
	if got := pageName("/x/sheet.jpg", 1, 3); got != "/x/sheet-2.jpg" {
		t.Errorf("pageName = %q", got)
	}
	if got := pageName("/x/sheet.jpg", 0, 1); got != "/x/sheet.jpg" {
		t.Errorf("single pageName = %q", got)
	}
	if len(split(cs, 0)) != 1 {
		t.Error("page 0 should be one sheet")
	}
}

func TestWriteJPEG(t *testing.T) {
	dir := t.TempDir()
	f := writePNG(t, dir, "孙悟空.png", 64, 64, color.White)
	img, err := layout(plain([]string{f}, true), 5, 32, goFace(t))
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "sheet.jpg")
	if err := writeJPEG(out, img, 80); err != nil {
		t.Fatal(err)
	}
	r, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close() //nolint:errcheck // read-only
	if _, format, err := image.Decode(r); err != nil || format != "jpeg" {
		t.Fatalf("decode = %q, %v", format, err)
	}
}
