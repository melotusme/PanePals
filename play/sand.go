package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

const sandLight = "#FFE3A4"
const sandDark = "#D98C46"
const sandMid = "#F6BE71"

func shape(c *gg.Context, fill string, edge float64, points ...float64) {
	for i := 0; i < len(points); i += 2 {
		c.LineTo(points[i], points[i+1])
	}
	c.ClosePath()
	c.SetHexColor(fill)
	c.FillPreserve()
	c.SetHexColor(ink)
	c.SetLineWidth(edge)
	c.Stroke()
}

func sandbox(c, f *gg.Context) {
	shade(c, 435, 526, 364)
	oval(c, ink, 432, 477, 399, 73)
	oval(c, sandMid, 432, 477, 393, 68)
	oval(c, sandLight, 432, 464, 380, 52)
	for j := 0; j < 55; j++ {
		a := float64(j) * 2.4
		dot(c, sandDark, 432+340*math.Cos(a), 478+54*math.Sin(a), 2+float64(j%3))
	}
	// A striped pail and two little shells in the foreground.
	f.Push()
	f.Translate(112, 457)
	f.Rotate(-.16)
	f.SetHexColor(ink)
	f.SetLineWidth(6)
	f.DrawArc(0, -4, 31, pi, 2*pi)
	f.Stroke()
	shape(f, teal, 5, -40, 0, -30, 57, 30, 57, 40, 0)
	bar(f, foam, 10, -40, 0, 40, 0)
	line(f, milk, 5, -21, 15, -17, 44)
	star(f, 6, 31, 14, lemon)
	f.Pop()
	for i := 0; i < 2; i++ {
		x := 711 + float64(i)*39
		y := 502 - float64(i)*8
		for k := -2; k <= 2; k++ {
			a := float64(k) * .51
			bar(f, []string{coral, foam}[i], 7, x, y, x+21*math.Sin(a), y-21*math.Cos(a))
		}
	}
}

func tower(c *gg.Context, x, base, w, h float64, gate bool) {
	if h < 1 {
		return
	}
	c.Push()
	defer c.Pop()
	c.Translate(x, base)
	c.Scale(1, h/110)
	shape(c, sandMid, 5, -w, 0, -w+8, -90, w-8, -90, w, 0)
	line(c, sandLight, 6, -w+13, -13, -w+17, -81)
	line(c, sandDark, 9, w-13, -10, w-17, -84)
	a := w / 5
	shape(c, sandLight, 5, -w, -81, -w, -110, -3*a, -110, -3*a, -98, -a, -98, -a, -110, a, -110, a, -98, 3*a, -98, 3*a, -110, w, -110, w, -81)
	if gate {
		bar(c, sandDark, 38, 0, -20, 0, -41)
		for i := -1; i <= 1; i++ {
			line(c, ink, 3, float64(i)*10, -48, float64(i)*10, -8)
		}
	} else {
		bar(c, sandDark, 11, 0, -40, 0, -57)
	}
}
func pennant(c *gg.Context, x, y, t, grow float64) {
	if grow <= 0 {
		return
	}
	l := grow * 66
	bar(c, milk, 3, x, y, x, y-l)
	y -= l
	wave := math.Sin(7 * t)
	shape(c, coral, 4, x, y, x+28*grow, y-4*wave, x+59*grow, y+13+6*wave, x+27*grow, y+25-3*wave, x, y+28)
	bolt(c, x, y)
}

type shovelStroke struct {
	body         pose
	cell         int
	pivot        point
	angle, scoop float64
}

