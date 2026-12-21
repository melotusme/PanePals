package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// A leaf has two curved halves, a central vein and a flexible stem.
func leaf(c *gg.Context, x, y, a, l float64, col string) {
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	c.Rotate(a)
	c.MoveTo(0, 0)
	c.CubicTo(-.39*l, -.29*l, -.24*l, -.82*l, 0, -l)
	c.CubicTo(.29*l, -.72*l, .34*l, -.22*l, 0, 0)
	c.SetHexColor(col)
	c.FillPreserve()
	c.SetHexColor("#306557")
	c.SetLineWidth(3)
	c.Stroke()
	line(c, "#D2F3A6", 2.6, 0, -4, 0, -l*.68)
}
func bloom(c *gg.Context, x, y, r, a float64, col string) {
	for i := 0; i < 5; i++ {
		th := a + float64(i)*2*pi/5
		dot(c, col, x+.6*r*math.Cos(th), y+.6*r*math.Sin(th), .49*r)
	}
	dot(c, "#D67C39", x, y, .47*r)
	dot(c, lemon, x-1, y-1, .38*r)
}
func hedge(c *gg.Context, t, center, base, rise float64) {
	c.Push()
	defer c.Pop()
	c.Translate(center, base)
	c.Scale(1, rise)
	oval(c, "#388872", 0, -34, 177, 44)
	for j := -5; j <= 5; j++ {
		u := float64(j)
		a := u*.16 + .08*math.Sin(3*t+.85*u)
		l := 136 - 2*u*u + 16*math.Sin(8*u)
		leaf(c, u*22, -7, a, l, []string{"#5EBA82", "#8FD789", "#4CB697"}[(j+5)%3])
	}
	for j := -3; j <= 3; j++ {
		u := float64(j)
		a := .17 * math.Sin(3*t+u)
		x, y := u*45, -61+17*math.Cos(5*u)
		leaf(c, x, -4, -.58+a, 69, "#A9DA76")
		bloom(c, x, y, 19+6*math.Cos(8*u), a, []string{milk, "#FFA790", "#FFD557"}[(j+3)%3])
	}
}
func butterfly(c *gg.Context, t, x, y float64) {
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	c.Rotate(.36 * math.Cos(3*t))
	w := 6 + 10*math.Abs(math.Sin(12*t))
	for _, d := range []float64{-1, 1} {
		oval(c, coral, d*w, -6, w, 12)
		oval(c, gold, d*w*.8, 6, w*.7, 9)
		dot(c, lemon, d*w, -7, 3)
	}
	line(c, ink, 4, 0, -7, 0, 9)
}
func (s *Stage) hide(im *image.RGBA, c *gg.Context, t float64) {
	// One counts while the other hides. A butterfly gives away the hiding spot.
	x := 432. + 238*math.Sin(t*1.3)
	y := 92 + 32*math.Sin(2*t)
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		u := math.Mod(t+float64(i)*4, 8)
		base := 432.
		if len(s.Cast) > 1 {
			base -= 179 * d
		}
		duck := ease((u-.68)/.66) - ease((u-2.76)/.43) + .62*beat(u, 3.52, 3.86, 4.39)
		pop := beat(u, 2.8, 3.22, 3.64) + beat(u, 3.97, 4.48, 5)
		p := pose{foot: point{base + d*44*pop, 466 + 309*duck - 39*pop}, height: 285, dir: d, tilt: .18*pop - .1*duck, nod: .07 * math.Cos(3*t)}
		n := 0
		switch {
		case u < .68:
			n = 18
		case u < 2.7:
			n = 19
		case u < 4:
			n = 20
		case u < 5.1:
			n = 2
		case u < 6.7:
			n = 3 + int(t*3)%2
			p.dir = -d
		default:
			n = 19
		}
		if n == 20 && f[Scoop] != nil {
			n = Scoop + 10
			p.tilt = .04 * pop
			p.foot.y += 23
		}
		// Clip the crouched body behind its own flower bed.
		p.paint(im.SubImage(image.Rect(0, 0, W, 506)).(*image.RGBA), f[n])
		hedge(c, t+float64(i), base, 514, 1+.14*duck)
	}
	butterfly(c, t, x, y)
}

