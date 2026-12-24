package play

import (
	"math"

	"github.com/fogleman/gg"
)

// Local coordinates face the open edge of the stage, with the landing
// point at x=0. The second player has 2.44 seconds before the final cut.
func (s *Stage) farewell(c *gg.Context, i int, t float64) {
	kind := s.actorKind(i)
	rider := func(n int, foot, height float64) {
		im := s.cel(i, sceneSheets[kind][0], n)
		height = min(height, 256*float64(im.Rect.Dy())/float64(im.Rect.Dx()))
		drawCel(c, im, 0, foot, height, 1)
	}
	switch kind {
	case PaperPlane:
		// The rider sits down while the wings unfold, then banks out.
		goTime := clamp((t - .68) / 1.66)
		travel := 706 * goTime * goTime
		c.Translate(travel, 438+18*beat(t, .12, .48, .79)-318*goTime*goTime)
		c.Rotate(.09*math.Sin(2*pi*goTime) - .35*goTime)
		fold := ease(t / .42)
		if s.props["plane"] != nil {
			s.unfold(c, "plane", fold)
		} else {
			paperFold(c, "#91BDDC", -157., -46*fold, 175, -36, -46, 62, -54, 7)
			paperFold(c, "#E7FAFF", -157., -46*fold, 175, -36, -60, 12)
		}
		n := heldCel(t, planePoses)
		rider(n, 4, [...]float64{257, 208, 197, 194, 202, 214, 202, 192}[n])
		if s.props["wing"] != nil {
			s.unfold(c, "wing", fold)
			return
		}
		paperFold(c, "#B5D6F0", -46, 62, -47, 5, 175, -36)
		paperFold(c, "#FFFDF2", -139, 25+26*fold, -47, 1, 175, -36, -42, 37)
		line(c, "#F29D71", 4, -103, 34, 67, -12)
		star(c, -75, 20, 11, coral)
	case SoapBubble:
		// Start sitting on the meniscus. The small bubbles trail the large one.
		v := clamp((t - .67) / 1.70)
		y := 343 - 566*v*v + 12*math.Sin(2*pi*t)
		x := 23 * math.Sin(t*3.8)
		for j := 0; j < 3; j++ {
			a := float64(j)
			q := clamp((t - .35 - .19*a) / 1.45)
			if q > 0 && q < 1 {
				soap(c, (-1+2*float64(j%2))*(151+12*math.Sin(6*q)), 510-551*q, (12+4*a)*math.Sin(pi*q))
			}
		}
		c.Translate(x, y)
		soap(c, 0, 0, 155)
		n := heldCel(t, bubblePoses)
		rider(n, 108+5*math.Sin(2*pi*t), [...]float64{212, 213, 210, 211, 196, 219, 215, 204}[n])
		for _, a := range []float64{.29, 2.17} {
			c.SetHexColor("#FFFAE2")
			c.SetLineWidth(5)
			c.DrawArc(0, 0, 145, a, a+.48)
			c.Stroke()
		}
	case StarTrain:
		// Wheel rotation uses the same travelled distance as the chassis.
		v := clamp((t - .52) / 1.85)
		x := 752 * v * v
		c.Translate(x, 464+2*math.Sin(x/24))
		for j := 0; j < 3; j++ {
			q := math.Mod(t*1.45+float64(j)/3, 1)
			if t < 1.74 {
				star(c, 133-61*q, -107-104*q, 14*math.Sin(pi*q), gold)
			}
		}
		for _, off := range []float64{-93, -40, 64, 118} {
			s.wheel(c, off, 38, x)
		}
		n := heldCel(t, trainPoses)
		rider(n, 1, [...]float64{262, 256, 236, 251, 257, 263, 264, 261}[n])
		if s.prop(c, "train", -168, -114) {
			return
		}
		carPanel(c, -140, -51, 205, 77, 18, teal)
		bar(c, foam, 9, -133, -51, 65, -51)
		carPanel(c, 50, -61, 108, 86, 17, coral)
		carPanel(c, 116, -98, 30, 44, 6, gold)
		bar(c, coral, 10, 109, -99, 152, -99)
		bar(c, gold, 7, -139, 19, 157, 19)
		for _, off := range []float64{-100, -63, -26} {
			dot(c, ink, off, -15, 12)
			dot(c, milk, off, -15, 9)
		}
		star(c, 101, -17, 31, lemon)
		dot(c, milk, 155, -30, 9)
	case MagicHat:
		// Clip the complete drawing at the back of the brim. The foreground
		// band conceals the last step, then the empty hat collapses.
		disappear := ease((t - 1.82) / .54)
		if disappear >= 1 {
			return
		}
		c.Translate(0, 405+101*disappear)
		c.Scale(1-disappear, 1-disappear)
		if !s.prop(c, "brim", -166, -45) {
			oval(c, ink, 0, 0, 158, 37)
			oval(c, "#9277CB", 0, -2, 152, 29)
			oval(c, "#312B54", 0, -1, 124, 22)
		}
		n := heldCel(t, hatPoses)
		dip := ease((t - 1.15) / .63)
		c.Push()
		c.DrawRectangle(-126, -380, 252, 387)
		c.Clip()
		rider(n, 7+260*dip, [...]float64{256, 255, 252, 239, 220, 214, 211, 204}[n])
		c.ResetClip() // gg.Pop intentionally keeps clipping masks.
		c.Pop()
		if !s.prop(c, "hat", -166, -37) {
			carPanel(c, -108, 8, 216, 104, 21, "#5D488F")
			carPanel(c, -108, 36, 216, 31, 6, coral)
			star(c, 0, 53, 29, lemon)
			c.SetHexColor("#AC96EA")
			c.SetLineWidth(12)
			c.DrawEllipticalArc(0, -3, 144, 28, 0, pi)
			c.Stroke()
		}
		for j := 0; j < 9; j++ {
			a := float64(j) * 2.4
			q := clamp((t - 1.32 - .026*float64(j)) / .77)
			if q > 0 && q < 1 {
				star(c, 142*math.Cos(a)*q, -235*q+45*math.Sin(a), 16*math.Sin(pi*q), gold)
			}
		}
	}
}

