package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
)

const regionNote = "The first attached picture is a close-up of one part of a larger picture, and it will be pasted back into that picture, so keep everything near its edges exactly as it is, and keep the scale: do not zoom in or out."

// parseRegion reads x,y,w,h in pixels of the full picture.
func parseRegion(s string) (image.Rectangle, error) {
	var x, y, w, h int
	if _, err := fmt.Sscanf(s, "%d,%d,%d,%d", &x, &y, &w, &h); err != nil || w <= 0 || h <= 0 || x < 0 || y < 0 {
		return image.Rectangle{}, fmt.Errorf("-region wants x,y,w,h in pixels, not %q", s)
	}
	return image.Rect(x, y, x+w, y+h), nil
}

// nearestRatio is the aspect ratio Gemini paints nearest w:h, with its
// two terms.
func nearestRatio(w, h int) (name string, rw, rh float64) {
	want, bestDiff := float64(w)/float64(h), math.Inf(1)
	for _, r := range ratios {
		var a, b float64
		if _, err := fmt.Sscanf(r, "%g:%g", &a, &b); err != nil {
			continue
		}
		if d := math.Abs(math.Log(want * b / a)); d < bestDiff {
			name, rw, rh, bestDiff = r, a, b, d
		}
	}
	return name, rw, rh
}

// fitRegion grows a region about its centre to the nearest ratio Gemini
// paints, so the edited crop comes back undistorted, and keeps it inside
// the picture.
func fitRegion(r, bounds image.Rectangle) (image.Rectangle, string, error) {
	r = r.Intersect(bounds)
	if r.Empty() {
		return r, "", fmt.Errorf("-region is outside the %dx%d picture", bounds.Dx(), bounds.Dy())
	}
	name, rw, rh := nearestRatio(r.Dx(), r.Dy())
	w, h := r.Dx(), r.Dy()
	if float64(w)*rh < float64(h)*rw {
		w = int(math.Ceil(float64(h) * rw / rh))
	} else {
		h = int(math.Ceil(float64(w) * rh / rw))
	}
	w, h = min(w, bounds.Dx()), min(h, bounds.Dy())
	c := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	x := max(bounds.Min.X, min(c.X-w/2, bounds.Max.X-w))
	y := max(bounds.Min.Y, min(c.Y-h/2, bounds.Max.Y-h))
	return image.Rect(x, y, x+w, y+h), name, nil
}

// resize scales a picture to exactly w×h, averaging each source block (or
// repeating pixels, when it grows).
func resize(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
		y1 = max(y1, y0+1)
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			x1 = max(x1, x0+1)
			var r, g, bl, a, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r, g, bl, a, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), a+uint64(ca), n+1
				}
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = uint8(r/n>>8), uint8(g/n>>8), uint8(bl/n>>8), uint8(a/n>>8)
		}
	}
	return dst
}

// crop cuts a region out of a picture as a PNG.
func crop(src image.Image, r image.Rectangle) ([]byte, error) {
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), src, r.Min, draw.Src)
	var buf bytes.Buffer
	err := png.Encode(&buf, dst)
	return buf.Bytes(), err
}

// pasteBack scales an edited crop to its region and pastes it into the
// picture, which is written as a JPEG, as Gemini's own pictures are.
func pasteBack(src image.Image, edited []byte, r image.Rectangle) ([]byte, error) {
	e, _, err := image.Decode(bytes.NewReader(edited))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	draw.Draw(dst, r, resize(e, r.Dx(), r.Dy()), image.Point{}, draw.Src)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 95})
	return buf.Bytes(), err
}
