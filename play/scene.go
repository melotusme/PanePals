// Package play renders the same transparent stage for Windows, macOS and duo sheets.
package play

import (
	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
	"image"
	"image/draw"
	"math"
)

const W, H, FPS = 864, 576, 24
const (
	Swing = iota
	Slide
	Bounce
)

type Cast [][24]image.Image
type Stage struct {
	Cast        Cast
	Kind        int
	back, front *image.RGBA
}

const (
	ink   = "#643F3C"
	teal  = "#208E8A"
	foam  = "#79DECA"
	coral = "#F47157"
	gold  = "#FFBD43"
	lemon = "#FFE28C"
	milk  = "#FFF7D9"
	pi    = math.Pi
)

func line(c *gg.Context, col string, w, x, y, a, b float64) {
	c.SetHexColor(col)
	c.SetLineWidth(w)
	c.DrawLine(x, y, a, b)
	c.Stroke()
}
func bar(c *gg.Context, col string, w, x, y, a, b float64) {
	line(c, ink, w+7, x, y, a, b)
	line(c, col, w, x, y, a, b)
}
func dot(c *gg.Context, col string, x, y, r float64) {
	c.SetHexColor(col)
	c.DrawCircle(x, y, r)
	c.Fill()
}
func oval(c *gg.Context, col string, x, y, w, h float64) {
	c.SetHexColor(col)
	c.DrawEllipse(x, y, w, h)
	c.Fill()
}
func bolt(c *gg.Context, x, y float64) {
	dot(c, ink, x, y, 10)
	dot(c, lemon, x, y, 7)
	dot(c, milk, x-2, y-2, 3)
}
func star(c *gg.Context, x, y, r float64, col string) {
	for i := 0; i < 8; i++ {
		a := float64(i) * pi / 4
		d := r
		if i%2 == 1 {
			d *= .39
		}
		c.LineTo(x+d*math.Cos(a), y+d*math.Sin(a))
	}
	c.ClosePath()
	c.SetHexColor(col)
	c.Fill()
}
func grass(c *gg.Context, x, y float64) {
	for i := 0; i < 3; i++ {
		a := float64(i - 1)
		bar(c, foam, 10, x, y, x+a*16, y-23+math.Abs(a)*9)
	}
	for i := 0; i < 5; i++ {
		t := float64(i) * 2 * pi / 5
		dot(c, milk, x+18+8*math.Cos(t), y-28+8*math.Sin(t), 6)
	}
	dot(c, gold, x+18, y-28, 5)
}
func shade(c *gg.Context, x, y, w float64) {
	c.SetRGBA(.16, .11, .11, .17)
	c.DrawEllipse(x, y, w, 14)
	c.Fill()
}
func ramp(t float64) (float64, float64) {
	t = clamp(t)
	return 293 + 476*t, 279 + 216*(3*t*t-2*t*t*t)
}
func slideRail(c *gg.Context, y, width float64, col string) {
	c.SetLineWidth(width)
	c.SetHexColor(col)
	c.MoveTo(202, 279+y)
	for i := 0; i <= 80; i++ {
		x, b := ramp(float64(i) / 80)
		c.LineTo(x, b+y)
	}
	c.LineTo(789, 495+y)
	c.Stroke()
}
func New(kind int, cast Cast) *Stage {
	s := &Stage{Cast: cast, Kind: kind, back: image.NewRGBA(image.Rect(0, 0, W, H)), front: image.NewRGBA(image.Rect(0, 0, W, H))}
	c := gg.NewContextForRGBA(s.back)
	f := gg.NewContextForRGBA(s.front)
	switch kind {
	case Swing:
		shade(c, 443, 529, 379)
		for _, x := range []float64{215, 673} {
			k := 1.
			if x < 400 {
				k = -1
			}
			for _, d := range []float64{-38, 61} {
				bar(c, teal, 23, x, 65, x+k*d, 507)
				bar(c, foam, 20, x+k*d, 494, x+k*d, 512)
			}
		}
		bar(c, coral, 35, 178, 59, 710, 59)
		line(c, "#FFB685", 6, 181, 50, 705, 50)
		for _, x := range []float64{215, 673} {
			bolt(c, x, 59)
		}
		for i := 0; i < 5; i++ {
			x := 324 + float64(i)*60
			c.MoveTo(x-20, 79)
			c.LineTo(x+20, 79)
			c.LineTo(x, 110)
			c.ClosePath()
			c.SetHexColor([]string{gold, foam, milk, foam, gold}[i])
			c.Fill()
		}
		grass(c, 172, 528)
		grass(f, 747, 523)
	case Slide:
		shade(c, 438, 534, 390)
		for _, x := range []float64{91, 209} {
			bar(c, teal, 21, x+120, 274, x, 518)
		}
		for i := 0; i < 5; i++ {
			y := 505 - float64(i)*48
			x := 98 + float64(i)*24
			bar(c, gold, 17, x, y, x+109, y)
		}
		bar(c, teal, 19, 327, 285, 327, 514)
		bar(c, teal, 19, 623, 475, 623, 514)
		bar(c, foam, 12, 197, 281, 197, 213)
		bar(c, foam, 12, 197, 213, 294, 213)
		bar(c, foam, 12, 294, 213, 294, 281)
		slideRail(c, 5, 61, ink)
		slideRail(c, 5, 54, coral)
		slideRail(c, -6, 26, lemon)
		slideRail(f, 20, 28, ink)
		slideRail(f, 20, 21, coral)
		slideRail(f, 15, 4, "#FFBA82")
		for _, x := range []float64{217, 263, 308, 773} {
			y := 299.
			if x == 773 {
				y = 515
			}
			bolt(f, x, y)
		}
		grass(c, 54, 529)
		grass(c, 609, 531)
	case Bounce:
		shade(c, 432, 538, 326)
		for _, x := range []float64{190, 674, 310, 554} {
			bar(c, teal, 22, x, 450, x+(x-432)*.1, 523)
		}
		oval(c, ink, 432, 458, 314, 61)
		oval(c, teal, 432, 454, 309, 59)
		oval(c, ink, 432, 434, 315, 57)
		oval(c, foam, 432, 434, 310, 52)
		oval(c, ink, 432, 434, 284, 39)
		oval(c, "#314965", 432, 434, 277, 33)
		for i := -4; i <= 4; i++ {
			x := 432 + float64(i)*62
			star(f, x, 498-float64(i*i)*1.15, 10, lemon)
		}
		grass(f, 110, 527)
		grass(f, 733, 527)
	}
	return s
}
func clamp(t float64) float64 { return min(1, max(0, t)) }
func ease(t float64) float64  { t = clamp(t); return t * t * (3 - 2*t) }
func (s *Stage) Duration() float64 {
	if s.Kind == Slide {
		return float64(len(s.Cast))*3.6 + .55
	}
	return 6.4
}

