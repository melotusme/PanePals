package play

import (
	"image"
	"image/color"
	"math"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// Local coordinates face right. The origin is on the floor, so a planted
// shoe stays still even when the hips drop or the shoulders rotate.
type stancePose struct {
	hip                   point
	front, back           point // shoe centres
	frontAngle, backAngle float64
	hand, free            point // near and far palm centres
	nearElbow, farElbow   point
	gaze, lean, bat       float64
	open                  float64
}

const ground = 518.

func (a stancePose) world(p point, x, d float64) point { return point{x + d*p.x, ground + p.y} }

// Each performer brings its own clothes. The source coordinates follow
// the side-facing 384x416 walking cells. Never choose a costume by slot.
type wardrobe struct {
	head, shirt, shoe, fist *image.RGBA
	sleeve, thigh, shin     *image.RGBA
}

func cell(src image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, 384, 416))
	if src != nil {
		xd.BiLinear.Scale(out, out.Rect, src, src.Bounds(), xd.Src, nil)
	}
	return out
}
func wardrobeFor(f Frames) wardrobe {
	src := cell(f[12])
	face := cell(f[9])
	// Unstructured mascot packs have no separate sleeves or trouser legs.
	if f[Climb] == nil || src.RGBAAt(195, 216).A < 120 || src.RGBAAt(225, 316).A < 120 || src.RGBAAt(298, 92).A > 100 {
		return wardrobe{head: face}
	}
	boot := cell(f[13])
	head := image.NewRGBA(image.Rect(0, 0, 272, 177))
	for y := 0; y < 177; y++ {
		for x := 0; x < 272; x++ {
			col := face.RGBAAt(x+52, y)
			if col.A < 45 || y > 157+int(clamp((float64(x)-100)/78)*18) {
				continue
			}
			head.SetRGBA(x, y, col)
		}
	}
	// Follow the collar, armholes and curved hem, excluding the old arms.
	panel := gg.NewContext(108, 119)
	panel.MoveTo(1, 98)
	panel.CubicTo(12, 77, 9, 38, 28, 2)
	panel.LineTo(80, 9)
	panel.CubicTo(107, 31, 96, 61, 96, 99)
	panel.CubicTo(96, 124, 22, 111, 1, 98)
	panel.ClosePath()
	panel.Clip()
	panel.DrawImage(src, -147, -161)
	shirt := panel.Image().(*image.RGBA)
	shoe := image.NewRGBA(image.Rect(0, 0, 79, 46))
	mask := gg.NewContextForRGBA(shoe)
	mask.Translate(33, 23)
	mask.Scale(1/.89, 1)
	mask.MoveTo(-20, -10)
	mask.CubicTo(-17, -17, 12, -18, 18, -11)
	mask.CubicTo(22, -7, 39, -8, 37, 9)
	mask.CubicTo(35, 22, -13, 21, -19, 14)
	mask.QuadraticTo(-25, 10, -20, -10)
	mask.ClosePath()
	mask.Clip()
	mask.Identity()
	mask.DrawImage(boot, -186, -348)
	// A relaxed, curled hand follows the cuff, including its original shading.
	fist := gg.NewContext(42, 42)
	fist.DrawCircle(21, 21, 19)
	fist.Clip()
	fist.DrawImage(src, -97, -231)
	return wardrobe{head: head, shirt: shirt, shoe: shoe, fist: fist.Image().(*image.RGBA),
		sleeve: clothStrip(src, point{173, 201}, point{126, 236}, 16),
		thigh:  clothStrip(src, point{170, 290}, point{214, 306}, 17),
		shin:   clothStrip(src, point{213, 307}, point{254, 347}, 17)}
}

const seam = "#654536"
const skin = "#FBC190"

// Unroll the printed fabric along the limb. Keep the original stripes,
// motifs and folds when changing the direction of a forearm or shin.
func clothStrip(src *image.RGBA, from, to point, radius float64) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, 128, 64))
	dir := to.sub(from)
	for y := 0; y < 64; y++ {
		v := (float64(y) - 31.5) / 32
		across := point{-dir.y, dir.x}.limit(radius)
		for x := 0; x < 128; x++ {
			p := from.to(to, float64(x)/127).add(point{across.x * v, across.y * v})
			col := src.RGBAAt(int(p.x), int(p.y))
			shade := 1.025 - .18*v*v
			im.SetRGBA(x, y, dyed(col, shade))
		}
	}
	return im
}
func dyed(col color.RGBA, scale float64) color.RGBA {
	tone := func(value uint8) uint8 { return uint8(min(float64(col.A), float64(value)*scale)) }
	return color.RGBA{tone(col.R), tone(col.G), tone(col.B), col.A}
}

type material struct {
	strip                  *image.RGBA
	origin, axis           point
	width, begin, end, dye float64
}