// The canvas ends exactly at the window edge. Sliding a character out of
// the canvas occludes it without painting anything over the host window.
func (s *Stage) peek(im *image.RGBA, t float64) {
	// Outward controls emergence. Both sprite sets face back toward the window.
	outward, edgeX := 1., 0.
	if s.Kind == PeekLeft || s.Kind == InsideRight {
		outward, edgeX = -1, W
	}
	for i, f := range s.Cast {
		u := math.Mod(t+float64(i)*3.57, 8)
		reach := beat(u, .24, 1.03, 1.8)*.61 + beat(u, 2.06, 3.23, 4.64) + beat(u, 5.04, 6.32, 7.91)*.87
		height, base := 460., 513.
		if len(s.Cast) == 2 {
			height = 291
			base = 276 + float64(i)*289
		}
		x := edgeX + outward*height*(-.365+.55*reach)
		p := pose{foot: point{x, base - 13*reach}, height: height, dir: -outward, tilt: -.29 * reach, nod: .11 * math.Sin(3*u)}
		n := 19
		if reach > .15 {
			n = 20
		}
		if reach > .67 {
			n = 3 + int(3*u)%2
		}
		if u > 5 && reach > .63 {
			n = 2
		}
		if f[Scoop] != nil {
			n = Scoop + 10
			// The leaning pose leads with its face. Clear the edge even
			// on the short first peek, keeping the feet closer to the rim.
			p.tilt = -.08 * reach
			p.foot.x = edgeX + outward*height*(-.38+.64*ease(reach/.75)+.025*reach)
			p.bend = .15 * math.Sin(pi*reach)
		}
		if s.Kind == InsideLeft || s.Kind == InsideRight {
			p.dir = outward
			p.tilt = .06 * reach
			p.foot.x = edgeX + outward*height*(-.46+.54*ease(reach/.78)+.065*reach)
			if f[Scoop] == nil {
				p.tilt = .25 * reach
				p.foot.x = edgeX + outward*height*(-.36+.49*ease(reach/.82)+.06*reach)
			}
		}
		p.paint(im, f[n])
	}
}

func (s *Stage) sleep(im *image.RGBA, c *gg.Context, t float64) {
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		x := 432.
		if len(s.Cast) > 1 {
			x -= 164 * d
		}
		u := t + .47*float64(i)
		breath := math.Sin(2.4 * u)
		if s.Kind == Hammock {
			for _, dx := range []float64{-154, 154} {
				bar(c, lemon, 5, x+dx, 5, x+dx, 540)
				bolt(c, x+dx, 7)
			}
		}
		oval(c, "#558FA0", x, 548, 165, 28)
		oval(c, "#ACDEDF", x, 540, 164, 28)
		p := pose{foot: point{x, 551}, height: 410, dir: d, tilt: .065 + .014*breath, nod: .043 * math.Cos(2.4*u), bend: .085 * (1 + breath)}
		if f[Scoop] != nil {
			sole := edge(f[Scoop+11], 20, 277, 335, 361, false, point{181, 335})
			p = pinned(x, 546, 384+5*breath, -d, .016*breath, 181, sole.y)
			p.nod = .018 * math.Cos(2.4*u)
			p.paint(im, f[Scoop+11])
		} else {
			p.paint(im, f[7])
		}
		for j := 0; j < 2; j++ {
			r := math.Mod(u+float64(j)*1.42, 2.84) / 2.84
			w := math.Sin(pi*r) * 16
			a, b := x-d*(82+38*r+9*math.Sin(6*r)), 219-165*r
			if w > 1 {
				line(c, teal, w*.35, a-w, b-w, a+w, b-w)
				line(c, teal, w*.35, a+w, b-w, a-w, b+w)
				line(c, teal, w*.35, a-w, b+w, a+w, b+w)
			}
		}
	}
}
func (s *Stage) hanging(im *image.RGBA, c *gg.Context, t float64) {
	if s.Kind == SwingStand {
		for _, x := range []float64{22, W - 22} {
			bar(c, teal, 13, x, 12, x, H-9)
			bar(c, foam, 12, x-11, H-9, x+11, H-9)
		}
		bar(c, coral, 14, 22, 10, W-22, 10)
	}
	amplitude := .48
	if len(s.Cast) > 1 {
		amplitude = .37
	}
	a := amplitude * math.Sin(2*pi*t/2.7)
	x, y := 432+431*math.Sin(a), 431*math.Cos(a)
	width := 127.
	if len(s.Cast) > 1 {
		width = 205
	}
	// Each suspension point is shared by the anchor and its rope.
	for i, f := range s.Cast {
		offset := 0.
		if len(s.Cast) == 2 {
			offset = 216*float64(i) - 108
		}
		for _, d := range []float64{-1, 1} {
			u := offset + 66*d
			bar(c, coral, 11, 412+u, 6, 452+u, 6)
			if f[Scoop] == nil {
				bar(c, lemon, 7, 432+u, 6, x+u, y)
				bolt(c, 432+u, 6)
			}
		}
	}
	bar(c, teal, 27, x-width-12, y+5, x+width+12, y+5)
	line(c, foam, 5, x-width-11, y-3, x+width+11, y-3)
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		off := 0.
		if len(s.Cast) > 1 {
			off = -108 * d
		}
		p := pose{foot: point{x + off, y - 5}, height: 299, dir: d, tilt: -.35 * a * d, nod: .064 * math.Cos(2*pi*t/2.7+.5*d)}
		n := 0
		if d*a > .3 {
			n = 2
		} else if d*a < -.3 {
			n = 1
		}
		if f[Scoop] != nil {
			swingSeat(im, c, f, x+off, y, 432+off, 6, 286, d, a, math.Cos(2*pi*t/2.7))
		} else {
			p.paint(im, f[n])
		}
	}
}
