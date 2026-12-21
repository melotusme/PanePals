package play

import (
	"image"
	"math"
)

// Positions refer to the available travel, not to the screen origin.
// A nil axis leaves the scene's original placement alone.
type Position struct {
	Height *float64 `json:",omitempty"`
	FreeX  *float64 `json:",omitempty"`
}

func offsetAt(start, travel, fallback int, fraction *float64) int {
	if fraction == nil || travel < 0 {
		return fallback
	}
	return start + int(math.Round(clamp(*fraction)*float64(travel)))
}

func (p Position) Place(frame, bounds image.Rectangle, free bool) image.Rectangle {
	at := frame.Min
	if free {
		at.X = offsetAt(bounds.Min.X, bounds.Dx()-frame.Dx(), at.X, p.FreeX)
	}
	at.Y = offsetAt(bounds.Min.Y, bounds.Dy()-frame.Dy(), at.Y, p.Height)
	return frame.Add(at.Sub(frame.Min))
}

// If there is no travel on one axis keep the remembered ratio for when
// the host grows again.
func (p *Position) Drag(at, size image.Point, bounds image.Rectangle, free bool) {
	if dy := bounds.Dy() - size.Y; dy > 0 {
		h := clamp(float64(at.Y-bounds.Min.Y) / float64(dy))
		p.Height = &h
	}
	if dx := bounds.Dx() - size.X; free && dx > 0 {
		x := clamp(float64(at.X-bounds.Min.X) / float64(dx))
		p.FreeX = &x
	}
}