// Rotate around the centre of the grip, keeping the shaft inside both
// fists. Use the very same moving blade to release each grain of sand.
func (s *Stage) scoopAt(t, center float64, i int) shovelStroke {
	solo := len(s.Cast) == 1
	f := s.Cast[i]
	d := 1. - 2*float64(i)
	period := 1.08 * float64(len(s.Cast))
	u := t - 1.08*float64(i)
	// Six scoops. Give the partner time to pour before reaching in.
	r := 0.
	if u > 0 && t < 6.48 {
		r = math.Mod(u, period) / period
	}
	plunge := beat(r, .01, .22, .43)
	lift := beat(r, .24, .48, .9)
	tip := beat(r, .47, .61, .83)
	if !solo {
		plunge = beat(r, 0, .14, .29)
		lift = beat(r, .15, .31, .69)
		tip = beat(r, .3, .41, .59)
	}
	lean := plunge*.13 - lift*.066 + .025*math.Sin(4*t+float64(i))
	spot := center
	if s.Kind == Castle {
		spot -= 42 * d * ease((t-1.25)/2.7)
	}
	p := pose{foot: point{spot - 206*d, 464}, dir: d, height: 310, tilt: lean, nod: .09*plunge - .06*tip + .038*math.Sin(t*4-1)}
	p.scoop = point{13*plunge + 8*tip, -21*lift + 6*plunge}
	// Watch the other player pour, then take the next scoop.
	if !solo {
		p.nod += .076 * beat(r, .59, .8, .99)
	}
	n := 0
	if plunge > .93 {
		n = 1
	}
	if t > 7.14 {
		n = 3 + int(4*t+float64(i))%2
		p.dir = -d
		p.tilt = .07 * math.Sin(5*t+float64(i))
	}
	p = p.bounded()
	hand := p.local(66+p.scoop.x, -64+p.scoop.y)
	if f[Scoop] != nil {
		n = Scoop + 1
		if plunge > .36 {
			n = Scoop
		}
		if t > 6.98+float64(i)*.13 {
			n = Scoop + 2
		}
		if t > 7.42+float64(i)*.13 {
			n = Scoop + 3
		}
		p = pinned(spot-214*d, 469, 355, d, lean*.47, 174, 339)
		p.nod = .052*plunge - .063*tip + .04*math.Sin(4*t+float64(i))
		p.scoop = point{10*plunge + 9*tip, -29*lift + 10*plunge}
		p = p.bounded()
		hand = p.mark(229+p.scoop.x, 267+p.scoop.y)
		if n == Scoop {
			hand = p.mark(211, 314)
		}
	}
	angle := .11 + .35*plunge - .70*lift + .35*tip
	if n == Scoop {
		angle = .26 + .075*plunge
	}
	if r >= .52 || tip > .72 {
		lift = 0
	}
	return shovelStroke{p, n, hand, angle, lift}
}

func (s shovelStroke) load() point {
	v := point{104, -13}.turn(s.angle)
	v.x *= s.body.dir
	return s.pivot.add(v)
}

