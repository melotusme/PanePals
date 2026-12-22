package play

import (
	"image"
	"math"
)

// Positive y points towards the head. Select one strip per click, before
// playback, so frame sampling can never change direction or choreography.
func TapChoice(x, y float64, variant int) int {
	pair := [2]int{7, 3}
	if math.Hypot(x, y) >= .12 {
		switch {
		case math.Abs(y) <= math.Abs(x)*.41421356:
			pair = [2]int{2, 3}
		case math.Abs(x) <= math.Abs(y)*.41421356:
			pair = [2]int{5, 6}
			if y > 0 {
				pair = [2]int{0, 1}
			}
		case y > 0:
			pair = [2]int{1, 2}
		default:
			pair = [2]int{4, 5}
		}
	}
	return pair[variant&1]
}

var tapFallback = [8][8]int{
	{0, 2, 3, 4, 16, 17, 4, 2}, {1, 2, 3, 16, 17, 15, 2, 0}, {9, 10, 15, 3, 16, 4, 2, 0},
	{0, 2, 3, 4, 3, 4, 3, 2}, {9, 10, 11, 13, 14, 11, 10, 9}, {21, 22, 21, 22, 21, 22, 23, 23},
	{0, 2, 1, 15, 15, 1, 2, 0}, {0, 18, 19, 20, 19, 20, 18, 2},
}

func (f *Frames) Tap(dir string, kind int) []image.Image {
	if kind < 0 || kind >= len(tapFallback) {
		return nil
	}
	strip := loadStrips(dir, "cel-tap", kind, 1)
	out := make([]image.Image, 0, 26)
	for n, slot := range tapFallback[kind] {
		art := f[slot]
		if len(strip) == 8 {
			art = strip[n]
		}
		for range [...]int{3, 3, 3, 3, 4, 3, 3, 4}[n] {
			out = append(out, art)
		}
	}
	return out
}
