package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func meadow(c *gg.Context) {
	shade(c, 432, 516, 359)
	for _, x := range []float64{92, 744} {
		grass(c, x, 513)
	}
	for i := 0; i < 3; i++ {
		x := float64(i) * 28
		bloom(c, 132+x, 517-6*math.Sin(x), 9+float64(i), x, milk)
		bloom(c, 710-x, 521-6*math.Cos(x), 10, x, lemon)
	}
	for i := 0; i < 24; i++ {
		x := 125 + float64(i)*26
		y := 534 + 5*math.Sin(x)
		line(c, []string{foam, teal, lemon}[i%3], 5, x, y, x+8, y-2)
	}
}

func (s *Stage) kite(im *image.RGBA, c *gg.Context, t float64) {
	// A low launch, a dip in the breeze and a climb. Wind reaches the
	// trailing ribbons progressively later than it reaches the sail.
	gust := math.Sin(2.7 * t)
	lift := ease((t-.45)/1.84) - .43*beat(t, 2.52, 3.59, 4.74)
	sail := point{699 + 59*math.Sin(t*1.57) + 13*gust, 282 - 171*lift + 23*gust}
	// A second delayed gust moves the bows and the folds of the sail.
	roll := .31 + .19*math.Sin(t*2-.45)
	var helper pose
	partnerFrame := 4
	if len(s.Cast) > 1 {
		// Lift the kite from the second player's outstretched hand. They
		// take two short runs after it and jump when the line goes taut.
		run := ease((t-2.25)/1.5) + .72*ease((t-4)/1.1)
		hop := beat(t, 3.54, 3.85, 4.2) + beat(t, 5.12, 5.54, 6.01)
		helper = pose{foot: point{563 + 87*run, 510 - 81*hop}, height: 249, dir: 1, tilt: .048 * gust, nod: -.055 * lift}
		n := 4
		switch {
		case t < 2.25:
			helper.dir = -1
			helper.tilt = -.093 * beat(t, 0, .52, 1.18)
			held := helper.local(-113, -235).add(point{0, -98}.turn(roll))
			if s.Cast[1][Scoop] != nil {
				n = Scoop + 3
				helper.dir = 1
				helper.height = 304
				held = helper.mark(275, 185).add(point{0, -98}.turn(roll))
			}
			sail = held.to(sail, ease((t-.48)/1.77))
		case hop > 0:
			n = 16
			if s.Cast[1][Scoop] != nil {
				n = Scoop + 6
				helper.height = 279
			}
		case t >= 6.01:
			n = 3 + int(t*3)%2
		default:
			n = 9 + int(run*11)%6
			helper.foot.y -= 9 * math.Pow(math.Sin(pi*run*4), 2)
		}
		// Keep the runner clear of the ribbons as the kite dips.
		helper.foot.x -= 94 * ease((t-1.1)/1.2)
		partnerFrame = n
	}
	tail := sail.add(point{0, 98}.turn(roll))
	for j := 1; j <= 14; j++ {
		a := float64(j)
		angle := -.36 + .45*math.Sin(3.9*t-.49*a)
		next := tail.add(point{-10 * math.Sin(angle), 9 * math.Cos(angle)})
		line(c, ink, 3, tail.x, tail.y, next.x, next.y)
		if j%4 == 1 {
			c.Push()
			c.Translate(next.x, next.y)
			c.Rotate(angle)
			col := []string{foam, coral, gold, foam}[j/4]
			shape(c, col, 3, -14, -9, 0, 0, 14, -9, 14, 9, 0, 0, -14, 9)
			c.Pop()
		}
		tail = next
	}
	// The spool is attached to the leading hand. The line hangs slack
	// during the dip and straightens under tension.
	stride := ease(t/2.72) + .62*ease((t-4)/2.4)
	x := 163 + 155*stride
	if len(s.Cast) == 1 {
		x += 31
	}
	p := pose{foot: point{x, 514 - 10*math.Pow(math.Sin(6*pi*stride), 2)}, height: 281, dir: 1, tilt: -.07*lift + .048*gust, nod: -.097 * lift, reach: point{5, -15 * lift}}
	n := 13
	p.plant = 1
	if t < 2.5 || (t > 4 && t < 6.25) {
		n = 9 + int(stride*10)%6
		p.plant = 0
	}
	hand := p.wrist(79, -168)
	if n == 11 || n == 14 {
		hand = p.wrist(80, -196)
	}
	if n == 12 {
		hand = p.wrist(95, -200)
	}
	if n == 13 && p.plant == 1 && s.Cast[0][Scoop] != nil {
		n = Scoop + 9
		p = pinned(x, 514, 314, 1, -.068*lift+.035*gust, 175, 343)
		hand = p.mark(273, 98)
	}
	contact(c, point{x, 516}, 71, 10, 0, .28)
	c.SetHexColor(ink)
	c.SetLineWidth(2.7)
	c.MoveTo(hand.x, hand.y)
	c.QuadraticTo((hand.x+sail.x)/2, (hand.y+sail.y)/2+82-61*lift, sail.x, sail.y)
	c.Stroke()
	p.paint(im, s.Cast[0][n])
	if n != Scoop+9 {
		c.Push()
		c.Translate(hand.x+13, hand.y)
		c.Rotate(.4 + .16*gust)
		bar(c, lemon, 12, 0, -14, 0, 14)
		for _, y := range []float64{-15, 15} {
			bar(c, teal, 5, -9, y, 9, y)
		}
		c.Pop()
	}
	c.Push()
	c.Translate(sail.x, sail.y)
	c.Rotate(roll)
	shape(c, coral, 6, 0, -70, 76, 0, 0, 100, -76, 0)
	shape(c, foam, 3, 0, -70, 76, 0, 0, 0, 0, 100, -76, 0, 0, 0)
	line(c, milk, 4, 0, -66, 0, 94)
	line(c, milk, 4, -72, 0, 72, 0)
	for _, side := range []float64{-1, 1} {
		dot(c, ink, side*24, -12, 5)
		oval(c, "#FFBC8A", side*31, 5, 8, 5)
	}
	c.SetHexColor(ink)
	c.SetLineWidth(4)
	c.DrawArc(0, 7, 14, .2, pi-.2)
	c.Stroke()
	bolt(c, 0, 0)
	c.Pop()
	if len(s.Cast) > 1 {
		helper.paint(im, s.Cast[1][partnerFrame])
	}
}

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
			drive += beat(u, .57, .84, 1.36)
		}
		if solo || j%2 != i {
			ready += beat(u, 1.19, 1.8, 2.01)
			catch += beat(u, 1.85, 2.0, tossPeriod)
		}
	}
	return
}
func catcher(i int, t float64, solo bool) pose {
	d := 1. - 2*float64(i)
	x := 432 - 248*d
	if solo {
		x = 370
	}
	l, v, c, r := throwBeat(i, t, solo)
	return pose{foot: point{x + d*(-39*l+51*v-28*c+17*r), 514 - 8*v}, height: 302, dir: d,
		tilt: -.155*l + .135*v + .045*r - .09*c, nod: .05 * (l - v - r), bend: .23*l + .2*c + .06*r, reach: point{9 * (v - l), -9 * (v + r)}}
}
func bagPoint(i int, t float64, solo bool) point {
	p := catcher(i, t, solo)
	l, v, _, _ := throwBeat(i, t, solo)
	return p.wrist(104-194*l-6*v, -177+45*l-142*ease((v-.40)/.50))
}
func tossPose(i int, t float64, solo bool) (pose, int, point) {
	p := catcher(i, t, solo)
	l, v, _, _ := throwBeat(i, t, solo)
	n := Climb + 10
	if l > .57 {
		n = Climb + 8
	} else if v > .68 {
		n = Climb + 11
	}
	p.height = 365
	p.foot.y += 11
	p.tilt *= .56
	p.bend *= .55
	// Lead with the hips. The hand swings low past the waist before
	// accelerating upward to the fingertips, clear of the face.
	lift := ease((v - .41) / .54)
	hand := point{267 - 190*l + 43*lift, 157 + 69*l + 105*l*(1-l) - 101*lift}
	return p, n, p.mark(hand.x, hand.y)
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
func (s *Stage) toss(im *image.RGBA, c *gg.Context, t float64) {
	solo := len(s.Cast) == 1
	socket := func(i int, t float64, solo bool) point {
		var b point
		if s.Cast[i][Climb] != nil {
			_, _, b = tossPose(i, t, solo)
		} else {
			b = bagPoint(i, t, solo)
		}
		b.x += s.offset(i)
		return b
	}
	b, angle := trajectory(t, solo, socket)
	shade(c, b.x, 512, 15+b.y/20)
	for i, f := range s.Cast {
		p, n := catcher(i, t, solo), 13
		if f[Climb] != nil {
			p, n, _ = tossPose(i, t, solo)
		} else if l, v, _, _ := throwBeat(i, t, solo); l > .5 {
			n = 10
		} else if v > .65 {
			n = 16
		}
		p.foot.x += s.offset(i)
		contact(c, point{p.foot.x, 514}, 84, 12, 0, .33)
		p.paint(im, f[n])
	}
	u := math.Mod(t, tossPeriod) - release
	if u > 0 && u < .17 {
		for j := 1; j <= 3; j++ {
			a, _ := trajectory(t-min(u, .032*float64(j)), solo, socket)
			dot(c, []string{coral, gold, lemon}[j-1], a.x, a.y, float64(13-3*j)*(1-u/.17))
		}
	}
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