func (s *Stage) sand(im *image.RGBA, c *gg.Context, t float64) {
	castle := s.Kind == Castle
	solo := len(s.Cast) == 1
	center := 432.
	if solo {
		center = 495
	}
	finish := ease((t - 6.55) / .55)
	for i, f := range s.Cast {
		stroke := s.scoopAt(t, center, i)
		p, n, hand := stroke.body, stroke.cell, stroke.pivot
		d := 1. - 2*float64(i)
		if f[Scoop] != nil {
			contact(c, point{p.foot.x, 472}, 87, 11, 0, .31)
		}
		p.paint(im, f[n])
		if finish < 1 {
			angle := stroke.angle + .97*finish
			col := []string{coral, teal}[i]
			c.Push()
			c.Translate(hand.x, hand.y)
			c.Scale(d*(1-finish), 1-finish)
			c.Rotate(angle)
			bar(c, lemon, 8, -26, 0, 89, 0)
			bar(c, col, 8, -26, -9, -26, 9)
			shape(c, col, 4, 81, -8, 113, -16, 125, -8, 125, 8, 113, 16, 81, 8)
			line(c, milk, 3, 91, -4, 113, -9)
			if lift := stroke.scoop; lift > .16 {
				oval(c, sandMid, 104, -13, 16*lift, 9*lift)
			}
			c.Pop()
			// Both hands close over the handle; keep the blade in front.
			if f[Scoop] != nil {
				near, far := p.mark(209+p.scoop.x, 270+p.scoop.y), p.mark(248+p.scoop.x, 262+p.scoop.y)
				if n == Scoop {
					near, far = p.mark(198, 316), p.mark(227, 313)
				}
				p.fingers(im, f[n], far, 18)
				p.fingers(im, f[n], near, 20)
			} else {
				p.fingers(im, f[n], hand, 18)
			}
		}
	}

	// Sand leaves each shovel in a short fan, then lands on the next tier.
	for k := 0; k < 6; k++ {
		d := 1. - 2*float64(k%len(s.Cast))
		u := t - 1.08*float64(k) - .53
		if !solo {
			u -= .14
		}
		for j := 0; j < 16; j++ {
			r := (u - .009*float64(j)) / .5
			if r < 0 || r > 1 {
				continue
			}
			release := s.scoopAt(t-.5*r, center, k%len(s.Cast)).load()
			x := mix(release.x, center-d*float64(j%5-2)*9, r)
			y := mix(release.y, 472-11*float64(k), r) - 4*r*(1-r)*(69+float64((j*31)%38))
			dot(c, []string{sandDark, sandMid, sandLight}[j%3], x, y, 3+float64(j%4))
		}
	}
	progress := 0.
	for k := 0; k < 6; k++ {
		progress += ease((t - 1. - 1.08*float64(k)) / .42)
	}
	oval(c, sandDark, center, 495, 79+progress*11, 17)
	if castle {
		tower(c, center, 462, 53, 175*ease((progress-3.7)/2.1), false)
		for _, d := range []float64{1, -1} {
			tower(c, center-d*81, 491, 43, 129*ease((progress-1.7+(d-1)*.54)/1.3), false)
		}
		tower(c, center, 501, 67, 98*ease(progress/1.78), true)
		pennant(c, center, 289, t, ease((t-6.8)/.57))
	} else {
		h := 11 + 13*progress
		c.Push()
		c.DrawRectangle(center-150, 350, 300, 146)
		c.Clip()
		oval(c, sandMid, center, 488, 74+progress*9, h)
		oval(c, sandLight, center-13, 481, 62+progress*8, h-3)
		c.Pop()
		oval(c, sandMid, center, 495, 74+progress*9, 14)
		oval(c, sandLight, center-13, 491, 60+progress*8, 9)
		for j := 0; j < 14; j++ {
			dot(c, sandDark, center+61*math.Sin(float64(j)*17), 484-.55*h+.32*h*math.Cos(float64(j)), 2.7)
		}
		// A tiny crab peeks out of the finished pile.
		y := 488 - h - 14*finish + 3*math.Sin(7*t)
		if finish > 0 && s.Kind == Treasure {
			// A crystal hidden in the sill comes free on the last scoop.
			c.Push()
			c.Translate(center, y-36*finish)
			c.Rotate(.08 * math.Sin(4*t))
			shape(c, teal, 4, -35, -9, -17, -27, 17, -27, 35, -9, 0, 29)
			shape(c, foam, 2, -15, -9, 0, -26, 15, -9, 0, 27)
			line(c, milk, 3, -30, -9, 30, -9)
			star(c, 16, -20, 10+7*math.Sin(8*t), milk)
			c.Pop()
		} else if finish > 0 {
			for _, d := range []float64{-1, 1} {
				bar(c, coral, 5, center+d*15, y, center+d*37, y-9)
				dot(c, coral, center+d*38, y-11+6*math.Sin(9*t+d), 10)
			}
			oval(c, coral, center, y, 26, 18)
			for _, d := range []float64{-1, 1} {
				dot(c, ink, center+10*d, y-5, 3.7)
			}
			line(c, ink, 3, center-3, y+4, center+3, y+4)
		}
	}
	for _, d := range []float64{-1, 1} {
		star(c, center+d*95, 316+17*math.Sin(5*t+d), 17*beat(t, 6.84, 7.49, 8.48), gold)
	}
}
