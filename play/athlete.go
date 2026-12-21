package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// Local coordinates face right. The origin is on the floor, so a planted
// shoe stays still even when the hips drop or the shoulders rotate.
type stancePose struct {
	hip                   point
	front, back           point // ankle centres
	frontAngle, backAngle float64
	hand, free            point // palm centres
	gaze, lean, bat       float64
	open                  float64
}

const ground = 518.

func (a stancePose) world(p point, x, d float64) point { return point{x + d*p.x, ground + p.y} }

// Each performer brings its own clothes. The source coordinates follow
// the side-facing 384x416 walking cells. Never choose a costume by slot.
type wardrobe struct {
	head, shirt, shoe   *image.RGBA
	sleeve, thigh, shin *image.RGBA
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
	draw.Draw(shoe, shoe.Rect, boot, image.Pt(186, 348), draw.Src)
	return wardrobe{head: head, shirt: shirt, shoe: shoe,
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

// Two equal-length links, choosing a knee/elbow on the desired side.
func hinge(a, b point, length, side float64) point {
	v := b.sub(a)
	l := max(1., v.length())
	h := math.Sqrt(max(0, length*length-l*l/4)) * side / l
	return a.to(b, .5).add(point{v.y * h, -v.x * h})
}
func leg(c *gg.Context, hip, foot point, angle float64, k wardrobe, near bool) {
	knee := hinge(hip, foot, 48, .71)
	shade := 1.
	if !near {
		shade = .86
	}
	ankle := foot.add(point{0, -12}.turn(angle))
	segment(c, hip, knee, seam, 51)
	segment(c, knee, ankle, seam, 44)
	cloth(c, k.shin, knee, ankle, 40, 0, 1, shade)
	cloth(c, k.thigh, hip, knee, 47, 0, 1, shade)
	c.Push()
	c.Translate(foot.x, foot.y)
	c.Rotate(angle)
	c.Scale(.82, .86)
	c.DrawImage(k.shoe, -29, -24)
	c.Pop()
}
func shirt(c *gg.Context, a stancePose, k wardrobe) {
	c.Push()
	defer c.Pop()
	c.Translate(a.hip.x, a.hip.y)
	c.Rotate(a.lean)
	c.Scale(.88, .90)
	c.DrawImage(k.shirt, -49, -110)
}
func sleeve(c *gg.Context, start, end point, k wardrobe, near bool) {
	elbow := hinge(start, end, 49, -.85*math.Tanh((end.x-start.x)/30))
	wrist := end.to(elbow, min(.55, 13/max(1., end.sub(elbow).length())))
	shade := 1.
	if !near {
		shade = .88
	}
	segment(c, start, elbow, seam, 40)
	segment(c, elbow, wrist, seam, 36)
	cloth(c, k.sleeve, start, elbow, 36, 0, .51, shade)
	cloth(c, k.sleeve, elbow, wrist, 32, .5, 1, shade)
}
func palm(c *gg.Context, p point, angle, spread float64, handle bool) {
	c.Push()
	defer c.Pop()
	c.Translate(p.x, p.y)
	c.Rotate(angle)
	oval(c, seam, 0, 0, 16, 15)
	oval(c, skin, 0, 0, 14, 13)
	if handle {
		// Wrap the last three fingers over the grip, thumb across the index.
		line(c, seam, 13, -22, 0, 21, 0)
		line(c, "#285D67", 9, -21, 0, 21, 0)
		for j := -1; j <= 1; j++ {
			x := float64(j) * 7
			line(c, seam, 8.8, x-1, -9, x+1, 2)
			line(c, "#FFCC99", 6.3, x-1, -9, x+1, 2)
		}
		line(c, seam, 10, -8, 8, 5, 4)
		line(c, skin, 7, -8, 8, 5, 4)
		return
	}
	for j := -1; j <= 2; j++ {
		y := float64(j)*6 - 3
		x := 13 + spread*(13-math.Abs(y)*.75)
		line(c, "#94563D", 7.3, 5, y, x, y*(1+.47*spread))
		line(c, "#FFCA94", 5.3, 5, y, x, y*(1+.47*spread))
	}
	line(c, "#94563D", 9, -2, -8, 9, -9-9*spread)
	line(c, skin, 6.5, -2, -8, 9, -9-9*spread)
}

func (a stancePose) draw(c *gg.Context, k wardrobe, kind int) {
	c.SetLineCapRound()
	shoulder := a.hip.add(point{0, -69}.turn(a.lean))
	lead := shoulder.add(point{-17, -1})
	other := shoulder.add(point{18, 1})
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
			racket(c, a.hand, a.racketHead())
			palm(c, a.hand, a.bat, 0, true)
		}
		return
	}
	if grip {
		sleeve(c, other, a.hand, k, false)
		racket(c, a.hand, a.racketHead())
		palm(c, a.hand, a.bat, 0, true)
	} else {
		sleeve(c, other, a.free, k, false)
		palm(c, a.free, math.Atan2(a.free.y-other.y, a.free.x-other.x), .35, false)
	}
	leg(c, a.hip.add(point{-15, 0}), a.back, a.backAngle, k, false)
	leg(c, a.hip.add(point{14, 0}), a.front, a.frontAngle, k, true)
	shirt(c, a, k)
	neck := a.hip.add(point{1, -94}.turn(a.lean))
	c.Push()
	c.Translate(neck.x, neck.y)

	c.Rotate(a.gaze)
	c.Scale(.88, .88)
	c.DrawImageAnchored(k.head, 0, 11, .51, 1)
	c.Pop()
	end := a.hand
	if grip {
		end = a.free
	}
	sleeve(c, lead, end, k, true)
	palm(c, end, math.Atan2(end.y-lead.y, end.x-lead.x), a.open, false)
}