func (m material) ColorAt(x, y int) color.Color {
	u, v := float64(x)-m.origin.x, float64(y)-m.origin.y
	l := max(.01, m.axis.length())
	along := (u*m.axis.x + v*m.axis.y) / l
	normal := (v*m.axis.x - u*m.axis.y) / l
	tx := int(127 * mix(m.begin, m.end, clamp((along+.32*m.width)/(l+.64*m.width))))
	ty := int(63 * clamp(.5+normal/m.width))
	col := m.strip.RGBAAt(tx, ty)
	return dyed(col, m.dye)
}
func cloth(c *gg.Context, im *image.RGBA, a, b point, w, begin, end, dye float64) {
	x, y := c.TransformPoint(a.x, a.y)
	u, v := c.TransformPoint(b.x, b.y)
	c.SetStrokeStyle(material{im, point{x, y}, point{u - x, v - y}, w, begin, end, dye})
	c.SetLineWidth(w)
	c.DrawLine(a.x, a.y, b.x, b.y)
	c.Stroke()
}
func segment(c *gg.Context, a, b point, col string, w float64) {
	line(c, col, w, a.x, a.y, b.x, b.y)
}
func (q point) sub(v point) point { return point{q.x - v.x, q.y - v.y} }
func (q point) length() float64   { return math.Hypot(q.x, q.y) }

// garment draws a curved pattern piece between two joints. Map fabric in
// the direction of the cut so cuffs, folds and print turn with the limb.
func garment(c *gg.Context, a, b point, r0, r1 float64, strip *image.RGBA, lo, hi, dye float64, cuff bool) {
	v := b.sub(a)
	l := v.length()
	if l < 1 {
		return
	}
	x, y := c.TransformPoint(a.x, a.y)
	u, w := c.TransformPoint(b.x, b.y)
	cloth := material{strip, point{x, y}, point{u - x, w - y}, (r0 + r1) * math.Hypot(u-x, w-y) / l, lo, hi, dye}
	c.Push()
	defer c.Pop()
	c.Translate(a.x, a.y)
	c.Rotate(math.Atan2(v.y, v.x))
	// Rounded shoulder, gathers above the cuff, a little ease at the elbow.
	contour := func() {
		c.MoveTo(0, -r0)
		c.CubicTo(l*.29, -r0*1.07, l*.64, -r1*1.17, l*.79, -r1)
		if cuff {
			c.CubicTo(l*.95, -r1*1.16, l+1, -r1, l+2, -r1*.88)
			c.CubicTo(l+7, -r1*.54, l+7, r1*.46, l+2, r1*.88)
			c.QuadraticTo(l*.9, r1*1.18, l*.78, r1)
		} else {
			c.CubicTo(l+r1*1.51, -r1, l+r1*1.23, r1, l*.78, r1)
		}
		c.CubicTo(l*.58, r1*1.21, l*.36, r0*1.13, 0, r0)
	}
	contour()
	c.CubicTo(-1.26*r0, r0, -1.36*r0, -r0, 0, -r0)
	c.ClosePath()
	c.SetFillStyle(cloth)
	c.FillPreserve()
	// The inside of the bend shares cloth. Only trace the outer contour.
	if cuff {
		c.ClearPath()
		contour()
	}
	c.SetRGBA(.27, .14, .09, .64)
	c.SetLineWidth(1.95)
	c.Stroke()
	if cuff {
		c.MoveTo(l-6, -r1*.95)
		c.CubicTo(l-1, -r1*.55, l-2, r1*.6, l-7, r1*.94)
		c.SetRGBA(.28, .13, .08, .39)
		c.SetLineWidth(1.65)
		c.Stroke()
		c.MoveTo(l-4, -r1*.91)
		c.QuadraticTo(l+3, 0, l-5, r1*.85)
		c.SetRGBA(1, .95, .84, .48)
		c.SetLineWidth(2.5)
		c.Stroke()
	}
}

func leg(c *gg.Context, p legPose, k wardrobe, near bool) {
	shade := 1.
	if !near {
		shade = .84
	}
	// The boot is behind the hem. Its axis pivots at the ankle, never
	// at the toe. Clip the old trouser edge from the source shoe.
	c.Push()
	c.Translate(p.foot.x, p.foot.y)
	c.Rotate(p.angle)
	c.Scale(.89, 1)
	c.DrawImage(k.shoe, -33, -23)
	c.Pop()
	garment(c, p.hip, p.knee, 27, 22, k.thigh, 0, 1, shade, false)
	garment(c, p.knee, p.ankle, 21.5, 18.5, k.shin, 0, 1, shade, true)
}
func shirt(c *gg.Context, a stancePose, k wardrobe) {
	c.Push()
	defer c.Pop()
	c.Translate(a.hip.x, a.hip.y)
	c.Rotate(a.lean)
	// Continue the side seam under the arm and round the hem.
	oval(c, "#C98961", 5, -88, 18, 15)
	c.Scale(.96, .99)
	c.DrawImage(k.shirt, -48, -104)
}
func sleeve(c *gg.Context, start, elbow, end point, k wardrobe, near bool) {
	wrist := end.to(elbow, min(.55, 14/max(1., end.sub(elbow).length())))
	shade := 1.
	if !near {
		shade = .87
	}
	garment(c, start, elbow, 20.5, 17, k.sleeve, 0, .55, shade, false)
	garment(c, elbow, wrist, 17, 15.7, k.sleeve, .46, 1, shade, true)
}
func relaxedHand(c *gg.Context, k wardrobe, hand, elbow point) {
	c.Push()
	defer c.Pop()
	c.Translate(hand.x, hand.y)
	c.Rotate(math.Atan2(hand.y-elbow.y, hand.x-elbow.x) - 2.18)
	c.DrawImage(k.fist, -21, -21)
}

