package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func (s *Stage) partnerClock(t float64, i int, delay, period float64) float64 {
	if s.alternate {
		delay = 0
	}
	return math.Mod(t+float64(i)*delay, period)
}

var hidingCels = []celHold{
	{0, 0}, {.24, 1}, {.52, 2}, {.72, 3}, {.96, 4}, {2.61, 3}, {2.93, 5}, {3.17, 6},
	{3.57, 7}, {4.14, 5}, {4.5, 6}, {5.14, 0}, {5.6, 1}, {6.0, 2}, {6.52, 3}, {7.12, 4}, {7.57, 7}, {7.84, 1},
}

func (s *Stage) celHide(im *image.RGBA, c *gg.Context, t float64) {
	bed := gg.NewContextForRGBA(im.SubImage(image.Rect(0, 0, W, 506)).(*image.RGBA))
	for i := range s.Cast {
		d := 1. - 2*float64(i)
		u := s.partnerClock(t, i, 4, 8)
		x := 432.
		if len(s.Cast) > 1 {
			x -= 179 * d
		}
		duck := ease((u-.68)/.66) - ease((u-2.76)/.43) + .62*beat(u, 3.52, 3.86, 4.39)
		art := s.cel(i, "hide", heldCel(u, hidingCels))
		drawCel(bed, art, x, 466+309*duck, 288, d)
		s.hedge(c, t+float64(i), x, 514, 1+.14*duck)
	}
	butterfly(c, t, 432+238*math.Sin(t*4*pi/8), 92+32*math.Sin(t*6*pi/8))
}

var peekCels = []celHold{
	{0, 0}, {.32, 1}, {.69, 2}, {.96, 3}, {1.3, 2}, {1.53, 1}, {1.81, 0},
	{2.39, 1}, {2.74, 2}, {3.07, 3}, {3.52, 4}, {3.98, 3}, {4.21, 2}, {4.43, 1}, {4.7, 0},
	{5.29, 1}, {5.57, 2}, {5.83, 4}, {6.18, 5}, {6.54, 6}, {6.88, 7}, {7.17, 6}, {7.45, 2}, {7.61, 1}, {7.82, 0},
}

// The same edge has opposite reveal directions on the two sides of
// the glass. The gaze is determined by the side of the window alone.
func (s *Stage) celPeek(c *gg.Context, t float64) {
	inside := s.Kind == InsideLeft || s.Kind == InsideRight
	d := 1.
	if s.Kind == PeekRight || s.Kind == InsideRight {
		d = -1
	}
	out := -d
	if inside {
		out = d
	}
	edge := 0.
	if out < 0 {
		edge = W
	}
	for i := range s.Cast {
		u := s.partnerClock(t, i, 3.57, 8)
		n := heldCel(u, peekCels)
		art := s.cel(i, sceneSheets[s.Kind][0], n)
		h, y := 414., 512.
		if len(s.Cast) == 2 {
			h, y = 235, 262+float64(i)*283
		}
		h = min(h, 380*float64(art.Rect.Dy())/float64(art.Rect.Dx()))
		w := h * float64(art.Rect.Dx()) / float64(art.Rect.Dy())
		reach := ease((u-.13)/.67) - ease((u-1.31)/.57) + ease((u-2.36)/.68) - ease((u-3.97)/.7) + ease((u-5.17)/.76) - ease((u-7.27)/.63)
		// Anchor the near rim of each drawing at the glass. Move only the
		// entire cel behind the canvas boundary when the child ducks away.
		x := edge + out*(w/2+1-(1-reach)*(w+6))
		length := min(395., h*.86)
		bar(c, teal, 10, edge, y+6, edge+out*length, y+6)
		line(c, foam, 3, edge, y+3, edge+out*length, y+3)
		bolt(c, edge+out*(length-8), y+6)
		if inside {
			butterfly(c, u, edge+out*min(395., h*(.82+.07*math.Cos(pi*u/2))), y-h*(.68+.17*math.Sin(pi*u/2)))
		}
		if !inside && n == 3 && reach > .94 {
			for j := -1; j <= 1; j++ {
				v := float64(j)
				line(c, lemon, 4, edge+out*5, y-h*(.76+.043*v), edge+out*15, y-h*(.78+.073*v))
			}
		}
		drawCel(c, art, x, y, h, d)
	}
}

var sleepCels = []celHold{
	{0, 0}, {.76, 1}, {1.47, 2}, {2.13, 3}, {3.36, 4}, {4.84, 5}, {6.21, 4},
	{7.55, 3}, {8.69, 4}, {9.62, 5}, {10.57, 6}, {11.41, 7},
}

func (s *Stage) celSleep(c *gg.Context, t float64) {
	for i := range s.Cast {
		d := 1. - 2*float64(i)
		x, half := 432., 226.
		if len(s.Cast) > 1 {
			x -= 179 * d
			half = 166
		}
		u := s.partnerClock(t, i, .47, 12)
		n := heldCel(u, sleepCels)
		art := s.cel(i, sceneSheets[s.Kind][0], n)
		y := 530.
		hung := s.Kind == Hammock
		if hung {
			anchor := x
			dx, dy, _ := hammockTravel(u)
			x += dx
			y += dy
			for _, offset := range []float64{-half, half} {
				if !s.drawCord(c, point{anchor + offset, 6}, point{x + offset, y - 75}) {
					tube(c, anchor+offset, 6, x+offset, y-75, 7, 0x995326, 0xffb644, 0xffea9b)
				}
				bolt(c, anchor+offset, 8)
				tube(c, x+offset, y-75, x+offset*.78, y-6, 11, 0x155e69, 0x269595, 0x77dac7)
			}
		}
		paddedSurface(c, s.props["cushion"], x, y, half/225, 47)
		contact(c, point{x, y + 3}, half*.82, 13, 0, .36)
		paddedSurface(c, s.props["pillow"], x-d*half*.48, y-18, half*.46/80, 38)
		h := min(353., half*1.84*float64(art.Rect.Dy())/float64(art.Rect.Dx()))
		drawCel(c, art, x, y+4, h, d)
		if hung && s.props["sling"] != nil {
			paddedSurface(c, s.props["sling"], x, y, half/224, 86)
		} else if hung {
			c.MoveTo(x-half, y-75)
			c.QuadraticTo(x, y+64, x+half, y-75)
			c.QuadraticTo(x, y+137, x-half, y-75)
			cloth := gg.NewLinearGradient(x, y-35, x, y+32)
			cloth.AddColorStop(0, ggColor(0x98e7cd))
			cloth.AddColorStop(.5, ggColor(0x269595))
			cloth.AddColorStop(1, ggColor(0x145769))
			c.SetFillStyle(cloth)
			c.Fill()
			for _, off := range []float64{-half, half} {
				bolt(c, x+off, y-75)
			}
		}
		if u < 2.13 || u > 10.57 {
			continue
		}
		for j := 0; j < 2; j++ {
			r := math.Mod(u-2.13+float64(j)*1.5, 3) / 3
			w := math.Sin(pi*r) * 15 * min(ease((u-2.13)/.5), ease((10.57-u)/.5))
			a, b := x-d*(half*.46+38*r+9*math.Sin(6*r)), y-h-28-127*r
			if w > 1 {
				line(c, teal, w*.35, a-w, b-w, a+w, b-w)
				line(c, teal, w*.35, a+w, b-w, a-w, b+w)
				line(c, teal, w*.35, a-w, b+w, a+w, b+w)
			}
		}
	}
}
