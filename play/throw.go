package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

const (
	tossPeriod = 2.16
	release    = .87
	catchTime  = 1.86
)

// An underarm toss passes the hip before the hand opens. The elbow stays
// flexed in the same direction throughout the backswing and follow-through.
func thrower(i int, t float64, solo bool) stancePose {
	j := int(t / tossPeriod)
	u := t - float64(j)*tossPeriod
	a := stancePose{hip: point{0, -122}, front: point{32, -19}, back: point{-26, -19}}
	upper, flex, guide, guideFlex := 25., 84., 23., 104.
	if solo || j%2 == i {
		// Step out during the backswing and stay loaded from .41 to .57.
		step := ease((u-.16)/.25) - ease((u-1.10)/.27)
		a.front = point{32 + 13*step, -19 - 11*math.Sin(pi*step)}
		coil := ease((u-.02)/.39) - ease((u-.57)/.25)
		shift := beat(u, .57, .91, 1.37)
		a.hip = a.hip.add(point{-24*coil + 22*shift, 10*coil - 2*shift})
		a.lean = -.035*coil + .15*shift
		// The heel peels away around a fixed toe as the weight transfers.
		a.backAngle = .46 * beat(u, .64, .94, 1.27)
		toe := point{30, 17}
		a.back = a.back.add(toe.sub(toe.turn(a.backAngle)))

		// Hips initiate the throw, shoulder swings past, then elbow opens.
		wind := ease((u - .03) / .38)
		swing := ease((u - .60) / .33)
		relax := ease((u - .96) / .42)
		upper += -81*wind + 132*swing - 51*relax
		flex += -63*wind - 9*ease((u-.66)/.14) + 10*ease((u-.81)/.15) + 62*relax
		guide += 30*coil - 62*shift
		guideFlex += -59*coil - 76*shift
		a.open = beat(u, release-.04, release+.055, 1.41)
	} else {
		// The other player follows the wind-up, opening both arms
		// before bringing the palms together to catch.
		watch := beat(u, 0, .73, 1.48)
		a.lean += .08 * watch
		upper -= 15 * watch
		flex -= 6 * watch
		guide += 13 * watch
		guideFlex -= 25 * watch
		a.open = .35 * watch
	}
	if solo || j%2 != i {
		// Wait with two palms under the descending bag. Cushion the catch
		// through the elbows and knees, then bring the bag to the chest.
		reach := beat(u, 1.31, catchTime, 2.06)
		give := beat(u, catchTime, 2.01, tossPeriod)
		a.hip = a.hip.add(point{10*reach - 17*give, 9 * give})
		a.lean += .1*reach - .05*give
		upper += 42*reach - 10*give
		flex += -52*reach + 11*give
		guide += 33*reach - 9*give
		guideFlex += -20 * reach
		a.open = max(a.open, beat(u, 1.38, catchTime, 1.97))
	}
	a.gaze = .06 - .23*beat(u, .72, 1.3, 1.85) + .11*beat(u, 1.77, 2.0, tossPeriod)
	a.arms(upper, upper+flex, guide, guide+guideFlex)
	return a
}

func bagGrip(i int, t float64, solo bool) (point, float64) {
	a := thrower(i, t, solo)
	x := 163.
	if solo {
		x = 338
	}
	if i == 1 {
		x = W - x
	}
	d := 1 - 2*float64(i)
	angle := math.Atan2(a.hand.y-a.nearElbow.y, a.hand.x-a.nearElbow.x)
	center := a.hand.add(point{14, -12}.turn(angle))
	return a.world(center, x, d), d * angle
}

func bagPoint(i int, t float64, solo bool) point {
	b, _ := bagGrip(i, t, solo)
	return b
}
func flight(t float64, solo bool) (point, float64) { return trajectory(t, solo, bagGrip) }
func trajectory(t float64, solo bool, palm func(int, float64, bool) (point, float64)) (point, float64) {
	j := min(3, int(t/tossPeriod))
	from, to := j%2, 1-j%2
	if solo {
		from, to = 0, 0
	}
	start := float64(j) * tossPeriod
	r := (t - start - release) / (catchTime - release)
	if r <= 0 {
		return palm(from, t, solo)
	}
	if r >= 1 {
		return palm(to, t, solo)
	}
	a, launch := palm(from, start+release, solo)
	b, receive := palm(to, start+catchTime, solo)
	p := a.to(b, r)
	peak := [...]float64{183, 218, 161, 232}[j]
	p.y -= 4 * peak * r * (1 - r)
	if solo {
		p.x += 52 * math.Sin(pi*r)
	}
	return p, mix(launch, receive, r) + 2*pi*r*(1-2*float64(from))
}
func drawBag(c *gg.Context, b point, angle, u float64) {
	c.Push()
	c.Translate(b.x, b.y)
	// Compress the cloth briefly on contact, then let the hands absorb the catch.
	impact := beat(u, catchTime-release, catchTime-release+.045, catchTime-release+.16)
	c.Rotate(angle - .18)
	c.Scale(1+.14*impact, 1-.2*impact)
	c.SetHexColor(coral)
	c.DrawRoundedRectangle(-25, -21, 50, 42, 12)
	c.FillPreserve()
	c.SetLineWidth(5)
	c.SetHexColor(ink)
	c.Stroke()
	c.SetDash(4, 5)
	line(c, lemon, 2.5, -17, -14, 17, -14)
	line(c, lemon, 2.5, -17, 14, 17, 14)
	star(c, 0, 0, 11, milk)
	c.Pop()
}

func (s *Stage) toss(_ *image.RGBA, c *gg.Context, t float64) {
	solo := len(s.Cast) == 1
	socket := func(i int, t float64, solo bool) (point, float64) {
		b, angle := bagGrip(i, t, solo)
		b.x += s.offset(i)
		return b, angle
	}
	b, angle := trajectory(t, solo, socket)
	shade(c, b.x, ground, 15+b.y/20)
	for i := range s.Cast {
		s.player(c, i, thrower(i, t, solo))
	}
	u := math.Mod(t, tossPeriod) - release
	drawBag(c, b, angle, u)
	if u <= 0 || u >= catchTime-release {
		// Curl the fingers over the near seam without hiding the embroidery.
		i := int(t / tossPeriod)
		if u > 0 {
			i++
		}
		d := 1. - 2*float64(i%len(s.Cast))
		c.Push()
		c.Translate(b.x, b.y)
		c.Rotate(angle)
		for n := 0; n < 3; n++ {
			x := -d * (20 - float64(n)*6)
			line(c, seam, 7, x, 19, x+d*2, 12)
			line(c, skin, 5, x, 19, x+d*2, 12)
		}
		c.Pop()
	}
}
