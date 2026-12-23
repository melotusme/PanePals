package play

import "image"

// WalkStep limits a horizontal step at the nearest neighbour ahead.
// A pet already too close can still walk away.
func WalkStep(box image.Rectangle, dx int, others []image.Rectangle) int {
	for _, other := range others {
		if box.Max.Y <= other.Min.Y || box.Min.Y >= other.Max.Y {
			continue
		}
		x, ox := box.Min.X+box.Max.X, other.Min.X+other.Max.X
		if dx > 0 && ox >= x {
			dx = min(dx, max(0, other.Min.X-box.Max.X))
		} else if dx < 0 && ox <= x {
			dx = max(dx, min(0, other.Max.X-box.Min.X))
		}
	}
	return dx
}

// FreeSpot keeps a dropped or newly visible pet on its own monitor.
func FreeSpot(box, work image.Rectangle, others []image.Rectangle) image.Point {
	free := func(b image.Rectangle) bool {
		for _, other := range others {
			if b.Overlaps(other) {
				return false
			}
		}
		return true
	}
	if free(box) {
		return box.Min
	}
	best, distance := box.Min, -1
	for _, other := range others {
		for _, offset := range []image.Point{
			{X: other.Min.X - box.Max.X}, {X: other.Max.X - box.Min.X},
			{Y: other.Min.Y - box.Max.Y}, {Y: other.Max.Y - box.Min.Y},
		} {
			dest := box.Add(offset)
			d := offset.X*offset.X + offset.Y*offset.Y
			if (distance < 0 || d < distance) && dest.In(work) && free(dest) {
				best, distance = dest.Min, d
			}
		}
	}
	return best
}
