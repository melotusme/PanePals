package play

import (
	"github.com/fogleman/gg"
	"image"
	"math"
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
func (a stancePose) racketHead() point { return a.hand.add(point{110, 0}.turn(a.bat)) }

// Time is relative to contact. Forehand preparation, a high return and
// follow-through use one continuous shoulder/elbow/wrist chain.
func badminton(u float64) stancePose {
	wind := beat(u, -.56, -.22, 0)
	hit := beat(u, -.22, 0, .32)
	follow := beat(u, 0, .24, .62)
	rise := beat(u, -.13, .01, .24)
	a := stancePose{hip: point{-21*wind + 24*hit + 28*follow, -102 + 20*wind - 22*rise + 17*follow},
		lean: -.15*wind + .08*hit + .16*follow, gaze: -.15 - .16*wind + .14*follow}
	a.back = point{-41, -19 - 33*rise - 15*follow}
	a.backAngle = .37*rise + .42*follow
	a.front = point{46 + 27*hit + 33*follow, -19 - 17*rise}
	a.hand = point{97 - 34*wind + 24*hit + 14*follow, -186 - 39*wind - 67*hit + 62*follow}
	a.free = point{46 + 7*wind - 109*hit - 77*follow, -119 - 23*wind + 8*hit - 20*follow}
	a.bat = -.97 - .65*wind + .28*hit + 1.27*follow
	a.open = .2
	return a
}

// With the supporting foot planted, open the other knee to the side and
// lift the instep. The shoe stays almost flat beneath the feathered base.
func featherKick(u float64) stancePose {
	load := beat(u, -.63, -.36, -.12)
	knee := beat(u, -.42, -.08, .41)
	tap := beat(u, -.15, .06, .38)
	recover := beat(u, .18, .43, .65)
	a := stancePose{hip: point{-14 - 13*knee, -109 + 14*load + 9*recover - 5*tap},
		lean: -.09*knee + .09*load, gaze: .15 + .19*knee - .3*recover}
	a.back = point{-32, -19}
	a.front = point{27 + 25*knee + 26*tap, -19 - 49*knee - 41*tap}
	a.frontAngle = -.27*knee + .16*tap
	a.free = point{62 - 35*knee, -141 - 38*knee}
	a.hand = point{-72 - 67*knee, -127 - 56*knee + 18*load}
	a.open = .82
	return a
}

// Football uses a trailing heel, a forward swing through the ball and
// a long follow-through. Unlike the instep tap, the toe points down.
func footballKick(u float64) stancePose {
	wind := beat(u, -.58, -.23, 0)
	kick := beat(u, -.23, .092, .52)
	follow := beat(u, 0, .19, .52)
	a := stancePose{hip: point{-8 + 29*kick, -102 + 12*wind - 9*kick}, lean: .25*wind - .19*kick, gaze: .31 - .2*follow}
	a.back = point{-14, -19}
	a.front = point{36 - 107*wind + 68*kick, -19 - 62*wind - 19*kick - 41*follow}
	a.frontAngle = .82*wind + .15*kick - .4*follow
	a.free = point{74 + 33*wind - 33*kick, -124 - 40*wind - 52*kick}
	a.hand = point{-70 - 36*wind + 138*kick, -124 - 28*wind + 19*kick}
	a.open = .44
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
		contact = a.front.add(point{18, -13}.turn(a.frontAngle))
	case Football:
		a = footballKick(u)
		contact = a.front.add(point{69, 3}.turn(a.frontAngle))
	}
	// Shift the weight while tracking the other player’s return.
	rest := ease((math.Abs(u) - .4) / .24)
	a.hip.y += rest * 4 * math.Cos(2*pi*t/span)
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
