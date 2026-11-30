package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"
)

func decode(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func blue(img image.Image, x, y int) uint32 { _, _, b, _ := img.At(x, y).RGBA(); return b >> 8 }

// A region edit fades in across its edges, so the old picture shows
// through at the rim and the edit fully in the middle: no hard seam.
func TestRegionEditFadesInAtItsEdges(t *testing.T) {
	full := decode(t, picture(t, 400, 200, color.RGBA{0, 0, 0, 255}, false))
	out, err := pasteBack(full, picture(t, 100, 100, color.RGBA{0, 0, 255, 255}, false), image.Rect(100, 50, 200, 150), 20)
	if err != nil {
		t.Fatal(err)
	}
	img := decode(t, out)
	edge, inner, middle := blue(img, 100, 100), blue(img, 110, 100), blue(img, 150, 100)
	if edge >= inner || inner >= middle || edge > 60 || middle < 200 {
		t.Errorf("blue at the edge, 10px in and the middle: %d, %d, %d; want a ramp up to full", edge, inner, middle)
	}
	if blue(img, 99, 100) > 20 || blue(img, 250, 100) > 20 {
		t.Error("nothing outside the region should change")
	}
}

// An edit painted a shade off is shifted to meet the picture round it.
func TestRegionEditMatchesColourAtItsRim(t *testing.T) {
	full := decode(t, picture(t, 400, 200, color.RGBA{100, 100, 100, 255}, false))
	out, err := pasteBack(full, picture(t, 100, 100, color.RGBA{110, 110, 110, 255}, false), image.Rect(100, 50, 200, 150), 20)
	if err != nil {
		t.Fatal(err)
	}
	if b := blue(decode(t, out), 150, 100); b < 98 || b > 103 {
		t.Errorf("a uniform 10-level shift should be taken out, got %d in the middle", b)
	}
}

// A part on a plain background is keyed out and laid at its corners,
// turned and scaled; the background never covers the picture.
func TestPasteAPartAtItsCorners(t *testing.T) {
	part := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			c := color.RGBA{220, 210, 190, 255} // plain beige
			if y >= 5 && y < 15 && x >= 5 && x < 35 {
				c = color.RGBA{0, 0, 250, 255}
			}
			part.SetRGBA(x, y, c)
		}
	}
	old := picture(t, 300, 200, color.RGBA{0, 0, 0, 255}, false)
	// Turned a quarter: the part's top runs down the picture.
	at, err := parseCorners("200,50,200,130,160,50")
	if err != nil {
		t.Fatal(err)
	}
	out, err := paste(old, encodePNG(t, part), nil, &at, 40)
	if err != nil {
		t.Fatal(err)
	}
	img := decode(t, out)
	if blue(img, 180, 90) < 200 {
		t.Error("the part's middle should land between its corners")
	}
	if r, _, _, _ := img.At(195, 52).RGBA(); r>>8 > 40 {
		t.Error("the part's plain background should be keyed out")
	}
	if blue(img, 100, 90) > 20 {
		t.Error("nothing outside the part should change")
	}
	if _, err := parseCorners("1,2,3,4,5"); err == nil {
		t.Error("corners need six numbers")
	}
	if _, err := parseCorners("0,0,10,10,20,20"); err == nil {
		t.Error("corners in a line flatten the part")
	}
	r := image.Rect(0, 0, 10, 10)
	if _, err := paste(old, encodePNG(t, part), &r, nil, 0); err == nil {
		t.Error("a region paste needs a picture the same size")
	}
}

// -paste blends in locally without calling the painter, and keeps the
// original; -part attaches the approved part right after the picture,
// and no model sheets unless -with names them.
func TestEditPastesLocallyAndAttachesAPart(t *testing.T) {
	p := testComposer(t)
	out := t.TempDir()
	scene := filepath.Join(out, p.direction, "scene", "bajie-hit.png")
	orig := picture(t, 320, 180, color.RGBA{200, 0, 0, 255}, false)
	write(t, scene, orig)
	write(t, filepath.Join(out, p.direction, "sheet", "猪八戒.png"), picture(t, 64, 64, color.RGBA{0, 200, 0, 255}, false))
	var got []gotRequest
	pt := fakeGemini(t, picture(t, 320, 180, color.RGBA{0, 0, 250, 255}, false), &got)

	r := image.Rect(10, 10, 110, 110)
	f := fix{Kind: "scene", Name: "bajie-hit", Text: "Blend back.", Region: &r, Feather: 10, Paste: picture(t, 320, 180, color.RGBA{0, 0, 250, 255}, false)}
	if err := p.edit(pt, f, out); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Error("a paste should not call the painter")
	}
	img := decode(t, read(t, scene))
	if blue(img, 60, 60) < 200 || blue(img, 200, 150) > 20 {
		t.Error("only the region should be pasted")
	}
	if !bytes.Equal(read(t, filepath.Join(out, p.direction, "scene", "bajie-hit.before.png")), orig) {
		t.Error("the original should be kept")
	}

	part := picture(t, 30, 10, color.RGBA{50, 50, 50, 255}, false)
	f = fix{Kind: "scene", Name: "bajie-hit", Text: "Put in the rake head.", Part: part}
	if err := p.edit(pt, f, out); err != nil {
		t.Fatal(err)
	}
	parts := got[0].Contents[0].Parts
	if len(parts) != 3 || !bytes.Equal(decoded(t, parts[2]), part) {
		t.Fatalf("want the prompt, the picture and the part only, got %d parts", len(parts))
	}
	if !strings.Contains(parts[0].Text, "exact part to put in") {
		t.Error("the prompt should say what the part is for")
	}
}
