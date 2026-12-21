package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

const tossPeriod = 2.16
const release = .78
const catchTime = 1.86

// Pull back, hold for 160 ms, drive through release, then recover.
// The receiver gives ground under the catch before starting the next wind-up.
func throwBeat(i int, t float64, solo bool) (load, drive, catch, ready float64) {
	for j := 0; j < 4; j++ {
		u := t - float64(j)*tossPeriod
		if solo || j%2 == i {
			load += ease((u-.04)/.37) - ease((u-.57)/.19)
			drive += beat(u, .57, .805, 1.36)
		}
		if solo || j%2 != i {
			ready += beat(u, 1.19, 1.8, 2.01)
			catch += beat(u, 1.85, 2.0, tossPeriod)
		}
	}
	return
}
func flight(t float64, solo bool) (point, float64) { return trajectory(t, solo, bagPoint) }
func trajectory(t float64, solo bool, palm func(int, float64, bool) point) (point, float64) {
	j := min(3, int(t/tossPeriod))
	from, to := j%2, 1-j%2
	if solo {
		from, to = 0, 0
	}
	start := float64(j) * tossPeriod
	r := (t - start - release) / (catchTime - release)
	if r <= 0 {
		return palm(from, t, solo), 0
	}
	if r >= 1 {
		return palm(to, t, solo), 0
	}
	a, b := palm(from, start+release, solo), palm(to, start+catchTime, solo)
	p := a.to(b, r)
	peak := [...]float64{183, 218, 161, 232}[j]
	p.y -= 4 * peak * r * (1 - r)
	if solo {
		p.x += 52 * math.Sin(pi*r)
	}
	return p, 2 * pi * r * (1 - 2*float64(from))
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

// The throw is an underarm arc. At full load the palm is behind the hip.
// Keep the ball cupped on the same palm right up to the release frame.
func thrower(i int, t float64, solo bool) stancePose {
	load, drive, give, ready := throwBeat(i, t, solo)
	a := stancePose{}
	a.hip = point{-29*load + 33*drive - 19*give + 8*ready, -103 + 23*load + 21*give - 8*drive}
	a.lean = -.12*load + .2*drive - .08*give + .1*ready
	a.back = point{-42, -19 - 17*drive}
	a.backAngle = .44 * drive
	a.front = point{38 + 39*drive, -19 - 13*math.Sin(pi*drive)}
	a.gaze = .13*load - .12*drive - .12*ready
	behind := point{-116, -110}
	waiting := point{61, -140}
	a.hand = waiting.to(behind, load)
	a.hand.y += 53 * math.Sin(pi*load)
	a.hand = a.hand.to(point{127, -248}, drive)
	a.hand.y += (1 - math.Sin(pi*load)) * 65 * math.Sin(pi*drive)
	a.hand = a.hand.to(point{107, -183}, ready).to(point{56, -120}, give)
	a.free = point{72 + 22*ready - 27*drive, -170 - 25*load - 26*ready + 45*drive + 31*give}
	a.open = clamp(ready + drive)
	return a
}
func bagPoint(i int, t float64, solo bool) point {
	a := thrower(i, t, solo)
	x := 163.
	if solo {
		x = 338
	}
	if i == 1 {
		x = W - x
	}
	return a.world(a.hand.add(point{16, -12}), x, 1-2*float64(i))
}
func (s *Stage) toss(im *image.RGBA, c *gg.Context, t float64) {
	solo := len(s.Cast) == 1
	socket := func(i int, t float64, solo bool) point { b := bagPoint(i, t, solo); b.x += s.offset(i); return b }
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
		for n := 0; n < 3; n++ {
			x := b.x - d*(20-float64(n)*6)
			line(c, seam, 7, x, b.y+19, x+d*2, b.y+12)
			line(c, skin, 5, x, b.y+19, x+d*2, b.y+12)
		}
	}
}
