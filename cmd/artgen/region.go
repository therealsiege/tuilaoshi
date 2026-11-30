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

// pasteBack scales an edited crop to its region and blends it into the
// picture (see blend), which is written as a JPEG, as Gemini's own pictures
// are.
func pasteBack(src image.Image, edited []byte, r image.Rectangle, feather int) ([]byte, error) {
	e, _, err := image.Decode(bytes.NewReader(edited))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	blend(dst, resize(e, r.Dx(), r.Dy()), r, feather)
	return encodeJPEG(dst)
}

func encodeJPEG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95})
	return buf.Bytes(), err
}

// maxShift is the most, in levels of 255, that blend shifts a pasted
// picture's colours to meet the picture around it.
const maxShift = 24

// blend lays over (r-sized, at the origin, with its own alpha) onto dst at
// r. It first shifts over's colours by the mean difference along its rim
// (at most maxShift levels), so a paste painted a shade lighter or warmer
// does not show as a box; then it fades over in across the last feather
// pixels inside each edge of r that is not the picture's own edge, so no
// seam shows. Nothing outside r changes.
func blend(dst *image.RGBA, over *image.RGBA, r image.Rectangle, feather int) {
	b := dst.Bounds()
	f := min(feather, r.Dx()/4, r.Dy()/4)
	// weight is how much of over shows at (x, y) in r's own coordinates.
	weight := func(x, y int) float64 {
		w := float64(over.Pix[over.PixOffset(x, y)+3]) / 255
		if f <= 0 {
			return w
		}
		d := f
		if r.Min.X > b.Min.X {
			d = min(d, x)
		}
		if r.Max.X < b.Max.X {
			d = min(d, r.Dx()-1-x)
		}
		if r.Min.Y > b.Min.Y {
			d = min(d, y)
		}
		if r.Max.Y < b.Max.Y {
			d = min(d, r.Dy()-1-y)
		}
		t := (float64(d) + 0.5) / float64(f)
		t = min(t, 1)
		return w * t * t * (3 - 2*t) // smoothstep
	}
	var sum [3]float64
	var n float64
	if f > 0 {
		for y := 0; y < r.Dy(); y++ {
			for x := 0; x < r.Dx(); x++ {
				if w := weight(x, y); w > 0 && w < 1 {
					o, d := over.PixOffset(x, y), dst.PixOffset(r.Min.X+x, r.Min.Y+y)
					for c := 0; c < 3; c++ {
						sum[c] += float64(dst.Pix[d+c]) - float64(over.Pix[o+c])
					}
					n++
				}
			}
		}
	}
	var shift [3]float64
	for c := range shift {
		if n > 0 {
			shift[c] = max(-maxShift, min(maxShift, sum[c]/n))
		}
	}
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			w := weight(x, y)
			if w <= 0 {
				continue
			}
			o, d := over.PixOffset(x, y), dst.PixOffset(r.Min.X+x, r.Min.Y+y)
			for c := 0; c < 3; c++ {
				v := max(0, min(255, float64(over.Pix[o+c])+shift[c]))
				dst.Pix[d+c] = uint8(float64(dst.Pix[d+c])*(1-w) + v*w + 0.5)
			}
		}
	}
}
