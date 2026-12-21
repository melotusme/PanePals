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
	amp := .36 + .065*ease((t-1.2)/.8) + .025*ease((t-3.6)/.8)
	a := amp * math.Cos(q)
	x, y := 466+392*math.Sin(a), 68+392*math.Cos(a)
	if len(s.Cast) > 1 {
		approach := beat(turn, -.91, -.22, .82)
		push := beat(turn, -.12, .19, .56)
		load := beat(turn, -.38, -.04, .26)
		reach := beat(turn, -.49, .05, .52)
		p := pose{plant: 1 - push, foot: point{115 + 26*approach, 525}, height: 261, dir: 1, tilt: .04 + .14*push - .07*load, nod: .06 * math.Sin(q-.8), bend: .39*load + .09*approach, reach: point{17 * push, -10 * reach}}
		hand := p.wrist(73, -168)
		// Follow the left edge of the plank only during actual contact.
		contact := ease((turn+.29)/.2) * ease((.38-turn)/.24)
		p.foot.x += (x - 126 - hand.x) * contact
		p.reach.y += (y - hand.y - 4) * 416 / p.height * contact
		p.foot.y -= 7 * math.Pow(math.Sin(q), 2) * (1 - reach)
		shade(c, p.foot.x, 526, 62)
		n := 13
		if math.Abs(turn) > .48 && math.Abs(turn) < .94 {
			n = 9 + int(12*(math.Abs(turn)-.48))%6
			p.plant = 0
		}
		if s.Cast[1][Climb] != nil && math.Abs(turn) >= .48 {
			bar(c, teal, 8, x-119, y, x-119, y-20)
			bar(c, coral, 8, x-132, y-20, x-106, y-20)
		}
		if s.Cast[1][Climb] != nil && math.Abs(turn) < .48 {
			n = Climb + 9
			p = pinned(128+17*approach, 525, 277, 1, .018+.055*push, 171, 344)
			p.bend = .33*load + .08*approach
			p.reach = point{12 * push, -10 * reach}
			palm := p.wrist(108, -210)
			p.foot.x += (x - 119 - palm.x) * contact
			// A short handhold lifts the contact to the helper’s palms.
			gripY := mix(y-20, palm.y, contact)
			bar(c, teal, 8, x-119, y, x-119, gripY)
			bar(c, coral, 8, x-132, gripY, x-106, gripY)
		}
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

func (s *Stage) bounce(im *image.RGBA, c *gg.Context, t float64) {
	// Short practice jump, two progressively higher leaps and a soft finish.
	// Use one gravitational acceleration. Higher flights last longer.
	peaks := [...]float64{83, 135, 167, 127, 67}
	phase, cycle := t, 0
	flight := func(i int) float64 { return math.Sqrt(8 * peaks[i] / 1090) }
	for cycle < 4 && phase >= flight(cycle)+.33 {
		phase -= flight(cycle) + .33
		cycle++
	}
	peak := peaks[cycle]
	sag := math.Sin(pi * clamp(phase/.33))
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
	p := pinned(x, y-6, size, d, .46*a*d-.055*phase*d, 177, 266)
	p.nod = -.034 * phase * d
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
