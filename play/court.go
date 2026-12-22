package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func (s *Stage) offset(i int) float64 {
	extra := float64(max(W, s.width) - W)
	if len(s.Cast) == 1 {
		return extra / 2
	}
	return float64(i) * extra
}
func period(k int) float64 {
	switch k {
	case Badminton:
		return 1.16
	case Football:
		return 1.32
	}
	return 1.48
}

func (s *Stage) origin(i int) (x, d float64) {
	d = 1. - 2*float64(i)
	x = 163
	if len(s.Cast) == 1 {
		x = 338
	}
	if i == 1 {
		x = W - x
	}
	return x + s.offset(i), d
}
func (s *Stage) player(c *gg.Context, i int, a stancePose) {
	x, d := s.origin(i)
	for _, foot := range []point{a.front, a.back} {
		weight := ease((foot.y + 78) / 59)
		c.SetRGBA(.2, .13, .09, .046+.13*weight)
		c.DrawEllipse(x+d*(foot.x+6), ground+1, 31+13*weight, 6+3*weight)
		c.Fill()
	}
	c.Push()
	c.Translate(x, ground)
	c.Scale(d, 1)
	a.draw(c, s.costumes[i], s.Kind)
	c.Pop()
}
func (a stancePose) racketHead() point { return a.free.add(point{110, 0}.turn(a.bat)) }

// Time is relative to contact. Forehand preparation, a high return and
// follow-through use one continuous shoulder/elbow/wrist chain.
func badminton(u float64) stancePose {
	wind := beat(u, -.59, -.23, 0)
	hit := beat(u, -.23, 0, .30)
	follow := beat(u, 0, .24, .62)
	rise := beat(u, -.17, .01, .25)
	a := stancePose{hip: point{-15*wind + 10*hit + 17*follow, -121 + 10*wind - 19*rise + 10*follow},
		lean: -.12*wind + .08*hit + .13*follow, gaze: -.1 - .12*wind + .16*follow}
	a.back = point{-25, -19 - 31*rise - 12*follow}
	a.backAngle = .73*rise + .67*follow + .22*wind
	a.back.x += 12*rise + 16*follow
	a.back.y -= 6 * wind
	a.front = point{42, -19 - 15*rise}
	a.arms(-8+38*wind-50*hit-29*follow, 78+31*wind-113*hit-67*follow,
		24+59*wind+76*hit+11*follow, 97+53*wind+22*hit-26*follow)
	// Lead with the elbow. Cock the racket above the wrist first,
	// then snap through contact and let it decelerate across the body.
	a.bat = -1.18 - .73*wind + .37*hit + 1.51*follow
	a.bat += 4.3 * u * (1 - ease(math.Abs(u)/.18))
	a.open = .24 + .66*hit
	return a
}

// Transfer weight before lifting the knee. The lower leg trails, taps the
// base on the instep, then folds back underneath before the foot settles.
func featherKick(u float64) stancePose {
	load := beat(u, -.68, -.36, -.10)
	shift := ease((u+.62)/.46) - ease((u-.20)/.43)
	lift := beat(u, -.36, .055, .46)
	tap := beat(u, -.13, .073, .31)
	balance := beat(u, -.47, .01, .56)
	recover := beat(u, .18, .43, .68)
	a := stancePose{hip: point{-5 - 22*shift, -123 + 8*load - 5*lift + 8*recover},
		lean: .11*load - .065*lift + .07*recover, gaze: .12 + .19*balance - .17*recover}
	a.back = point{-32, -19}
	a.front = point{30, -19}
	a.swingLeg(lift, 118, -12+47*tap, 10-35*tap)
	// Open the arms as the body settles over the planted foot.
	a.arms(-13-55*balance+13*load, 15-61*balance+30*load, 16+8*balance, 48+77*balance)
	a.open = .21 + .72*balance
	return a
}

