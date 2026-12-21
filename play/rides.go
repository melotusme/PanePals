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
		p.paint(im, s.Cast[1][n])
		star(c, x-144, y-33, 15*push, gold)
	}
	for _, off := range []float64{-110, 110} {
		bar(c, gold, 7, 466+off, 62, x+off, y)
		bolt(c, 466+off, 61)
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
	p.paint(im, s.Cast[0][n])
	for _, off := range []float64{-110, 110} {
		bolt(c, x+off, y+3)
	}
}

func (s *Stage) slide(im *image.RGBA, c *gg.Context, t float64, front bool) {
	for i, f := range s.Cast {
		u := t - 3.6*float64(i)
		if front != (u >= 3) {
			continue
		}
		p := pose{foot: point{74, 539}, height: 185, dir: 1}
		n := 0
		switch {
		case u < 0:
			p.tilt = .04 + .055*math.Sin(3*t)
			p.nod = .09 * math.Sin(3*t-.8)
			if t > 2.05 && t < 3.23 {
				n = 3 + int(t*4)%2
				p.dir = -1
			} else if t > .87 && t < 1.01 {
				n = 1
			}
		case u < 1.32:
			r := ease(u / 1.32)
			approach := ease(u / .52)
			if i == 0 {
				approach = 1
			}
			step := math.Sin(4 * pi * r)
			p.foot = point{74 + 83*approach + 89*r, 539 - 91*approach - 173*r - 12*step*step}
			p.height = 185 + 34*approach
			p.tilt = .065 + .035*step
			p.nod = -.06 * step
			n = 9 + int(r*12)%6
		case u < 1.8:
			r := (u - 1.32) / .48
			p.foot = point{246 + 47*ease(r), 275 - 7*ease(r) - 7*math.Sin(pi*r)}
			p.height = 219 + 8*ease(r)
			p.tilt = .12 * math.Sin(pi*r)
			p.nod = .07 * math.Sin(2*pi*r)
		case u < 3:
			r := (u - 1.8) / 1.2
			// Zero slope at the platform, long acceleration and a short run-out.
			r = r * r * r * (10 + r*(-15+6*r))
			x, y := ramp(r)
			p.foot = point{x, y - 11}
			p.height = 227
			p.tilt = -.18 * math.Sin(pi*r)
			p.nod = .11 * math.Sin(2*pi*r)
			if r > .12 {
				n = 2
			}
			size := beat(r, .18, .58, .95)
			star(c, x-105, y-94, 14*size, gold)
			star(c, x-130, y-78, 9*size, foam)
		case u < 3.54:
			r := (u - 3) / .54
			p.foot = point{769 - 23*ease(r), 484 + 60*ease(r) - 12*math.Sin(pi*r)}
			p.height = 227 - 10*ease(r)
			p.tilt = -.13 * math.Sin(2*pi*r)
			p.bend = .42 * beat(r, .52, .79, 1)
			n = 2
		case i == 0 && len(s.Cast) == 2 && u < 4.8:
			r := ease((u - 3.54) / 1.26)
			p.foot = point{746 - 355*r, 544 - 11*math.Pow(math.Sin(5*pi*r), 2)}
			p.height = 217
			p.dir = -1
			n = 9 + int(12*r)%6
		default:
			p.foot = point{746, 544}
			p.height = 217
			p.tilt = .065 * math.Sin(5*u)
			p.nod = .05 * math.Sin(5*u-.7)
			if i == 0 && len(s.Cast) == 2 {
				p.foot.x = 391
				p.dir = -1
			}
			if u < 5.42 || t > 6.02 {
				n = 3 + int(4*u)%2
			}
		}
		p.paint(im, f[n])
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
	duet(im, s.Cast, point{432 + sign*22*rise, y}, 242, sag, sway, open)
	for i := 0; i < 3; i++ {
		x := 179 + float64(i)*22
		r := beat(air, .17+.05*float64(i), .49, .84)
		star(c, x, 350-85*air+float64(i)*28, 14*r, lemon)
		star(c, W-x, 343-85*air+float64(i)*28, 14*r, coral)
	}
}