var planePoses = []celHold{{0, 0}, {.16, 1}, {.29, 2}, {.42, 3}, {.61, 4}, {.84, 5}, {1.15, 6}, {1.39, 7}, {1.61, 4}, {1.82, 5}}
var bubblePoses = []celHold{{0, 0}, {.15, 1}, {.32, 2}, {.51, 3}, {.68, 4}, {.92, 5}, {1.14, 6}, {1.36, 7}, {1.62, 6}}
var trainPoses = []celHold{{0, 0}, {.13, 1}, {.28, 2}, {.44, 3}, {.64, 4}, {.78, 5}, {.99, 6}, {1.19, 5}, {1.39, 7}, {1.63, 6}}
var hatPoses = []celHold{{0, 0}, {.15, 1}, {.32, 2}, {.54, 1}, {.7, 3}, {.86, 4}, {1.05, 5}, {1.21, 6}, {1.38, 7}}

func (s *Stage) unfold(c *gg.Context, name string, fold float64) {
	c.Push()
	c.Scale(1, .55+.45*fold)
	s.prop(c, name, -180, -66)
	c.Pop()
}
func paperFold(c *gg.Context, color string, xy ...float64) {
	c.MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy); i += 2 {
		c.LineTo(xy[i], xy[i+1])
	}
	c.ClosePath()
	c.SetHexColor(color)
	c.FillPreserve()
	c.SetHexColor("#426B8A")
	c.SetLineWidth(4)
	c.Stroke()
}
func carPanel(c *gg.Context, x, y, w, h, r float64, col string) {
	c.DrawRoundedRectangle(x, y, w, h, r)
	c.SetHexColor(col)
	c.FillPreserve()
	c.SetHexColor(ink)
	c.SetLineWidth(6)
	c.Stroke()
}
func soap(c *gg.Context, x, y, r float64) {
	c.DrawCircle(x, y, r)
	c.SetRGBA(.49, .81, 1, .24)
	c.FillPreserve()
	c.SetHexColor("#8BBFD7")
	c.SetLineWidth(min(6, r/6))
	c.Stroke()
	c.SetHexColor("#FFCAE1")
	c.SetLineWidth(min(7, r/6))
	c.DrawArc(x, y, r*.97, 0, pi*.88)
	c.Stroke()
	c.SetHexColor("#FFFDF5")
	c.SetLineWidth(min(11, r/4))
	c.DrawArc(x, y, r*.88, 3.55, 4.24)
	c.Stroke()
	dot(c, "#F1FFFF", x-.2*r, y-.86*r, .046*r)
}
