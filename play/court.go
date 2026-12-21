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

// Use the same joint for drawing the equipment and computing the endpoints
// of each flight. Angles are local to the player, including the return shot.
func (s *Stage) strike(i int, t float64) (pose, int, point, point) {
	d := 1. - 2*float64(i)
	x := 432 - 284*d + s.offset(i)
	if len(s.Cast) == 1 {
		x = 340 + s.offset(i)
	}
	span := period(s.Kind)
	phase := t / span
	if len(s.Cast) == 2 {
		phase = (phase - float64(i)) / 2
	}
	u := (phase - math.Round(phase)) * span
	if len(s.Cast) == 2 {
		u *= 2
	}
	wind := beat(u, -.48, -.21, -.02)
	snap := beat(u, -.19, .035, .37)
	settle := beat(u, .13, .33, .53)
	p := pose{dir: d, height: 336, foot: point{x + d*(35*snap-18*wind), 524}, bend: .19*wind + .13*settle, tilt: -.07*wind + .075*snap, nod: .05 * math.Cos(4*t)}
	n := 12
	extra := s.Cast[i][Climb] != nil
	if extra {
		n = Climb + 10
	}
	if s.Kind == Badminton {
		p.foot.y -= 43 * beat(u, -.22, 0, .24)
		p.reach = point{8 * snap, -9 * wind}
		p.nod = .045 * math.Cos(2*pi*phase)
		hand := p.local(78, -191)
		if extra {
			hand = p.wrist(68, -198)
		}
		a := -.86 - .54*wind + .47*snap + .92*beat(u, .035, .19, .52)
		tip := hand.add(point{d * 110 * math.Cos(a), 110 * math.Sin(a)})
		return p, n, hand, tip
	}
	// Raise the knee before extending the leading foot, then land on both feet.
	p.tilt = .09*wind - .095*snap
	toe := p.local(111, -56)
	if extra {
		// Move the weight to the support leg before lifting the knee.
		n = Climb + 2
		transfer := ease((u+.57)/.29) - ease((u-.32)/.26)
		x -= d * 12 * transfer
		if u > -.29 && u < .32 {
			n = Climb + 1
		}
		p = pinned(x+d*(16*snap-8*wind), 516, 357, d, p.tilt, 120, 341)
		p.nod = .05 * math.Cos(2*pi*phase)
		p.bend = .13*wind + .09*settle
		if n == Climb+1 {
			p.shin = .63 * beat(u, -.18, .04, .29)
			if s.Kind == Football {
				p.shin *= 1.28
			}
			shoe := edge(s.Cast[i][n], 188, 273, 258, 313, true, point{235, 290})
			shoe = point{223, 235}.add(point{shoe.x - 223, shoe.y - 235}.turn(-p.shin))
			toe = p.mark(shoe.x, shoe.y)
		}
	}
	if s.Kind == Football {
		toe = toe.add(point{d * 31, 4})
	} else {
		toe.y -= 9
	}
	return p, n, point{}, toe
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
	j := int(t / span)
	u := t/span - float64(j)
	from, to := j%len(s.Cast), (j+1)%len(s.Cast)
	_, _, _, a := s.strike(from, float64(j)*span)
	_, _, _, b := s.strike(to, float64(j+1)*span)
	for i, f := range s.Cast {
		p, n, hand, tip := s.strike(i, t)
		contact(c, point{p.foot.x, 519}, 87, 11, 0, .31)
		p.paint(im, f[n])
		if s.Kind == Badminton {
			racket(c, hand, tip)
		}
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
	peak := float64(249 + 31*(j%3))
	angle := .24 * math.Sin(2*pi*u)
	switch s.Kind {
	case Badminton:
		peak = 128 + float64(j%3)*19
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
			const turf = 520 - 33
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
