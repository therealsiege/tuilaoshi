package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"math"
)

// partNote says what an attached part is for: the one approved piece (a
// rake head painted and counted once) that the edit puts in the picture.
const partNote = "The second attached picture is the exact part to put in, already approved: copy it exactly, with the same shape and the same count of every repeated piece (count them, and keep the count), and match only the picture's angle, size, perspective and light. Put in only that one part, once."

// corners are where a pasted part's top-left, top-right and bottom-left
// corners land in the picture; the bottom-right follows, so the part can
// be moved, scaled, turned and slanted to sit at the picture's angle.
type corners [3][2]float64

// parseCorners reads x1,y1,x2,y2,x3,y3 in pixels of the full picture.
func parseCorners(s string) (corners, error) {
	var c corners
	_, err := fmt.Sscanf(s, "%g,%g,%g,%g,%g,%g", &c[0][0], &c[0][1], &c[1][0], &c[1][1], &c[2][0], &c[2][1])
	if err != nil || c.det() == 0 {
		return c, fmt.Errorf("-at wants x1,y1,x2,y2,x3,y3: where the part's top-left, top-right and bottom-left corners go, not %q", s)
	}
	return c, nil
}

// det is the cross product of the part's top and left edges as placed;
// zero means the part would be flattened to a line.
func (c corners) det() float64 {
	ux, uy := c[1][0]-c[0][0], c[1][1]-c[0][1]
	vx, vy := c[2][0]-c[0][0], c[2][1]-c[0][1]
	return ux*vy - uy*vx
}

// bounds is the rectangle the placed part covers.
func (c corners) bounds() image.Rectangle {
	xs := []float64{c[0][0], c[1][0], c[2][0], c[1][0] + c[2][0] - c[0][0]}
	ys := []float64{c[0][1], c[1][1], c[2][1], c[1][1] + c[2][1] - c[0][1]}
	x0, x1, y0, y1 := xs[0], xs[0], ys[0], ys[0]
	for i := 1; i < 4; i++ {
		x0, x1, y0, y1 = min(x0, xs[i]), max(x1, xs[i]), min(y0, ys[i]), max(y1, ys[i])
	}
	return image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1)))
}

// keyBackground makes a part painted on a plain background transparent
// where it shows that background: the colour of its four corners, faded out
// over a small distance so the edge stays soft, with the background's share
// taken back out of the edge's colour.
func keyBackground(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	var bg [3]float64
	for _, p := range []image.Point{{0, 0}, {b.Dx() - 1, 0}, {0, b.Dy() - 1}, {b.Dx() - 1, b.Dy() - 1}} {
		i := dst.PixOffset(p.X, p.Y)
		for c := range bg {
			bg[c] += float64(dst.Pix[i+c]) / 4
		}
	}
	const near, far = 18.0, 60.0 // distance in levels: fully clear, fully solid
	for i := 0; i < len(dst.Pix); i += 4 {
		var d float64
		for c := range bg {
			d += (float64(dst.Pix[i+c]) - bg[c]) * (float64(dst.Pix[i+c]) - bg[c])
		}
		a := max(0, min(1, (math.Sqrt(d)-near)/(far-near)))
		if a > 0 {
			// Take the background back out of a soft edge, so it shows
			// no pale halo on a darker picture.
			for c := range bg {
				dst.Pix[i+c] = uint8(max(0, min(255, (float64(dst.Pix[i+c])-(1-a)*bg[c])/a)) + 0.5)
			}
		}
		dst.Pix[i+3] = uint8(float64(dst.Pix[i+3])*a + 0.5)
	}
	return dst
}