// The thigh starts forward while the heel is still drawn back. Let the
// shin catch up through the strike, with the toe pointed into the pass.
func footballKick(u float64) stancePose {
	// Meet the pass near the end of knee extension. Contacting it
	// earlier lets the toe overtake a low pass during follow-through.
	u += .065 * beat(u, -.47, 0, .18)
	wind := beat(u, -.54, -.235, 0)
	swing := beat(u, -.235, .12, .54)
	whip := beat(u, -.176, .113, .52)
	lift := ease((u+.54)/.305) - ease((u-.13)/.41)
	a := stancePose{hip: point{-5 - 10*wind + 4*swing, -121 - 6*swing},
		lean: .18*wind - .13*swing, gaze: .26 - .14*whip}
	a.back = point{-24, -19}
	a.front = point{36, -19}
	a.swingLeg(lift, -10+100*swing+45*beat(u, -.54, -.435, -.30)+28*beat(u, .23, .42, .54), -73+132*whip, (50-93*whip)*lift)
	a.arms(-21+61*wind-46*swing, 41+71*wind-83*swing, 15-54*wind+38*swing, 63-76*wind+35*swing)
	a.open = .19 + .55*wind + .48*swing
	return a
}
func (s *Stage) shot(i int, t float64) (stancePose, point) {
	x, d := s.origin(i)
	span := period(s.Kind)
	cycle := span * float64(len(s.Cast))
	u := math.Remainder(t-float64(i)*span, cycle)
	if len(s.Cast) == 1 {
		u *= 1.14
	}
	var a stancePose
	var contact point
	switch s.Kind {
	case Badminton:
		a = badminton(u)
		contact = a.racketHead()
	case Jianzi:
		a = featherKick(u)
		contact = a.front.add(point{23, -19}.turn(a.frontAngle))
	case Football:
		a = footballKick(u)
		contact = a.front.add(point{68, -4})
	}
	// Shift the weight while tracking the other player’s return.
	rest := ease((math.Abs(u) - .4) / .24)
	breath := rest * (-4 + .95*math.Cos(2*pi*t/span))
	a.hip.y += breath
	a.nearElbow.y += breath
	a.farElbow.y += breath
	a.hand.y += breath
	a.free.y += breath
	if s.Kind == Football {
		a.gaze -= rest * .09 * math.Sin(pi*math.Abs(u)/span)
	} else {
		a.gaze -= rest * (.11 + .18*math.Sin(pi*math.Abs(u)/span))
	}
	return a, a.world(contact, x, d)
}
func racket(c *gg.Context, hand, tip point) {
	c.Push()
	defer c.Pop()
	c.Translate(hand.x, hand.y)
	c.Rotate(math.Atan2(tip.y-hand.y, tip.x-hand.x))
	line(c, "#284D5D", 7, 0, 0, 80, 0)
	line(c, "#98D6D0", 2.3, 18, -1, 82, -1)
	for _, side := range []float64{-1, 1} {
		line(c, "#366471", 4, 62, 0, 78, side*12)
	}
	bar(c, coral, 10, -6, 0, 27, 0)
	oval(c, "#294455", 110, 0, 45, 34)
	oval(c, "#49BFB4", 110, 0, 42, 31)
	oval(c, "#E9FAF9", 110, 0, 37, 26)
	for j := -4; j <= 4; j++ {
		v := float64(j) * .2
		w := math.Sqrt(1 - v*v)
		line(c, "#85B8BE", 1.25, 110+37*v, -26*w, 110+37*v, 26*w)
		line(c, "#85B8BE", 1.25, 110-37*w, 26*v, 110+37*w, 26*v)
	}
}
func shuttle(c *gg.Context, k int, p point, a float64) {
	c.Push()
	defer c.Pop()
	c.Translate(p.x, p.y)
	c.Rotate(a)
	if k == Football {
		dot(c, "#31475D", 0, 0, 33)
		dot(c, "#B7CCD4", 0, 0, 30.5)
		dot(c, "#FFFBEF", -2.5, -3, 27.5)
		for j := 0; j < 5; j++ {
			c.Rotate(2 * pi / 5)
			line(c, "#39546A", 1.75, 0, -6, 0, -27)
			line(c, "#39546A", 1.6, 0, -25, 15, -22)
			line(c, "#39546A", 1.6, 0, -25, -15, -22)
			c.DrawRegularPolygon(5, 0, -24, 7, 0)
			c.SetHexColor("#233F58")
			c.Fill()
		}
		c.DrawRegularPolygon(5, 0, 0, 12, 0)
		c.Fill()
		return
	}
	if k == Jianzi {
		for j, col := range []string{"#299E92", "#FFB839", "#CA4347", "#F36E50"} {
			c.Push()
			c.Rotate((float64(j) - 1.5) * .22)
			l := []float64{56, 67, 54, 47}[j]
			c.MoveTo(0, -7)
			c.CubicTo(-14, -26, -10, -l+8, 1, -l)
			c.CubicTo(7, -l+6, 13, -24, 0, -7)
			c.SetHexColor(col)
			c.Fill()
			line(c, milk, 1.3, 0, -6, 1, -l+4)
			for j := 0; j < 4; j++ {
				y := -l*.35 - float64(j)*5
				line(c, milk, 1, -5, y-5, 0, y)
				line(c, milk, 1, 0, y, 6, y-7)
			}
			c.Pop()
		}
		line(c, "#823E30", 12, 0, -14, 0, -1)
		for i, col := range []string{ink, gold, coral} {
			y := -float64(i) * 4
			oval(c, ink, 0, y, 15, 4.6)
			oval(c, col, 0, y-1, 13.5, 3.4)
		}
		return
	}
	for j := -3; j <= 3; j++ {
		c.Push()
		c.Rotate(float64(j) * .153)
		oval(c, "#75A6B7", 0, -36, 5, 16)
		oval(c, "#FFFEF2", 0, -36, 4.25, 15)
		line(c, "#9FBDC1", 1.65, 0, 0, 0, -45)
		c.Pop()
	}
	line(c, teal, 4, -13, -23, 13, -23)
	dot(c, ink, 0, 0, 11)
	dot(c, milk, 0, 0, 9)
	line(c, coral, 5, -9, -6, 9, -6)
}