// (x,y) is the contact point at the base of a standard pose, not the image center.
func actor(dst *image.RGBA, im image.Image, x, y, h, angle, stretch float64, flip bool) {
	b := im.Bounds()
	sx := h * 192 / 208 / float64(b.Dx())
	sy := h * stretch / float64(b.Dy())
	if flip {
		sx = -sx
	}
	sn, cs := math.Sincos(angle)
	a, d := cs*sx, sn*sx
	v, e := -sn*sy, cs*sy
	u, w := float64(b.Dx())/2, float64(b.Dy())*.956
	xd.BiLinear.Transform(dst, f64.Aff3{a, v, x - a*u - v*w, d, e, y - d*u - e*w}, im, b, draw.Over, nil)
}
func jumpPose(dst *image.RGBA, im image.Image, x, y, sag float64, flip bool) {
	if sag < .01 {
		actor(dst, im, x, y, 242, 0, 1, flip)
		return
	}
	b := im.Bounds()
	hip := int(float64(b.Dy()) * .64)
	if hip == 0 {
		actor(dst, im, x, y, 242, 0, 1, flip)
		return
	}
	scale := 242 / float64(b.Dy())
	sx := 242. * 192 / 208 / float64(b.Dx())
	if flip {
		sx = -sx
	}
	tx := x - sx*float64(b.Dx())*.5
	leg := scale * (1 - .40*sag)
	waist := y - leg*(float64(b.Dy())*.956-float64(hip))
	for i, r := range []image.Rectangle{image.Rect(0, 0, b.Dx(), hip), image.Rect(0, hip, b.Dx(), b.Dy())} {
		sy := scale
		if i == 1 {
			sy = leg
		}
		xd.BiLinear.Transform(dst, f64.Aff3{sx, 0, tx, 0, sy, waist - sy*float64(hip)}, im, r, draw.Over, nil)
	}
}
func (s *Stage) Frame(t float64) *image.RGBA {
	im := image.NewRGBA(s.back.Bounds())
	copy(im.Pix, s.back.Pix)
	c := gg.NewContextForRGBA(im)
	switch s.Kind {
	case Swing:
		// Pendulum with two parallel ropes. The helper steps in at the rear turning point.
		q := t * 2 * pi / 2.13
		a := .405 * math.Cos(q)
		x, y := 466+392*math.Sin(a), 68+392*math.Cos(a)
		if len(s.Cast) > 1 {
			near := ease((-math.Cos(q) - .38) / .59)
			pose := 9
			if near > .08 {
				pose = 10
				if near > .55 {
					pose = 13
				}
			}
			actor(im, s.Cast[1][pose], 98+near*43, 525, 259, .02+.13*near, 1, false)
		}
		for _, off := range []float64{-110, 110} {
			bar(c, gold, 7, 466+off, 62, x+off, y)
			bolt(c, 466+off, 61)
		}
		bar(c, teal, 25, x-121, y+4, x+121, y+4)
		line(c, foam, 6, x-118, y-3, x+118, y-3)
		n := 0
		if math.Cos(q) > .5 {
			n = 2
		} else if math.Sin(q) > .98 {
			n = 1
		}
		actor(im, s.Cast[0][n], x, y-4, 273, -a*.22, 1, false)
		for _, off := range []float64{-110, 110} {
			bolt(c, x+off, y+3)
		}
		if math.Cos(q) < -.94 && len(s.Cast) > 1 {
			star(c, 232, 345, 13, gold)
		}
	case Slide:
		// Each participant climbs from the queue, accelerates down the curve, and clears the exit.
		for i := 0; i < len(s.Cast); i++ {
			f := s.Cast[i]
			u := t - float64(i)*3.6
			switch {
			case u < 0:
				pose := 0
				if math.Mod(t, 1.9) > 1.75 {
					pose = 1
				}
				actor(im, f[pose], 68, 543, 182, 0, 1, false)
			case u < 1.25:
				r := ease(u / 1.25)
				approach := 1.
				if i > 0 {
					approach = ease(u / .36)
				}
				actor(im, f[9+int(u*10)%6], 68+93*approach+85*r, 543-95*approach-173*r-12*math.Abs(math.Sin(4*pi*r)), 182+37*approach, .07, 1, false)
			case u < 1.72:
				actor(im, f[0], 246+47*ease((u-1.25)/.47), 276, 227, 0, 1, false)
			case u < 3:
				r := clamp((u - 1.72) / 1.28)
				r = r * r * (2 - r)
				x, y := ramp(r)
				actor(im, f[2], x, y-11, 227, -.12*math.Sin(pi*r), 1, false)
				if r > .45 && r < .9 {
					star(c, x-111, y-105, 14, gold)
					star(c, x-141, y-83, 9, foam)
				}
			default:
				// The landing is drawn over the guard rail below.
			}
		}
	case Bounce:
		phase := math.Mod(t, 1.28) / 1.28
		// Contact takes 22% of a cycle. The mat and both sets of feet move together.
		sag := math.Sin(pi * clamp(phase/.22))
		air := clamp((phase - .22) / .78)
		rise := 4 * air * (1 - air)
		y := 440 + 24*sag - 173*rise
		oval(c, "#405B78", 432, 435+17*sag, 240, 25+5*sag)
		line(c, "#779AB1", 4, 217, 435, 432, 435+24*sag)
		line(c, "#779AB1", 4, 432, 435+24*sag, 647, 435)
		for i, f := range s.Cast {
			x := 432.
			if len(s.Cast) > 1 {
				x += (float64(i)*2 - 1) * 68
			}
			// Flex below the waist while keeping the hands and faces in proportion.
			jumpPose(im, f[16], x, y, sag, i == 1)
		}
		if rise > .5 {
			for i := 0; i < 3; i++ {
				x := 179 + float64(i)*22
				star(c, x, 350-70*rise+float64(i)*28, 14*rise, lemon)
				star(c, W-x, 343-70*rise+float64(i)*28, 14*rise, coral)
			}
		}
	}
	draw.Draw(im, im.Bounds(), s.front, image.Point{}, draw.Over)
	if s.Kind == Slide {
		for i, f := range s.Cast {
			u := t - float64(i)*3.6 - 3
			if u < 0 {
				continue
			}
			if u < .36 {
				r := ease(u / .36)
				actor(im, f[2], 769-23*r, 484+60*r, 227, -.1*r, 1, false)
			} else if i == 0 && len(s.Cast) > 1 && u < 1.65 {
				actor(im, f[9+int(u*8)%6], 746-340*ease((u-.36)/1.29), 544, 217, 0, 1, true)
			} else {
				x := 746.
				if i == 0 && len(s.Cast) > 1 {
					x = 406
				}
				actor(im, f[3+int(t*4)%2], x, 544, 217, 0, 1, false)
			}
		}
	}
	return im
}
