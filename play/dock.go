package play

import (
	"image"
	"math"
	"math/rand/v2"
)

// Fit the transparent stage entirely outside the target. A half-width
// viewport is sufficient for the two peek scenes.
func DockFrame(kind int, r, work image.Rectangle, height int, fraction float64) image.Rectangle {
	return dockAtHeight(kind, r, work, StageHeight(kind, height, 100, false), fraction)
}

func dockAtHeight(kind int, r, work image.Rectangle, h int, fraction float64) image.Rectangle {
	if fraction < 0 || fraction > 1 || r.Empty() {
		return image.Rectangle{}
	}
	vertical := kind == PeekLeft || kind == PeekRight
	clip := r.Intersect(work)
	if vertical {
		free := work.Max.X - r.Max.X
		if kind == PeekLeft {
			free = r.Min.X - work.Min.X
		}
		h = min(h, clip.Dy(), free*4/3)
	} else {
		free := r.Min.Y - work.Min.Y
		if kind == Hang {
			free = work.Max.Y - r.Max.Y
		}
		h = min(h, clip.Dx()*2/3, free)
	}
	if h < 96 {
		return image.Rectangle{}
	}
	x, y, w := r.Max.X, r.Min.Y-h, h*3/2
	if vertical {
		w = h * 3 / 4
		if kind == PeekLeft {
			x = r.Min.X - w
		}
		y = max(clip.Min.Y, min(clip.Max.Y-h, r.Min.Y+int(float64(r.Dy())*fraction)-h/2))
	} else {
		if kind == Hang {
			y = r.Max.Y
		}
		x = max(clip.Min.X, min(clip.Max.X-w, r.Min.X+int(float64(r.Dx())*fraction)-w/2))
	}
	return image.Rect(x, y, x+w, y+h)
}

func Distance(kind int, r, b image.Rectangle, at image.Point) (float64, float64) {
	var side, tip, contact int
	f := float64(at.X-r.Min.X) / float64(r.Dx())
	switch kind {
	case PeekLeft, PeekRight:
		f = float64(at.Y-r.Min.Y) / float64(r.Dy())
		tip = at.X
		side, contact = r.Min.X, b.Max.X
		if kind == PeekRight {
			side, contact = r.Max.X, b.Min.X
		}
	default:
		tip = at.Y
		side, contact = r.Min.Y, b.Max.Y
		if kind == Hang {
			side, contact = r.Max.Y, b.Min.Y
		}
	}
	return f, min(math.Abs(float64(tip-side)), math.Abs(float64(contact-side)))
}

type Deck struct {
	remaining []int
	last      int
	used      bool
}

func (d *Deck) Draw(start, end int) int {
	if len(d.remaining) == 0 {
		for _, n := range rand.Perm(end - start) {
			d.remaining = append(d.remaining, start+n)
		}
		if d.used && len(d.remaining) > 1 && d.remaining[0] == d.last {
			d.remaining[0], d.remaining[1] = d.remaining[1], d.remaining[0]
		}
	}
	d.last, d.remaining, d.used = d.remaining[0], d.remaining[1:], true
	return d.last
}
