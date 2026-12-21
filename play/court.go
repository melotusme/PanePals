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
	shade(c, x, ground+2, 92)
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
	a.arms(-14+31*wind-38*hit-22*follow, 58+29*wind-83*hit-53*follow,
		36+58*wind+57*hit+6*follow, 88+54*wind+23*hit-28*follow)
	a.bat = -1.08 - .69*wind + .30*hit + 1.30*follow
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
	a.swingLeg(lift, 114, -9+40*tap, 10-28*tap)
	a.arms(-18-39*balance+9*load, 40-74*balance+14*load, 22-27*balance, 82+34*balance)
	return a
}

// The thigh starts forward while the heel is still drawn back. Let the
// shin catch up through the strike, with the toe pointed into the pass.
func footballKick(u float64) stancePose {
	wind := beat(u, -.54, -.235, 0)
	swing := beat(u, -.235, .12, .54)
	whip := beat(u, -.176, .113, .52)
	lift := ease((u+.54)/.305) - ease((u-.13)/.41)
	a := stancePose{hip: point{-5 - 10*wind + 4*swing, -121 - 6*swing},
		lean: .18*wind - .13*swing, gaze: .26 - .14*whip}
	a.back = point{-24, -19}
	a.front = point{36, -19}
	a.swingLeg(lift, -10+100*swing+45*beat(u, -.54, -.435, -.30)+28*beat(u, .23, .42, .54), -73+132*whip, (50-93*whip)*lift)
	a.arms(-44+61*wind-10*swing, 3+84*wind-32*swing, 32-56*wind+13*swing, 84-62*wind+14*swing)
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
		contact = a.front.add(point{20, -18}.turn(a.frontAngle))
	case Football:
		a = footballKick(u)
		contact = a.front.add(point{68, -4})
	}
	// Shift the weight while tracking the other player’s return.
	rest := ease((math.Abs(u) - .4) / .24)
	breath := rest * 1.6 * math.Cos(2*pi*t/span)
	a.hip.y += breath
	a.nearElbow.y += breath
	a.farElbow.y += breath
	a.hand.y += breath
	a.free.y += breath
	a.gaze -= rest * .14 * math.Sin(pi*math.Abs(u)/span)
	return a, a.world(contact, x, d)
}
func racket(c *gg.Context, hand, tip point) {
	c.Push()
	defer c.Pop()
	c.Translate(hand.x, hand.y)
	c.Rotate(math.Atan2(tip.y-hand.y, tip.x-hand.x))
	bar(c, foam, 7, 0, 0, 82, 0)
	bar(c, coral, 10, -6, 0, 27, 0)
	oval(c, ink, 110, 0, 46, 35)
	oval(c, teal, 110, 0, 42, 31)
	oval(c, "#E9FAF9", 110, 0, 37, 26)
	for j := -3; j <= 3; j++ {
		v := float64(j) * .25
		w := math.Sqrt(1 - v*v)
		line(c, "#7DBCC2", 1.6, 110+37*v, -26*w, 110+37*v, 26*w)
		line(c, "#7DBCC2", 1.6, 110-37*w, 26*v, 110+37*w, 26*v)
	}
}
func shuttle(c *gg.Context, k int, p point, a float64) {
	c.Push()
	defer c.Pop()
	c.Translate(p.x, p.y)
	c.Rotate(a)
	if k == Football {
		dot(c, ink, 0, 0, 33)
		dot(c, milk, 0, 0, 29)
		for j := 0; j < 5; j++ {
			c.Rotate(2 * pi / 5)
			line(c, ink, 2, 0, -6, 0, -27)
			c.DrawRegularPolygon(5, 0, -24, 7, 0)
			c.SetHexColor("#233F58")
			c.Fill()
		}
		c.DrawRegularPolygon(5, 0, 0, 12, 0)
		c.Fill()
		return
	}
	if k == Jianzi {
		for j := -1; j <= 1; j++ {
			c.Push()
			c.Rotate(float64(j) * .36)
			oval(c, []string{teal, gold, coral}[j+1], 0, -32, 10, 30)
			line(c, milk, 2, 0, -3, 0, -51)
			c.Pop()
		}
		bar(c, lemon, 8, -12, -5, 12, -5)
		bar(c, coral, 7, -12, 2, 12, 2)
		return
	}
	shape(c, milk, 3, -8, 0, -24, -43, 24, -43, 8, 0)
	for j := -2; j <= 2; j++ {
		v := float64(j)
		line(c, "#7BAABC", 2, 3*v, 0, 10*v, -42)
	}
	line(c, teal, 5, -15, -21, 15, -21)
	dot(c, ink, 0, 0, 12)
	dot(c, gold, 0, 0, 9)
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
	r := u
	if s.Kind == Badminton {
		r = u * (1.55 - .55*u)
	}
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
