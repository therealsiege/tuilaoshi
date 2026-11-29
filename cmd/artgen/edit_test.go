package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// picture is a w×h picture of one colour, as PNG or (like Gemini's) JPEG.
func picture(t *testing.T, w, h int, c color.RGBA, asJPEG bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var buf bytes.Buffer
	var err error
	if asJPEG {
		err = jpeg.Encode(&buf, img, nil)
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type gotRequest struct {
	Contents []struct {
		Parts []part `json:"parts"`
	} `json:"contents"`
	GenerationConfig struct {
		ImageConfig struct {
			AspectRatio string `json:"aspectRatio"`
		} `json:"imageConfig"`
	} `json:"generationConfig"`
}

// fakeGemini answers every request with reply and records the requests.
func fakeGemini(t *testing.T, reply []byte, got *[]gotRequest) painter {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "k" || !strings.HasSuffix(r.URL.Path, "/models/m:generateContent") {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var g gotRequest
		if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
			t.Error(err)
		}
		*got = append(*got, g)
		if _, err := w.Write([]byte(`{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"image/jpeg","data":"` +
			base64.StdEncoding.EncodeToString(reply) + `"}}]}}]}`)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	pt := newPainter("k", "m", "2K")
	pt.base = srv.URL
	return pt
}

func decoded(t *testing.T, p part) []byte {
	t.Helper()
	if p.InlineData == nil {
		t.Fatalf("part %+v is not a picture", p)
	}
	b, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// An edit sends the picture first, then the named character's model sheet,
// with the fix and their design; it keeps the original as NAME.before.png
// through a second edit, and logs each fix.
func TestEditRepaintsOnlyTheFixAndKeepsTheOriginal(t *testing.T) {
	p := testComposer(t)
	out := t.TempDir()
	scene := filepath.Join(out, p.direction, "scene", "bajie-hit.png")
	original := picture(t, 32, 18, color.RGBA{200, 0, 0, 255}, true)
	write(t, scene, original)
	sheet := picture(t, 32, 18, color.RGBA{0, 0, 200, 255}, false)
	write(t, filepath.Join(out, p.direction, "sheet", "猪八戒.png"), sheet)
	write(t, filepath.Join(out, "refs", "猪八戒.png"), picture(t, 8, 8, color.RGBA{0, 200, 0, 255}, false))

	first := picture(t, 32, 18, color.RGBA{1, 1, 1, 255}, true)
	var got []gotRequest
	pt := fakeGemini(t, first, &got)
	f := fix{Kind: "scene", Name: "bajie-hit", Text: "Change only the rake head to nine teeth.", With: []string{"猪八戒"}}
	if err := p.edit(pt, f, out); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("%d requests, want 1", len(got))
	}
	parts := got[0].Contents[0].Parts
	if len(parts) != 3 {
		t.Fatalf("%d parts, want the prompt, the picture and the sheet", len(parts))
	}
	prompt := parts[0].Text
	for _, must := range []string{"Edit the first attached picture", f.Text, "exactly nine long", "Zhu Bajie", strings.TrimSpace(p.b.Never)} {
		if !strings.Contains(prompt, must) {
			t.Errorf("prompt is missing %q:\n%s", must, prompt)
		}
	}
	if !bytes.Equal(decoded(t, parts[1]), original) || parts[1].InlineData.MimeType != "image/jpeg" {
		t.Errorf("the picture to edit should go first, as the JPEG it is (%s)", parts[1].InlineData.MimeType)
	}
	if !bytes.Equal(decoded(t, parts[2]), sheet) {
		t.Error("the model sheet, not the ref, should follow the picture")
	}
	if r := got[0].GenerationConfig.ImageConfig.AspectRatio; r != "16:9" {
		t.Errorf("aspect ratio %s, want the picture's own 16:9", r)
	}
	if b := read(t, scene); !bytes.Equal(b, first) {
		t.Error("the edit should replace the picture")
	}

	second := picture(t, 32, 18, color.RGBA{2, 2, 2, 255}, true)
	got = nil
	pt = fakeGemini(t, second, &got)
	if err := p.edit(pt, f, out); err != nil {
		t.Fatal(err)
	}
	if b := read(t, strings.TrimSuffix(scene, ".png")+".before.png"); !bytes.Equal(b, original) {
		t.Error("NAME.before.png should still be the original after a second edit")
	}
	if b := read(t, scene); !bytes.Equal(b, second) {
		t.Error("the second edit should replace the first")
	}
	if b := read(t, strings.TrimSuffix(scene, ".png")+".fixes.txt"); strings.Count(string(b), f.Text) != 2 {
		t.Errorf("both fixes should be logged:\n%s", b)
	}
}

// A ref is edited in OUT/refs, kept under the name -before gives, and is
// not attached to its own edit; with no -with, the ref's own character is
// described.
func TestEditARef(t *testing.T) {
	p := testComposer(t)
	out := t.TempDir()
	ref := filepath.Join(out, "refs", "沙悟净.png")
	original := picture(t, 20, 20, color.RGBA{9, 9, 9, 255}, true)
	write(t, ref, original)
	var got []gotRequest
	pt := fakeGemini(t, picture(t, 20, 20, color.RGBA{8, 8, 8, 255}, true), &got)
	if err := p.edit(pt, fix{Kind: "ref", Name: "沙悟净", Text: "Make the staff straight.", Before: "flared"}, out); err != nil {
		t.Fatal(err)
	}
	parts := got[0].Contents[0].Parts
	if len(parts) != 2 || !strings.Contains(parts[0].Text, "perfectly straight staff") {
		t.Errorf("want the prompt with Sandy's design and only the ref itself, got %d parts", len(parts))
	}
	if got[0].GenerationConfig.ImageConfig.AspectRatio != "1:1" {
		t.Errorf("a square ref should be edited 1:1")
	}
	if b := read(t, filepath.Join(out, "refs", "沙悟净.flared.png")); !bytes.Equal(b, original) {
		t.Error("the old ref should be kept as 沙悟净.flared.png")
	}
}

func TestEditRefusesBadInput(t *testing.T) {
	p := testComposer(t)
	out := t.TempDir()
	var got []gotRequest
	pt := fakeGemini(t, nil, &got)
	for _, f := range []fix{
		{Kind: "scene", Name: "bajie-hit", Text: "x"},                           // no picture to edit
		{Kind: "nope", Name: "bajie-hit", Text: "x"},                            // no such kind
		{Kind: "scene", Name: "../x", Text: "x"},                                // not a file name
		{Kind: "scene", Name: "bajie-hit", Text: "x", With: []string{"nobody"}}, // no sheet
	} {
		if err := p.edit(pt, f, out); err == nil {
			t.Errorf("%+v: want an error", f)
		}
	}
	if len(got) != 0 {
		t.Errorf("nothing should be sent, sent %d", len(got))
	}
}

func TestRatioOfIsTheNearestPaintable(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want string
	}{{2752, 1536, "16:9"}, {2048, 2048, "1:1"}, {1536, 2752, "9:16"}, {2100, 900, "21:9"}} {
		got, err := ratioOf(picture(t, c.w, c.h, color.RGBA{}, false))
		if err != nil || got != c.want {
			t.Errorf("%dx%d: %s, %v; want %s", c.w, c.h, got, err, c.want)
		}
	}
}

// A region edit sends only that part, grown to a paintable ratio, and
// pastes the answer back over it, leaving the rest of the picture alone.
func TestEditARegionPastesBackOnlyThatPart(t *testing.T) {
	p := testComposer(t)
	out := t.TempDir()
	scene := filepath.Join(out, p.direction, "scene", "bajie-hit.png")
	write(t, scene, picture(t, 320, 180, color.RGBA{200, 0, 0, 255}, false))
	var got []gotRequest
	pt := fakeGemini(t, picture(t, 64, 64, color.RGBA{0, 0, 250, 255}, false), &got)
	r, err := parseRegion("100,50,40,38")
	if err != nil {
		t.Fatal(err)
	}
	f := fix{Kind: "scene", Name: "bajie-hit", Text: "Nine teeth.", With: []string{"猪八戒"}, Region: &r}
	if err := p.edit(pt, f, out); err != nil {
		t.Fatal(err)
	}
	if ar := got[0].GenerationConfig.ImageConfig.AspectRatio; ar != "1:1" {
		t.Errorf("a near-square region should be sent 1:1, got %s", ar)
	}
	parts := got[0].Contents[0].Parts
	if !strings.Contains(parts[0].Text, "close-up of one part") {
		t.Error("the prompt should say the picture is a close-up")
	}
	sent, _, err := image.DecodeConfig(bytes.NewReader(decoded(t, parts[1])))
	if err != nil || sent.Width != 40 || sent.Height != 40 {
		t.Errorf("sent a %dx%d crop (%v), want 40x40", sent.Width, sent.Height, err)
	}
	img, _, err := image.Decode(bytes.NewReader(read(t, scene)))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 320 || b.Dy() != 180 {
		t.Fatalf("the picture should keep its size, got %v", b)
	}
	blue := func(x, y int) bool { _, _, b, _ := img.At(x, y).RGBA(); return b > 0xc000 }
	if !blue(120, 69) || blue(50, 20) || blue(300, 170) {
		t.Error("only the region should be replaced")
	}
	if _, err := parseRegion("1,2,3"); err == nil {
		t.Error("a region needs four numbers")
	}
}

func TestFitRegionStaysInsideAtAPaintableRatio(t *testing.T) {
	bounds := image.Rect(0, 0, 2752, 1536)
	for _, r := range []image.Rectangle{image.Rect(0, 0, 300, 160), image.Rect(2600, 1400, 2752, 1536), image.Rect(1000, 500, 1010, 900)} {
		got, ratio, err := fitRegion(r, bounds)
		if err != nil || !got.In(bounds) || !r.Intersect(bounds).In(got) {
			t.Errorf("%v: %v %s %v", r, got, ratio, err)
		}
		if name, _, _ := nearestRatio(got.Dx(), got.Dy()); name != ratio {
			t.Errorf("%v: grown to %v, which is not %s", r, got, ratio)
		}
	}
	if _, _, err := fitRegion(image.Rect(3000, 3000, 3100, 3100), bounds); err == nil {
		t.Error("a region outside the picture should be an error")
	}
}
