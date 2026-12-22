package play

import (
	"image"
	"math"
)

// A display has no exterior usable surface. Project drops in the taskbar
// into the work area. At corners give the pointer priority over the body.
func (p Placement) ScreenDrop(work, body image.Rectangle, at image.Point, limit int) (float64, float64) {
	if !p.Inside || p.Court() || work.Empty() {
		return 0, math.Inf(1)
	}
	at.X = max(work.Min.X, min(at.X, work.Max.X-1))
	at.Y = max(work.Min.Y, min(at.Y, work.Max.Y-1))
	f, d := p.Drop(work, body, at)
	pointer := [4]int{at.X - work.Min.X, work.Max.X - at.X, at.Y - work.Min.Y, work.Max.Y - at.Y}[p.Side]
	if pointer <= limit {
		return f, float64(pointer)
	}
	if d > float64(limit) {
		return f, math.Inf(1)
	}
	return f, float64(limit) + d
}

func CropX(kind int) int {
	switch BaseScene(kind) {
	case PeekLeft, InsideRight, StarRight:
		return W / 2
	}
	return 0
}
