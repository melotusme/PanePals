package play

import (
	"image"
	"math"
)

// Repaint just the fingers over a foreground handle or rope. Sampling the
// original pose keeps the sleeve, skin tone and shading of each costume.
func (p pose) fingers(dst *image.RGBA, src image.Image, at point, radius float64) {
	r := image.Rect(int(at.x-radius), int(at.y-radius), int(at.x+radius)+1, int(at.y+radius)+1).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	patch := image.NewRGBA(r)
	p.paint(patch, src)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			fade := clamp(radius - math.Hypot(float64(x)+.5-at.x, float64(y)+.5-at.y))
			if fade == 0 {
				continue
			}
			a, b := patch.PixOffset(x, y), dst.PixOffset(x, y)
			keep := 1 - fade*float64(patch.Pix[a+3])/255
			for k := 0; k < 4; k++ {
				dst.Pix[b+k] = uint8(float64(patch.Pix[a+k])*fade + float64(dst.Pix[b+k])*keep + .5)
			}
		}
	}
}