// warp lays a part out at its corners over the region r of the picture,
// sampling it bilinearly; outside the part is transparent.
func warp(part *image.RGBA, at corners, r image.Rectangle) *image.RGBA {
	pw, ph := float64(part.Bounds().Dx()), float64(part.Bounds().Dy())
	ux, uy := (at[1][0]-at[0][0])/pw, (at[1][1]-at[0][1])/pw // one part pixel along its top
	vx, vy := (at[2][0]-at[0][0])/ph, (at[2][1]-at[0][1])/ph // one part pixel down its side
	det := ux*vy - uy*vx
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			// Back from the picture to the part.
			dx, dy := float64(r.Min.X+x)+0.5-at[0][0], float64(r.Min.Y+y)+0.5-at[0][1]
			u := (dx*vy-dy*vx)/det - 0.5
			v := (ux*dy-uy*dx)/det - 0.5
			px := bilinear(part, u, v)
			copy(dst.Pix[dst.PixOffset(x, y):], px[:])
		}
	}
	return dst
}

// bilinear samples a picture between pixels, weighting by alpha so
// transparent pixels do not darken the edge; outside it is transparent.
func bilinear(img *image.RGBA, u, v float64) [4]uint8 {
	x0, y0 := int(math.Floor(u)), int(math.Floor(v))
	fx, fy := u-float64(x0), v-float64(y0)
	var acc [4]float64
	for _, k := range [4]struct {
		x, y int
		w    float64
	}{{x0, y0, (1 - fx) * (1 - fy)}, {x0 + 1, y0, fx * (1 - fy)}, {x0, y0 + 1, (1 - fx) * fy}, {x0 + 1, y0 + 1, fx * fy}} {
		if !(image.Point{k.x, k.y}).In(img.Bounds()) {
			continue
		}
		i := img.PixOffset(k.x, k.y)
		a := float64(img.Pix[i+3]) / 255 * k.w
		for c := 0; c < 3; c++ {
			acc[c] += float64(img.Pix[i+c]) * a
		}
		acc[3] += a
	}
	var out [4]uint8
	if acc[3] <= 0 {
		return out
	}
	for c := 0; c < 3; c++ {
		out[c] = uint8(min(255, acc[c]/acc[3]+0.5))
	}
	out[3] = uint8(min(255, acc[3]*255+0.5))
	return out
}

// paste blends something into the picture locally, with no painter: with
// a region, that region of a picture the same size (an earlier edit to
// blend back in, feathered and colour-matched as a region edit is); with
// corners, a part painted on a plain background, keyed out and laid out at
// those corners, keeping its own soft edge.
func paste(old, data []byte, r *image.Rectangle, at *corners, feather int) ([]byte, error) {
	full, _, err := image.Decode(bytes.NewReader(old))
	if err != nil {
		return nil, err
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := full.Bounds()
	var over *image.RGBA
	var where image.Rectangle
	switch {
	case at != nil:
		// Shrink a part to about its placed size first, averaging, so
		// thin lines do not break up into dots when it is laid out small.
		w := math.Hypot(at[1][0]-at[0][0], at[1][1]-at[0][1])
		h := math.Hypot(at[2][0]-at[0][0], at[2][1]-at[0][1])
		if sb := src.Bounds(); w < float64(sb.Dx()) || h < float64(sb.Dy()) {
			src = resize(src, max(1, min(sb.Dx(), int(math.Ceil(w)))), max(1, min(sb.Dy(), int(math.Ceil(h)))))
		}
		where = at.bounds().Intersect(b)
		over = warp(keyBackground(src), *at, where)
		feather = 0
	case r != nil && src.Bounds().Size() == b.Size():
		where = r.Intersect(b)
		over = image.NewRGBA(image.Rect(0, 0, where.Dx(), where.Dy()))
		draw.Draw(over, over.Bounds(), src, src.Bounds().Min.Add(where.Min.Sub(b.Min)), draw.Src)
	case r != nil:
		return nil, fmt.Errorf("-paste with -region wants a picture the same size, %dx%d; place a part with -at", b.Dx(), b.Dy())
	default:
		return nil, fmt.Errorf("-paste needs -region or -at, saying where")
	}
	if where.Empty() {
		return nil, fmt.Errorf("the paste is outside the %dx%d picture", b.Dx(), b.Dy())
	}
	dst := image.NewRGBA(b)
	draw.Draw(dst, dst.Bounds(), full, b.Min, draw.Src)
	blend(dst, over, where, feather)
	return encodeJPEG(dst)
}
