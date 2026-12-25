package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// Coordinates are relative to the bottom of the sling. The two eyes in
// the local 480 x 132 front layer are 448 apart, 106 above the lowest hem.
const (
	slingHalf   = 224.
	slingRise   = 106.
	slingBottom = 562.
	slingPivot  = 10.
	slingSeat   = 22. // distance above the hem, inside the front fold
)

type reclinedCel struct {
	origin       point
	angle, scale float64
}

type hammockSleeper struct {
	poses [8]reclinedCel
	// Keep sleep marks on one trajectory when turning onto the side.
	headroom float64
}

func (s *Stage) fitHammocks() {
	s.sleepers = make([]hammockSleeper, len(s.Cast))
	for i := range s.sleepers {
		p := &s.sleepers[i]
		for n := range p.poses {
			pose, h := recline(s.cel(i, "hammock", n), n)
			p.poses[n] = pose
			if n >= 3 && n <= 5 {
				p.headroom = max(p.headroom, h)
			}
		}
	}
}

// Measure the complete drawing after reclining it. A corner of the
// transparent bounding box can be much lower than the actual sleeper.
func recline(art *image.RGBA, n int) (reclinedCel, float64) {
	// The curled drawing already lies flatter than the supine ones.
	angle := -[8]float64{23, 25, 27, 32, 32, 23, 24, 23}[n] * pi / 180
	sn, cs := math.Sincos(angle)
	left, right, top, bottom := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for y := 0; y < art.Rect.Dy(); y++ {
		for x := 0; x < art.Rect.Dx(); x++ {
			if art.Pix[y*art.Stride+4*x+3] < 64 {
				continue
			}
			a, b := float64(x)*cs-float64(y)*sn, float64(x)*sn+float64(y)*cs
			left, right = min(left, a), max(right, a)
			top, bottom = min(top, b), max(bottom, b)
		}
	}
	if left > right {
		return reclinedCel{scale: 1}, 0
	}
	scale := min(394/(right-left+1), 320/(bottom-top+1))
	origin := point{-scale * (left + right) / 2, -slingSeat - scale*bottom}
	return reclinedCel{origin, angle, scale}, scale * (bottom - top)
}

func (s *Stage) drawHammock(c *gg.Context, art *image.RGBA, i, n int, d, u float64) (x, half, top float64) {
	anchor, half := W/2., 248.
	if len(s.Cast) == 2 {
		anchor, half = W/2-182*d, 163
	}
	z := half / slingHalf
	length := slingBottom - z*slingRise - slingPivot
	dx, dy, _ := hammockTravel(u, length)
	x, y := anchor+dx, slingBottom+dy
	for _, offset := range []float64{-half, half} {
		a, b := point{anchor + offset, slingPivot}, point{x + offset, y - z*slingRise}
		if !s.drawCord(c, a, b) {
			tube(c, a.x, a.y, b.x, b.y, 7, 0x995326, 0xffb644, 0xffea9b)
		}
		bolt(c, a.x, a.y)
	}
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	c.Scale(z*d, z)

	// A continuous lining closes the gap between the pillow and the hips.
	// Clip behind the near fold so neither the pillow nor a shoe can poke
	// through the underside, even during the side-sleep exposure.
	c.MoveTo(-slingHalf, -400)
	c.LineTo(-slingHalf, -slingRise)
	c.QuadraticTo(0, 70, slingHalf, -slingRise)
	c.LineTo(slingHalf, -400)
	c.Clip()
	c.MoveTo(-slingHalf, -slingRise)
	c.CubicTo(-174, -151, -105, -174, -10, -132)
	c.CubicTo(65, -99, 152, -91, slingHalf, -slingRise)
	c.LineTo(slingHalf, 0)
	c.LineTo(-slingHalf, 0)
	g := gg.NewLinearGradient(x, y-z*141, x, y-z*28)
	g.AddColorStop(0, ggColor(0xfff6e3))
	g.AddColorStop(1, ggColor(0xdab889))
	c.SetFillStyle(g)
	c.Fill()

	c.Push()
	c.Translate(-106, -106)
	c.Rotate(.5)
	if pillow := s.props["pillow"]; pillow != nil {
		c.Scale(1.46, 1.46)
		c.DrawImageAnchored(pillow, 0, 0, .5, .5)
	} else {
		oval(c, "#EAC18D", 0, 3, 112, 44)
		oval(c, milk, 0, 0, 112, 42)
	}
	c.Pop()
	contact(c, point{-108, -111}, 83, 26, .41, .36)
	contact(c, point{14, -33}, 135, 20, 0, .38)
	pose := s.sleepers[i].poses[n]
	c.Push()
	c.Translate(pose.origin.x, pose.origin.y)
	c.Rotate(pose.angle)
	c.Scale(pose.scale, pose.scale)
	c.DrawImage(art, 0, 0)
	c.Pop()
	c.ResetClip()
	s.slingFront(c, x, y, z)
	for _, off := range []float64{-slingHalf, slingHalf} {
		bolt(c, off, -slingRise)
	}
	return x, half, y - z*(s.sleepers[i].headroom+slingSeat)
}

func (s *Stage) slingFront(c *gg.Context, x, y, z float64) {
	if im := s.props["sling"]; im != nil {
		c.DrawImage(im, -240, -118)
		return
	}
	c.MoveTo(-slingHalf, -slingRise)
	c.QuadraticTo(0, 32, slingHalf, -slingRise)
	c.QuadraticTo(0, slingRise, -slingHalf, -slingRise)
	cloth := gg.NewLinearGradient(x, y-z*92, x, y)
	cloth.AddColorStop(0, ggColor(0x98e7cd))
	cloth.AddColorStop(.55, ggColor(0x269595))
	cloth.AddColorStop(1, ggColor(0x145769))
	c.SetFillStyle(cloth)
	c.Fill()
	c.MoveTo(-slingHalf, -slingRise)
	c.QuadraticTo(0, 32, slingHalf, -slingRise)
	c.SetHexColor(foam)
	c.SetLineWidth(5 * z)
	c.Stroke()
	c.MoveTo(-211, -96)
	c.QuadraticTo(0, 45, 211, -96)
	c.SetHexColor(milk)
	c.SetDash(5*z, 8*z)
	c.SetLineWidth(2 * z)
	c.Stroke()
}
