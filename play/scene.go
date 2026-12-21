// Package play renders the same transparent stage for Windows, macOS and duo sheets.
package play

import (
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
)

const W, H, FPS = 864, 576, 24
const (
	Swing = iota
	Slide
	Bounce
	Dig
	Castle
	Kite
	Bag
	Hide
	PeekLeft
	PeekRight
	DigTop
	NapTop
	Hang
	Fly
	Scoot
	Garden
	SceneCount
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
	case Dig, Castle, DigTop:
		sandbox(c, f)
	case Kite, Bag:
		meadow(c)
	}
	return s
}
func clamp(t float64) float64 { return min(1, max(0, t)) }
func ease(t float64) float64  { t = clamp(t); return t * t * (3 - 2*t) }
func (s *Stage) Duration() float64 {
	switch s.Kind {
	case Slide:
		return float64(len(s.Cast))*3.6 + 1.05
	case Dig, Castle, DigTop:
		return 8.5
	case Fly, Scoot, Garden:
		return DepartDuration
	case Hang:
		return 8.1
	case NapTop:
		return 12
	case Kite, Hide, PeekLeft, PeekRight:
		return 8
	case Bag:
		return tossPeriod * 4
	case Swing:
		return 7.2
	}
	return 6.5
}

func (s *Stage) Frame(t float64) *image.RGBA {
	im := image.NewRGBA(s.back.Bounds())
	copy(im.Pix, s.back.Pix)
	c := gg.NewContextForRGBA(im)
	switch s.Kind {
	case Swing:
		s.swing(im, c, t)
	case Slide:
		s.slide(im, c, t, false)
	case Bounce:
		s.bounce(im, c, t)
	case Dig, Castle, DigTop:
		s.sand(im, c, t)
	case Kite:
		s.kite(im, c, t)
	case Bag:
		s.toss(im, c, t)
	case Hide:
		s.hide(im, c, t)
	case PeekLeft, PeekRight:
		s.peek(im, t)
		// A small leaf remains clickable even when the cast is hidden.
		if s.Kind == PeekLeft {
			leaf(c, W, 300, -1.2, 49, foam)
		} else {
			leaf(c, 0, 300, 1.2, 49, foam)
		}
	case NapTop:
		s.sleep(im, c, t)
	case Hang:
		s.hanging(im, c, t)
	case Fly, Scoot, Garden:
		s.depart(im, c, t)
	}
	draw.Draw(im, im.Bounds(), s.front, image.Point{}, draw.Over)
	if s.Kind == Slide {
		s.slide(im, c, t, true)
	}
	if s.Kind == DigTop {
		draw.Draw(im, im.Bounds(), im, image.Pt(0, -25), draw.Src)
		clear(im.Pix[:25*im.Stride])
	}
	return im
}

// Playback fades the set over a few frames. Pinned loops stay opaque
// across their seam, and departures leave the frame under their own motion.
func (s *Stage) Playback(t float64, pin bool) *image.RGBA {
	im := s.Frame(t)
	a := 1.
	if s.Kind >= Fly {
		a = ease((t + .04) / .22)
	} else if !pin {
		a = min(ease((t+.04)/.18), ease((s.Duration()-t)/.24))
	}
	if a < 1 {
		alpha := uint32(256 * a)
		for i, v := range im.Pix {
			im.Pix[i] = uint8((uint32(v) * alpha) >> 8)
		}
	}
	return im
}
