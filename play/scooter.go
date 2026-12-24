package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// Local sole and grip sockets, in the 362-unit kick cycle. The trailing
// foot is free, so the rider can recover it without moving the deck.
var stance = [12]point{{198, 349}, {179, 344}, {217, 341}, {215, 341}, {219, 341}, {219, 341}, {222, 341}, {220, 341}, {212, 342}, {202, 342}, {202, 342}, {196, 345}}
var grips = [12]point{{286, 190}, {277, 193}, {269, 193}, {263, 194}, {285, 191}, {286, 192}, {289, 191}, {287, 191}, {289, 191}, {287, 191}, {286, 191}, {282, 191}}

func stroke(t float64) (frame int, distance float64) {
	// Integrating each finite push gives continuous velocity during the
	// coast. Two strokes, then stand with both feet on the board.
	impulse := func(u float64) float64 {
		if u <= 0 {
			return 0
		}
		if u >= .32 {
			return u - .16
		}
		return u * u / .64
	}
	distance = 218*impulse(t-.23) + 164*impulse(t-1.29)
	u := t
	if u > 1.06 {
		u -= 1.06
	}
	for j, at := range []float64{.1, .21, .275, .34, .43, .52, .61, .7, .8, .9, .99} {
		if u < at {
			return j, distance
		}
	}
	return 11, distance
}

func (s *Stage) wheel(c *gg.Context, x, y, travel float64) {
	if rim := s.props["wheel"]; rim != nil {
		c.Push()
		c.Translate(x, y)
		c.Rotate(travel / 20)
		c.DrawImage(rim, -24, -24)
		c.Pop()
		return
	}
	dot(c, "#433444", x, y, 20)
	dot(c, "#706374", x, y-1, 16)
	dot(c, milk, x, y, 13)
	for j := 0; j < 3; j++ {
		a := travel/20 + float64(j)*2*pi/3
		line(c, "#EDA744", 4, x, y, x+11*math.Cos(a), y+11*math.Sin(a))
	}
	dot(c, ink, x, y, 5)
	dot(c, "#FBDB72", x-1, y-1, 3)
}

// The low deck sits below the wheel hubs. During the push, rotate about
// the front sole until the trailing shoe can reach pavement without
// stretching its shin beyond the pose renderer’s limit.
const roadOffset = 11.

func pushFoot(sole, heel point, size, tilt float64) (float64, float64) {
	dx := sole.x - heel.x
	dy := heel.y - sole.y
	if dx <= 0 {
		return tilt, 0
	}
	target := (roadOffset + 3) * 416 / size
	weight := ease((185 - heel.x) / 63)
	if weight <= 0 {
		return tilt, 0
	}
	farthest := dy + maxKick*weight
	angle := math.Atan2(farthest, dx) - math.Asin(min(1., target/math.Hypot(dx, farthest)))
	tilt = max(-.2, min(angle, tilt))
	extension := ((target+dx*math.Sin(tilt))/math.Cos(tilt) - dy) / weight
	return tilt, min(maxKick, max(0., extension))
}

func (s *Stage) ride(im *image.RGBA, c *gg.Context, f Frames, i int, t, x float64) {
	u := t - .18*float64(len(s.Cast)-1-i)
	n, distance := stroke(u)
	x += distance
	y := 490. + float64(1-i)*14
	col, shine := teal, foam
	if i == 1 {
		col, shine = coral, "#FFBE86"
	}
	contact(c, point{x + 14, y + roadOffset}, 126, 11, 0, .37)
	for _, off := range []float64{-66, 83} {
		s.wheel(c, x+off, y+roadOffset-20, distance)
	}
	bar(c, col, 10, x-66, y+roadOffset-20, x-46, y+3)
	bar(c, col, 10, x-46, y+3, x+68, y+3)
	line(c, shine, 4, x-44, y, x+63, y)
	bar(c, col, 9, x+65, y+3, x+83, y+roadOffset-20)
	bar(c, col, 9, x+83, y+roadOffset-20, x+62, y-49)
	p := pinned(x, y-3, 326, 1, 0, stance[n].x, stance[n].y)
	grip := point{x + 54, y - 122}
	rider := f[PushOff+n]
	if rider != nil {
		// Solve a small lean around the planted ankle to keep both wrists
		// aligned as weight moves between the board and the road.
		sole := edge(rider, 165, 317, 277, 361, false, stance[n])
		if n == 2 {
			sole.x = 220
		}
		hand := edge(rider, 250, 166, 355, 231, true, grips[n].add(point{25, 0}))
		hand.x -= 25
		delta := point{hand.x - sole.x, hand.y - sole.y}
		tilt := math.Atan2(-116, 54) - math.Atan2(delta.y, delta.x)
		size := min(344., max(310., 416*math.Hypot(116, 54)/math.Hypot(delta.x, delta.y)))
		kick := 0.
		if n >= 3 && n <= 6 {
			heel := edge(rider, 20, 279, 155, 361, false, point{94, 342})
			tilt, kick = pushFoot(sole, heel, size, tilt)
		}
		p = pinned(x, y-3, size, 1, tilt, sole.x, sole.y)
		p.kick = kick
		grip = p.mark(hand.x, hand.y)
	} else {
		// Standard packs can use the profile stance without the run cycle.
		rider = f[13]
		p = pose{foot: point{x - 13, y}, height: 294, dir: 1, plant: .75, tilt: .06, bend: .18 * beat(float64(n), 1, 4, 9)}
		grip = p.wrist(82, -168)
	}
	bar(c, "#A5C6C5", 7, x+62, y-49, grip.x, grip.y)
	line(c, milk, 2, x+60, y-49, grip.x-2, grip.y)
	bar(c, col, 9, grip.x-23, grip.y+5, grip.x+24, grip.y-5)
	dot(c, gold, grip.x+24, grip.y-5, 6)
	p.paint(im, rider)
	dot(c, ink, grip.x-21, grip.y+5, 7)
	dot(c, shine, grip.x-21, grip.y+4, 4)
}
