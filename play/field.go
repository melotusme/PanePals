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

const tossPeriod = 1.84
const release = .53
const catchTime = 1.52

// The receiver settles the catch and loads the next throw. The contact
// point, release and catch all use the same wrist in the side-on pose.
func catcher(i int, t float64, solo bool) pose {
	d := 1. - 2*float64(i)
	x := 432 - 234*d
	if solo {
		x = 370
	}
	load, throw, ready, catch := 0., 0., 0., 0.
	for j := 0; j < 4; j++ {
		u := t - float64(j)*tossPeriod
		if solo || j%2 == i {
			load += beat(u, .01, .29, .51)
			throw += beat(u, .27, .54, .96)
		}
		if solo || j%2 != i {
			ready += beat(u, .83, 1.38, 1.68)
			catch += beat(u, 1.46, 1.66, 1.98)
		}
	}
	// Step towards a short throw, then recover the original stance.
	step := beat(t, 4.29, 5.19, 5.94)
	if !solo && i == 1 {
		x -= 50 * step
	}
	track := beat(math.Mod(t, tossPeriod), release, 1.03, catchTime)
	return pose{plant: 1 - throw, foot: point{x, 514}, height: 302, dir: d, tilt: .02 - .11*load + .146*throw + .074*ready - .06*catch,
		nod: -.12*track - .095*ready - .07*throw + .04*math.Sin(5*t+float64(i)), bend: .65*load + .48*catch + .12*ready,
		reach: point{11*throw + 7*ready, -29*throw - 16*ready + 9*load + 8*catch}}
}
func bagPoint(i int, t float64, solo bool) point {
	return catcher(i, t, solo).wrist(93, -174)
}
func tossPose(i int, t float64, solo bool) (pose, int, point) {
	p := catcher(i, t, solo)
	p.plant = 0
	p.height = 356
	p.foot.y += 12
	p.tilt *= .48
	p.bend *= .58
	n := Climb + 10
	// Launch from open hands, then step through into the high follow-through.
	for j := 0; j < 4; j++ {
		u := t - float64(j)*tossPeriod
		if (solo || j%2 == i) && u > release+.055 && u < 1.04 {
			n = Climb + 11
			p.bend = 0
			p.foot.y -= 14 * beat(u, .58, .76, 1.04)
		}
	}
	return p, n, p.wrist(89, -214)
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
	peak := [...]float64{183, 225, 149, 247}[j]
	p.y -= 4 * peak * r * (1 - r)
	if solo {
		p.x += 52 * math.Sin(pi*r)
	}
	return p, 2 * pi * r * (1 - 2*float64(from))
}
func (s *Stage) toss(im *image.RGBA, c *gg.Context, t float64) {
	solo := len(s.Cast) == 1
	socket := func(i int, t float64, solo bool) point {
		if s.Cast[i][Climb] == nil {
			return bagPoint(i, t, solo)
		}
		_, _, p := tossPose(i, t, solo)
		return p
	}
	b, angle := trajectory(t, solo, socket)
	shade(c, b.x, 507, 15+b.y/20)
	for i, f := range s.Cast {
		p := catcher(i, t, solo)
		n := 13
		if i == 1 && !solo && ((t > 4.31 && t < 4.93) || (t > 5.71 && t < 5.94)) {
			n = 10
		}
		if f[Climb] != nil {
			p, n, _ = tossPose(i, t, solo)
		}
		contact(c, point{p.foot.x, 514}, 84, 12, 0, .33)
		p.paint(im, f[n])
	}
	c.Push()
	c.Translate(b.x, b.y)
	c.Rotate(angle - .18)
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
