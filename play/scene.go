// Package play renders the same transparent stage for Windows, macOS and duo sheets.
package play

import (
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
)

const W, H, FPS = 864, 576, 30
const (
	Swing = iota
	Slide
	Bounce
	Dig
	Castle
	Kite
	Bag
	Hide
	Taiji
	Baji
	PeekLeft
	PeekRight
	Treasure
	NapTop
	Hang
	Fly
	Scoot
	Garden
	Badminton
	Jianzi
	Football
	InsideLeft
	InsideRight
	Hammock
	SwingStand
	HighFive
	Forehead
	StarLeft
	StarRight
	StarTop
	StarBottom
	PushHang
	PushStand
	PaperPlane
	SoapBubble
	StarTrain
	MagicHat
	SceneCount
)

type Stage struct {
	secondExit  int // Set only when the second performer leaves differently.
	swingPhase  *float64
	highlight   uint8
	alternate   bool
	airTime     float64
	costumes    []wardrobe
	formArt     []formArt
	sandBodies  []sandBody
	sleepers    []hammockSleeper
	Cast        Cast
	Kind, width int
	back, front *image.RGBA
	props       map[string]*image.RGBA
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

// New accepts the active pack directories in cast order for local scenery.
func New(kind int, cast Cast, dirs ...string) *Stage {
	return newStage(kind, 0, cast, dirs)
}

func newStage(kind, secondExit int, cast Cast, dirs []string) *Stage {
	base := BaseScene(kind)
	s := &Stage{alternate: base != kind && len(cast) == 2, Cast: cast, Kind: base, secondExit: secondExit}
	kind = base
	if !s.hasCels() {
		s.completeCels()
	}
	s.loadProps(dirs)
	if kind == Hammock {
		s.fitHammocks()
	}
	if kind == Slide && s.props["track"] != nil {
		s.back, s.front = s.props["track"], s.props["rail"]
		return s
	}
	s.back = image.NewRGBA(image.Rect(0, 0, W, H))
	s.front = image.NewRGBA(image.Rect(0, 0, W, H))
	if Sport(kind) {
		return s
	}
	c := gg.NewContextForRGBA(s.back)
	f := gg.NewContextForRGBA(s.front)
	switch kind {
	case Swing:
		shade(c, 443, 529, 379)
		name := "swing"
		if s.alternate {
			name = "twins"
		}
		if s.prop(c, name, 0, 0) {
			break
		}
		left, right := 157., 726.
		if s.alternate {
			left, right = 88, 776
		}
		for _, x := range []float64{left, right} {
			k := 1.
			if x < 400 {
				k = -1
			}
			for _, d := range []float64{-38, 61} {
				tube(c, x, 65, x+k*d, 507, 27, 0x115c66, 0x269595, 0x71d9c6)
				tube(c, x+k*d, 494, x+k*d, 512, 30, 0x217777, 0x47bdab, 0xa4f4d4)
			}
		}
		tube(c, left-20, 59, right+20, 59, 39, 0xb34132, 0xf47157, 0xffbe88)
		for _, x := range []float64{left, right} {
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
	case Bounce:
		shade(c, 432, 538, 326)
		if s.prop(c, "trampoline", 0, 0) {
			break
		}
		grass(f, 110, 527)
		grass(f, 733, 527)
	case Dig, Castle, Treasure:
		s.sandbox(c, f)
	case Kite:
		if !s.prop(c, "meadow", 0, 0) {
			meadow(c)
		}
	}
	return s
}
func clamp(t float64) float64 { return min(1, max(0, t)) }
func ease(t float64) float64  { t = clamp(t); return t * t * (3 - 2*t) }
func (s *Stage) Duration() float64 {
	switch s.Kind {
	case StarLeft, StarRight, StarTop, StarBottom:
		return 4
	case HighFive, Forehead:
		return 2.6
	case Taiji:
		return taiSeconds
	case Baji:
		return 6.4
	case Slide:
		// Let even the last rider finish standing and react before the fade.
		return float64(len(s.Cast)-1)*s.slideInterval() + descentEnd + standUpEnd + 1.85
	case Dig, Castle, Treasure:
		return 8.5
	case Scoot:
		// A lone rider rolls out on their own side, without crossing the stage.
		if s.secondExit != 0 {
			return DepartDuration
		}
		return 3.52
	case Fly, Garden, PaperPlane, SoapBubble, StarTrain, MagicHat:
		return DepartDuration
	case Hang, SwingStand, PushHang, PushStand:
		return 8.1
	case NapTop, Hammock:
		return 12
	case Kite, Hide, PeekLeft, PeekRight, InsideLeft, InsideRight:
		return 8
	case Badminton, Jianzi, Football:
		return 6 * period(s.Kind)
	case Bag:
		return (tossPeriod + s.airTime) * 4
	case Swing:
		return 7.2
	}
	return 6.5
}

func (s *Stage) Frame(t float64) *image.RGBA {
	if Sport(s.Kind) {
		if s.Kind == Bag && s.airTime > 0 {
			period := tossPeriod + s.airTime
			u := math.Mod(t, period)
			// Extra distance stretches the airborne segment alone.
			extra := clamp((u - release) / (catchTime - release + s.airTime))
			t = math.Floor(t/period)*tossPeriod + u - extra*s.airTime
		}
		return s.celCourt(t)
	}
	im := image.NewRGBA(s.back.Bounds())
	copy(im.Pix, s.back.Pix)
	c := gg.NewContextForRGBA(im)
	switch s.Kind {
	case StarLeft, StarRight, StarTop, StarBottom:
		s.starRim(c, t)
	case HighFive, Forehead:
		s.greeting(c, t)
	case Slide:
		s.celSlide(im, c, t)
		return im // The walkers have already crossed in front of the rail.
	case Swing, Bounce, Hang, SwingStand, PushHang, PushStand:
		s.celRides(c, t)
	case Dig, Castle, Treasure, Kite:
		s.celSand(im, c, t)
	case Taiji, Baji:
		s.celForms(im, c, t)
	case Fly, Scoot, Garden, PaperPlane, SoapBubble, StarTrain, MagicHat:
		s.celDepart(im, c, t)
	case Hide:
		s.celHide(im, c, t)
	case PeekLeft, PeekRight, InsideLeft, InsideRight:
		s.celPeek(c, t)
	case NapTop, Hammock:
		s.celSleep(c, t)
	}
	draw.Draw(im, im.Bounds(), s.front, image.Point{}, draw.Over)
	if s.Kind == Treasure {
		draw.Draw(im, im.Bounds(), im, image.Pt(0, -20), draw.Src)
		clear(im.Pix[:20*im.Stride])
	}
	return im
}

// Playback fades the set over a few frames. Pinned loops stay opaque
// across their seam, and departures leave the frame under their own motion.
func (s *Stage) Playback(t float64, pin bool) *image.RGBA {
	im := s.Frame(t)
	a := 1.
	if IsExit(s.Kind) {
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
