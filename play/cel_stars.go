package play

import (
	"math"

	"github.com/fogleman/gg"
)

// Each four-second strip has its own contact and recovery frames. Positions
// are in local coordinates, x positive towards the inside of the display.
type rimDrawing struct {
	tick   int
	key    string
	cell   int
	height float64
}

func exposed(strip []rimDrawing, tick int) rimDrawing {
	n := 0
	for n+1 < len(strip) && tick >= strip[n+1].tick {
		n++
	}
	return strip[n]
}

var sideStrip = []rimDrawing{
	{0, "peek", 0, 282}, {7, "ridewalk", 0, 271}, {11, "ridewalk", 1, 264},
	{15, "ridewalk", 2, 272}, {19, "ridewalk", 3, 286}, {23, "ridewalk", 4, 270},
	{27, "ridewalk", 5, 264}, {31, "ridewalk", 6, 273}, {35, "peek", 2, 265},
	{41, "peek", 3, 260}, {49, "peek", 4, 258}, {53, "peek", 5, 268},
	{59, "peek", 6, 266}, {63, "peek", 7, 258}, {69, "peek", 6, 266},
	{75, "outer", 6, 275}, {81, "outer", 7, 280}, {87, "outer", 6, 275},
	{94, "peek", 2, 265}, {102, "peek", 1, 279}, {110, "peek", 0, 282},
}
var cloudStrip = []rimDrawing{
	{0, "catch", 0, 281}, {11, "catch", 1, 278}, {20, "kitehelp", 0, 284},
	{27, "kitehelp", 1, 284}, {35, "kitehelp", 2, 291}, {42, "kitehelp", 3, 293},
	{49, "catch", 3, 285}, {54, "catch", 2, 290}, {59, "catch", 4, 275},
	{64, "catch", 5, 250}, {70, "catch", 6, 249}, {75, "catch", 7, 275},
	{82, "kitehelp", 6, 276}, {87, "kitehelp", 4, 294}, {96, "kitehelp", 5, 289},
	{104, "kitehelp", 7, 279}, {110, "kitehelp", 0, 284}, {116, "catch", 0, 281},
}
var leapStrip = []rimDrawing{
	{0, "jump", 0, 288}, {10, "forehead", 0, 287}, {19, "forehead", 2, 266},
	{26, "forehead", 3, 259}, {34, "forehead", 2, 266}, {40, "jump", 1, 251},
	{49, "jump", 2, 279}, {52, "jump", 3, 290}, {58, "jump", 4, 243},
	{63, "jump", 5, 266}, {69, "jump", 6, 291}, {75, "jump", 7, 249},
	{79, "jump", 1, 251}, {84, "jump", 2, 279}, {90, "jump", 0, 288},
	{103, "forehead", 0, 287}, {114, "jump", 0, 288},
}

func rimStar(c *gg.Context, at point, r, angle float64) {
	if r < 1 {
		return
	}
	c.Push()
	defer c.Pop()
	c.Translate(at.x, at.y)
	c.Rotate(angle)
	star(c, 0, 0, r+3, "#CA692A")
	star(c, 0, 0, r, gold)
	star(c, 0, 0, r*.64, lemon)
	dot(c, milk, -r*.09, -r*.1, r*.16)
}

// Scatter starts precisely on the drawing where the hand meets the light.
func stardust(c *gg.Context, at point, age int) {
	if age < 0 || age >= 24 {
		return
	}
	u := float64(age) / 24
	for j := 0; j < 6; j++ {
		a := float64(j)*pi/3 + .28
		dist := (16 + 53*u*(2-u))
		v := at.add(point{dist * math.Cos(a), dist*math.Sin(a) + 27*u*u})
		star(c, v.x, v.y, (1-u)*12, []string{foam, coral, lemon}[j%3])
	}
}