// Rounded palm, a folded thumb and four fingers that curl towards the
// palm as a catch closes. In racket space the thumb opposes the fingers.
func palm(c *gg.Context, p point, angle, spread float64, handle bool) {
	c.Push()
	defer c.Pop()
	c.Translate(p.x, p.y)
	c.Rotate(angle)
	oval(c, "#8F5037", 0, 0, 15.5, 14)
	oval(c, "#F1A374", 0, 0, 14, 12.5)
	oval(c, "#FFD09C", -2, -2, 11.5, 10)
	if handle {
		line(c, seam, 13, -20, 0, 22, 0)
		line(c, "#29535F", 10, -21, 0, 21, 0)
		line(c, foam, 3, -20, -5, -20, 5)
	}
	for j := 0; j < 4; j++ {
		v := float64(j)
		y := v*5.8 - 8.7
		x := 12 + spread*(14-.9*math.Abs(y)) - v*.4
		if handle {
			x = v*6.5 - 10
			c.MoveTo(x, -9)
			c.QuadraticTo(x+2, -5, x+1, 3-v*.45)
		} else {
			c.MoveTo(4, y)
			c.QuadraticTo(x*.8, y*(1+.44*spread), x, y*(1+.63*spread)+2-4*spread)
		}
		c.SetHexColor("#955338")
		c.SetLineWidth(7.7)
		c.StrokePreserve()
		c.SetHexColor("#FFC18F")
		c.SetLineWidth(5.6)
		c.Stroke()
	}
	if handle {
		c.MoveTo(-10, 8)
		c.QuadraticTo(-5, 9, 4, 4)
	} else {
		c.MoveTo(-3, -6)
		c.QuadraticTo(1, -11, 10-6*spread, -8-10*spread)
	}
	c.SetLineWidth(10)
	c.SetHexColor("#9A5534")
	c.StrokePreserve()
	c.SetHexColor("#FFD19C")
	c.SetLineWidth(7)
	c.Stroke()
}
func (a stancePose) head(c *gg.Context, k wardrobe) {
	neck := a.hip.add(point{1, -94}.turn(a.lean))
	c.Push()
	defer c.Pop()
	c.Translate(neck.x, neck.y)
	c.Rotate(a.gaze)
	c.Scale(.88, .88)
	c.DrawImageAnchored(k.head, 0, 13, .51, 1)
}

func (a stancePose) draw(c *gg.Context, k wardrobe, kind int) {
	c.SetLineCapRound()
	shoulder := a.hip.add(point{0, -69}.turn(a.lean))
	lead, other := a.shoulders()
	grip := kind == Badminton
	if k.shirt == nil {
		// Keep the whole silhouette and use the same contact points.
		for _, foot := range []point{a.back, a.front} {
			bar(c, gold, 29, a.hip.x, a.hip.y, foot.x, foot.y)
			oval(c, ink, foot.x, foot.y, 29, 19)
			oval(c, gold, foot.x, foot.y, 26, 16)
		}
		for _, hand := range []point{a.free, a.hand} {
			bar(c, milk, 22, shoulder.x, shoulder.y, hand.x, hand.y)
			dot(c, ink, hand.x, hand.y, 18)
			dot(c, milk, hand.x, hand.y, 15)
		}
		c.Push()
		c.Translate(a.hip.x, a.hip.y)
		c.Rotate(a.lean)
		c.Scale(.66, .66)
		c.DrawImage(k.head, -192, -331)
		c.Pop()
		if grip {
			racket(c, a.free, a.racketHead())
			palm(c, a.free, a.bat, 0, true)
		}
		return
	}
	sleeve(c, other, a.farElbow, a.free, k, false)
	if grip {
		racket(c, a.free, a.racketHead())
		palm(c, a.free, a.bat, 0, true)
	} else if kind != Bag && kind != Jianzi && kind != Football {
		relaxedHand(c, k, a.free, a.farElbow)
	} else {
		palm(c, a.free, math.Atan2(a.free.y-a.farElbow.y, a.free.x-a.farElbow.x), .42+.43*a.open, false)
	}
	leg(c, a.lowerBody(false), k, false)
	leg(c, a.lowerBody(true), k, true)
	shirt(c, a, k)
	a.head(c, k)
	sleeve(c, lead, a.nearElbow, a.hand, k, true)
	if kind != Bag && kind != Jianzi && kind != Football && kind != Badminton {
		relaxedHand(c, k, a.hand, a.nearElbow)
		return
	}
	palm(c, a.hand, math.Atan2(a.hand.y-a.nearElbow.y, a.hand.x-a.nearElbow.x), a.open, false)
}