// Air drag and turf friction slow the horizontal pass after contact.
func passFraction(k int, u float64) float64 {
	switch k {
	case Badminton:
		return u * (1.55 - .55*u)
	case Football:
		return u * (1.64 - .64*u)
	}
	return u
}
func (s *Stage) court(t float64) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, max(W, s.width), H))
	c := gg.NewContextForRGBA(im)
	if s.Kind == Bag {
		s.toss(im, c, t)
		return im
	}
	span := period(s.Kind)
	// Show the backswing before the first strike. Begin on the last
	// incoming shot so the cycle wraps without an extra wait.
	t = math.Mod(t+span*6-.54, span*6)
	j := int(t / span)
	u := t/span - float64(j)
	from, to := j%len(s.Cast), (j+1)%len(s.Cast)
	_, a := s.shot(from, float64(j)*span)
	_, b := s.shot(to, float64(j+1)*span)
	for i := range s.Cast {
		pose, _ := s.shot(i, t)
		s.player(c, i, pose)
	}
	dx := b.x - a.x
	r := passFraction(s.Kind, u)
	p := a.to(b, r)
	if len(s.Cast) == 1 {
		p.x += 152 * math.Sin(pi*u)
		dx = 152 * pi * math.Cos(pi*u)
	}
	peak := float64(225 + 26*(j%3))
	angle := .24 * math.Sin(2*pi*u)
	switch s.Kind {
	case Badminton:
		peak = 83 + float64(j%3)*13
		if len(s.Cast) > 1 {
			dx *= 1.55 - 1.1*u
		}
		angle = math.Atan2(-dx, 4*peak*(2*u-1))
	case Football:
		peak = 48 + float64(j%3)*41
		angle = (p.x - a.x) / 33
		if j%3 == 0 {
			// A lower pass travels in two arcs, losing energy on the bounce.
			const bounce = .56
			const turf = ground - 33
			if u < bounce {
				p.y = mix(a.y, turf, u/bounce) - 740*u*(bounce-u)
			} else {
				p.y = mix(turf, b.y, (u-bounce)/(1-bounce)) - 740*(u-bounce)*(1-u)
			}
			peak = 0
		}
	}
	p.y -= 4 * peak * u * (1 - u)
	shade(c, p.x, 520, 13+p.y/24)
	shuttle(c, s.Kind, p, angle)
	return im
}