func (s *Stage) starRim(c *gg.Context, t float64) {
	for i := range s.Cast {
		tick := int(s.partnerClock(t, i, 2, 4)*FPS+1e-6) % 120
		u := float64(tick)
		c.Push()
		if s.Kind == StarRight || (s.Kind >= StarTop && i == 1) {
			c.Translate(W, 0)
			c.Scale(-1, 1)
		}
		switch s.Kind {
		case StarLeft, StarRight:
			pose := exposed(sideStrip, tick)
			y, z := 513., 1.24
			if len(s.Cast) == 2 {
				y, z = 253+float64(i)*262, .75
			}
			dist := ease((u-6)/30) - ease((u-92)/21)
			x := 94 + dist*102
			bar(c, teal, 12, 0, y+8, 391, y+8)
			line(c, foam, 4, 0, y+5, 391, y+5)
			bolt(c, 386, y+8)
			bar(c, teal, 7, 8, y+50, 74, y+13)
			im := s.cel(i, pose.key, pose.cell)
			zoom := min(z*pose.height/float64(im.Rect.Dy()), 322./float64(im.Rect.Dx()))
			w := zoom * float64(im.Rect.Dx())
			cx := min(392-w/2, max(w/2+4, x-zoom*celSoleOffset(im)))
			drawCel(c, im, cx, y, zoom*float64(im.Rect.Dy()), 1)
			// The light travels from above the ledge to the pointing fingertip.
			hand := s.cel(i, "peek", 4)
			hz := min(z*258/float64(hand.Rect.Dy()), 322./float64(hand.Rect.Dx()))
			hw := hz * float64(hand.Rect.Dx())
			hx := min(392-hw/2, max(hw/2+4, 196-hz*celSoleOffset(hand)))
			at := point{hx + hw/2 + 3, y - hz*161}
			arc := ease(u / 49)
			light := point{332, y - z*342}.to(at, arc)
			light.y -= 31 * math.Sin(pi*arc)
			rimStar(c, light, 21*ease(u/9)*(1-ease((u-49)/6)), u*.052)
			stardust(c, at, tick-49)
		case StarTop:
			pose := exposed(cloudStrip, tick)
			anchor := 432.
			if len(s.Cast) > 1 {
				anchor = 218
			}
			x := anchor + 23*math.Sin(2*pi*u/120)
			y := 412 + 14*math.Cos(4*pi*u/120) + 10*beat(u, 58, 65, 78)
			for _, off := range []float64{-144, 144} {
				if !s.drawCord(c, point{anchor + off, 7}, point{x + off, y + 34}) {
					tube(c, anchor+off, 7, x+off, y+34, 7, 0x995326, 0xffb644, 0xffea9b)
				}
				bolt(c, anchor+off, 8)
			}
			im := s.cel(i, pose.key, pose.cell)
			zoom := min(pose.height/float64(im.Rect.Dy()), 304./float64(im.Rect.Dx()))
			s.cloudRider(c, im, point{x, y}, zoom, 1, beat(u, 58, 65, 78))
			arc := ease((u - 11) / 32)
			// Target the reaching drawing, not the changing width of
			// the anticipation poses or a fixed distance from the body.
			reach := exposed(cloudStrip, 43)
			hand := s.cel(i, reach.key, reach.cell)
			w, h := float64(hand.Rect.Dx()), float64(hand.Rect.Dy())
			z := min(reach.height/h, 304/w)
			room := max(0, 180-z*w/2)
			offset := min(room, max(-room, z*celSoleOffset(hand)))
			at := point{x - offset + z*w/2, y - .86*z*h}
			light := point{x + 26, 32}.to(at, arc)
			light.x += 36 * math.Sin(pi*arc)
			rimStar(c, light, 25*ease(u/13)*(1-ease((u-43)/8)), u*.047)
			stardust(c, at, tick-43)
		case StarBottom:
			pose := exposed(leapStrip, tick)
			x := 432.
			if len(s.Cast) > 1 {
				x = 218
			}
			flight := clamp((u - 51) / 24)
			rise := 151 * 4 * flight * (1 - flight)
			y := H - 14.
			shade(c, x, y, 87-.28*rise)
			im := s.cel(i, pose.key, pose.cell)
			zoom := min(pose.height/float64(im.Rect.Dy()), 349./float64(im.Rect.Dx()))
			offset := min(35., max(-35., zoom*celSoleOffset(im)))
			if rise > 0 {
				offset = 0
			}
			drawCel(c, im, x-offset, y-rise, zoom*float64(im.Rect.Dy()), 1)
			travel := clamp((u-63)/64 + .5)
			at := point{x + 180 - 360*travel, y - 25 - 6*math.Abs(math.Sin(u*pi/10))}
			rimStar(c, at, 24*ease((u-14)/14)*(1-ease((u-95)/14)), -u*.16)
			if tick >= 75 && tick < 87 {
				for _, d := range []float64{-1, 1} {
					age := float64(tick - 75)
					oval(c, lemon, x+d*(68+age*5), y-4-age, 13-age, 7-.55*age)
				}
			}
		}
		c.Pop()
	}
}
