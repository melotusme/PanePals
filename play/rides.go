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
	const pivot = 422.
	x, y := pivot+392*math.Sin(a), 62+392*math.Cos(a)
	if len(s.Cast) > 1 {
		// Absorb the return over both planted feet. The pusher follows
		// the handhold by leaning at the ankle, never by sliding the feet.
		gripY := y - 27
		// The padded backrest is bolted to the short seat. The palms
		// meet its outer edge only during the reversal.
		bar(c, teal, 7, x-59, y, x-69, gripY)
		bar(c, coral, 9, x-87, gripY, x-60, gripY)
		shade(c, 124, 526, 62)
		if k := s.costumes[1]; k.shirt != nil {
			at, p := swingPush(turn, point{x - 73, gripY})
			p.drawRide(im, k, at, pushScale, 1, Swing)
		} else {
			p := pushPose(s.Cast[1][13], point{254, 194}, 261, turn, x-73)
			p.paint(im, s.Cast[1][13])
		}
	}
	f := s.Cast[0]
	if f[Scoop] == nil {
		for _, off := range []float64{-58, 58} {
			bar(c, gold, 6, pivot+off, 62, x+off, y)
			bolt(c, pivot+off, 61)
		}
	}
	seatBoard(c, x, y, 63)
	n := 0
	if math.Cos(q) > .54 {
		n = 2
	} else if math.Sin(q) > .989 {
		n = 1
	}
	p := pose{foot: point{x, y - 5}, height: 273, dir: 1, tilt: -.29*a + .045*math.Sin(q), nod: .08 * math.Sin(q-.6)}
	if f[Scoop] != nil {
		swingSeat(im, c, f, x, y, pivot, 62, 313, 1, a, math.Sin(q))
	} else {
		p.paint(im, f[n])
	}
}

func seatBoard(c *gg.Context, x, y, half float64) {
	bar(c, teal, 17, x-half, y+4, x+half, y+4)
	line(c, foam, 5, x-half, y-1, x+half, y-1)
	for _, sign := range []float64{-1, 1} {
		dot(c, ink, x+sign*half, y+4, 6)
		dot(c, lemon, x+sign*half, y+4, 3.5)
	}
}

const pushScale = .66

func swingPush(turn float64, handle point) (point, stancePose) {
	prepare := ease((turn+.64)/.39) * ease((.65-turn)/.37)
	yield := beat(turn, -.31, -.02, .19)
	drive := beat(turn, -.04, .175, .56)
	contact := ease((turn+.29)/.14) * ease((.27-turn)/.1)
	p := stancePose{hip: point{3*prepare - 4*yield + 11*drive, -125 + 11*yield + 5*drive},
		lean: .04 + .13*prepare + .11*drive, gaze: -.08 - .04*drive, open: prepare,
		back: point{-34, -19}, front: point{37, -19}}
	origin := point{127, 525}
	at := origin.add(point{p.hip.x * pushScale, p.hip.y * pushScale})
	near, far := p.shoulders()
	p.hand = point{22 + 41*prepare, -127 - 57*prepare}
	p.free = point{53 + 36*prepare, -137 - 54*prepare}
	target := point{(handle.x - origin.x) / pushScale, (handle.y - origin.y) / pushScale}
	p.hand = p.hand.to(target.add(point{-23, 5}), contact)
	p.free = p.free.to(target.add(point{3, -1}), contact)
	p.hand = near.add(p.hand.sub(near).limit(99))
	p.free = far.add(p.free.sub(far).limit(99))
	p.nearElbow = bendArm(near, p.hand)
	p.farElbow = bendArm(far, p.free)
	return at, p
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
	pair := len(s.Cast) == 2
	full := true
	for _, k := range s.costumes {
		full = full && k.shirt != nil
	}
	if full {
		for i, k := range s.costumes {
			d := 1. - 2*float64(i)
			at, p := jumpPose(pair, d, peak, sag, air)
			p.drawRide(im, k, at, jumpScale, d, Bounce)
		}
	} else {
		duet(im, s.Cast, point{432 + sign*22*rise, y}, 242, sag, sway, open)
	}
	for i := 0; i < 3; i++ {
		x := 179 + float64(i)*22
		r := beat(air, .17+.05*float64(i), .49, .84)
		star(c, x, 350-85*air+float64(i)*28, 14*r, lemon)
		star(c, W-x, 343-85*air+float64(i)*28, 14*r, coral)
	}
}

// Both ropes run from a fixed hook through the original fist to the
// board. Rotate the seated drawing as one unit about its bearing surface.
// A small phase lag in the torso avoids a pop at each reversal.
func swingSeat(im *image.RGBA, c *gg.Context, f Frames, x, y, topX, topY, size, d, a, phase float64) {
	const n = Scoop + 4
	p := pinned(x, y-5, size, d, -a*d-.035*phase*d, 192, 266)
	p.nod = .03 * a * d
	for _, sign := range []float64{-1, 1} {
		hand := p.mark(192+60*sign, 149)
		offset := 60 * size / 416 * sign * d
		hook := topX + offset
		bar(c, gold, 5, hook, topY, hand.x, hand.y)
		if sign > 0 {
			bar(c, gold, 5, hand.x, hand.y, x+offset, y-3)
		}
		bolt(c, hook, topY)
	}
	p.paint(im, f[n])
	near := p.mark(132, 149)
	bar(c, gold, 5, near.x, near.y, x-d*60*size/416, y-3)
	p.fingers(im, f[n], near, size*.048)
}

const jumpScale = .69

// Air time controls the centre of mass. Tucking the knees lifts only
// the shoes, so the upper body never teleports when changing postures.
func jumpPose(pair bool, d, peak, sag, air float64) (point, stancePose) {
	rise := 4 * air * (1 - air)
	tuck := beat(air, .05, .48, .91)
	spread := beat(air, .01, .41, .96)
	separation := 0.
	if pair {
		separation = 108
	}
	at := point{432 - d*separation*jumpScale, 438 + 18*sag - peak*rise}
	stand := 126. - 21*sag
	at.y -= stand * jumpScale
	p := stancePose{lean: .13*sag - .045*rise, gaze: .12*sag - .08*spread}
	p.back = point{-32 - 12*tuck, stand - 19 - 17*tuck}
	p.backAngle = .39 * tuck
	p.front = point{28, stand - 19}
	p.swingLeg(tuck, 68, -15, .23)
	p.arms(-29-59*spread, 6-83*spread, 24+37*spread, 51+45*spread)
	if pair {
		_, shoulder := p.shoulders()
		p.free = point{separation - 4, -52 + 7*sag - 43*spread}
		p.farElbow = bendArm(shoulder, p.free)
	}
	return at, p
}
