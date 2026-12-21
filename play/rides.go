package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func (s *Stage) swing(im *image.RGBA, c *gg.Context, t float64) {
	// The helper absorbs the return, pushes through the turn and releases.
	q := 2 * pi * t / 2.4
	turn := math.Mod(t, 2.4) - 1.2
	const amp = .418
	a := amp * math.Cos(q)
	x, y := 466+392*math.Sin(a), 68+392*math.Cos(a)
	if len(s.Cast) > 1 {
		// Absorb the return over both planted feet. The pusher follows
		// the handhold by leaning at the ankle, never by sliding the feet.
		f := s.Cast[1]
		n := 13
		size := 261.
		hand := point{254, 194}
		if f[Climb] != nil {
			size = 277
			n = Climb + 9
			if math.Abs(turn) > .44 {
				n = Climb + 10
			}
			hand = edge(f[n], 238, 110, 344, 191, true, point{303, 147})
			hand.x -= 22
		}
		push := beat(turn, -.12, .17, .41)
		p := pushPose(f[n], hand, size, turn, x-119)
		contact := beat(turn, -.32, .01, .32)
		gripY := mix(y-31, p.mark(hand.x, hand.y).y, contact)
		bar(c, teal, 8, x-119, y, x-119, gripY)
		bar(c, coral, 8, x-135, gripY, x-103, gripY)
		shade(c, p.foot.x, 526, 62)
		p.paint(im, s.Cast[1][n])
		star(c, x-144, y-33, 15*push, gold)
	}
	f := s.Cast[0]
	if f[Scoop] == nil {
		for _, off := range []float64{-110, 110} {
			bar(c, gold, 7, 466+off, 62, x+off, y)
			bolt(c, 466+off, 61)
		}
	} else {
		for _, off := range []float64{-66, 66} {
			bolt(c, 466+off, 61)
		}
	}
	bar(c, teal, 25, x-121, y+4, x+121, y+4)
	line(c, foam, 6, x-118, y-3, x+118, y-3)
	n := 0
	if math.Cos(q) > .54 {
		n = 2
	} else if math.Sin(q) > .989 {
		n = 1
	}
	p := pose{foot: point{x, y - 5}, height: 273, dir: 1, tilt: -.29*a + .045*math.Sin(q), nod: .08 * math.Sin(q-.6)}
	if f[Scoop] != nil {
		swingSeat(im, c, f, x, y, 466, 62, 313, 1, a, math.Sin(q))
	} else {
		p.paint(im, f[n])
	}
	for _, off := range []float64{-110, 110} {
		bolt(c, x+off, y+3)
	}
}

func pushPose(src image.Image, hand point, size, turn, target float64) pose {
	const stand = 122.
	arm := hand.add(point{-181, -346})
	reach := arm.length() * size / 416
	tilt := math.Asin(min(1., max(-1., (target-stand)/reach))) - math.Atan2(arm.x, -arm.y)
	lean := min(.16, max(-.13, tilt))
	approach := ease((turn+.45)/.24) * ease((.46-turn)/.21)
	p := grounded(src, stand, 525, size, 1, mix(-.02, lean, approach))
	p.bend = .19 * beat(turn, -.26, -.055, .21)
	p.nod = -.4 * p.tilt
	return p
}

// Enter the two-foot landing stance before touchdown. The split and
// tucked poses belong only to the airborne part of the jump.
func bounceCell(f Frames, open float64) int {
	if open < .035 {
		if f[Climb+10] != nil {
			return Climb + 10
		}
		// Earlier packs may have only the crouched celebration pose.
		if f[Scoop+3] != nil {
			return Scoop + 3
		}
	}
	if open > .087 {
		return Scoop + 7
	}
	return Scoop + 6
}

func (s *Stage) bounce(im *image.RGBA, c *gg.Context, t float64) {
	// Short practice jump, two progressively higher leaps and a soft finish.
	// Use one gravitational acceleration. Higher flights last longer.
	peaks := [...]float64{83, 135, 167, 127, 67}
	phase, cycle := t, 0
	flight := func(i int) float64 { return math.Sqrt(8 * peaks[i] / 1090) }
	for cycle < len(peaks)-1 && phase >= flight(cycle)+.33 {
		phase -= flight(cycle) + .33
		cycle++
	}
	peak := peaks[cycle]
	sag := math.Sin(pi * clamp(phase/.33))
	// The last landing has no next launch to absorb its impact.
	if sinceLanding := phase - .33 - flight(cycle); sinceLanding >= 0 {
		sag = .69 * beat(sinceLanding, 0, .09, .26)
	}
	air := clamp((phase - .33) / flight(cycle))
	rise := 4 * air * (1 - air)
	y := 440 + 23*sag - peak*rise
	oval(c, "#405B78", 432, 435+17*sag, 240, 25+5*sag)
	for _, d := range []float64{-1, 1} {
		line(c, "#779AB1", 4, 432+d*215, 435, 432, 435+24*sag)
	}
	sign := 1. - 2*float64(cycle%2)
	sway := sign * rise * math.Sin(2*pi*air) * .105
	open := rise * (.145 - .06*math.Cos(pi*air))
	for i := range s.Cast {
		offset := 0.
		if len(s.Cast) > 1 {
			offset = (2*float64(i) - 1) * 85
		}
		contact(c, point{432 + offset, 438 + 18*sag}, 80-35*rise, 11, 0, .40-.31*rise)
	}
	duet(im, s.Cast, point{432 + sign*22*rise, y}, 242, sag, sway, open)
	for i := 0; i < 3; i++ {
		x := 179 + float64(i)*22
		r := beat(air, .17+.05*float64(i), .49, .84)
		star(c, x, 350-85*air+float64(i)*28, 14*r, lemon)
		star(c, W-x, 343-85*air+float64(i)*28, 14*r, coral)
	}
}

// The ropes bend at each palm instead of sliding through the rider.
// Extend the legs on the outward arc and tuck them on the return.
func swingSeat(im *image.RGBA, c *gg.Context, f Frames, x, y, topX, topY, size, d, a, phase float64) {
	n := Scoop + 4
	if a*d-.17*phase*d > .11 {
		n++
	}
	// In screen space positive angles turn the head toward the right.
	// As the plank moves right the suspension lies to its left, so the
	// rider leans back toward the pivot and keeps the fists on the ropes.
	p := pinned(x, y-6, size, d, -.91*a*d-.025*phase*d, 177, 266)
	p.nod = .048 * a * d
	for _, sign := range []float64{-1, 1} {
		hand := p.mark(192+60*sign, 149)
		hook := topX + d*66*sign
		attach := x + sign*d*size*.19
		bar(c, gold, 5, hook, topY, hand.x, hand.y)
		if sign > 0 {
			bar(c, gold, 5, hand.x, hand.y, attach, y-3)
		}
		bolt(c, hook, topY)
	}
	p.paint(im, f[n])
	// Near rope passes in front of the sleeve, under the closed fist.
	near := p.mark(132, 149)
	bar(c, gold, 5, near.x, near.y, x-d*size*.19, y-3)
	p.fingers(im, f[n], near, size*.048)
}
