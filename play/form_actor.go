package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// Each fragment has two pivots in the source artwork. The same cutout is
// placed on the moving skeleton throughout the form, including between poses.
type formPart struct {
	art  *image.RGBA
	a, b point
}

type formArt struct {
	head, blink, body, pelvis, thigh, shin, shoe, upper, lower, palm, fist formPart
	relaxed                                                                bool
}

func buildFormArt(cast Cast) []formArt {
	arts := make([]formArt, len(cast))
	for i, f := range cast {
		if f[0] == nil || f[9] == nil || f[16] == nil {
			continue
		}
		face, walk, stand := cell(f[0]), cell(f[9]), cell(f[16])
		// Require the standard front-facing hands-up drawing. Other packs
		// keep their existing sheet animation without guessing at anatomy.
		if stand.RGBAAt(92, 77).A < 150 || stand.RGBAAt(287, 77).A < 150 || stand.RGBAAt(191, 366).A > 50 || stand.RGBAAt(190, 222).A < 160 || face.RGBAAt(192, 149).A < 140 || face.RGBAAt(65, 99).A > 50 {
			continue
		}
		a := cutFormArt(face, walk, stand)
		// Only the eye area changes during a blink. Keep the hair, nose
		// and mouth registered to the neutral portrait.
		if f[1] != nil {
			eyes := cell(f[1])
			a.blink = a.head
			ctx := gg.NewContext(a.head.art.Rect.Dx(), a.head.art.Rect.Dy())
			ctx.DrawImage(a.head.art, 0, 0)
			x := a.head.a.x
			ctx.DrawEllipse(x, a.head.a.y-81, 62, 20)
			ctx.Clip()
			ctx.DrawImage(eyes, int(x)-194, 0)
			a.blink.art = ctx.Image().(*image.RGBA)
		}
		if f[FormA+4] != nil {
			palm := cell(f[FormA+4])
			if stand.RGBAAt(125, 378).A < 80 {
				a.palm = formCut(palm, point{284, 188}, point{291, 145}, 273, 137, 316, 137, 313, 181, 293, 191, 282, 194, 274, 188, 271, 169)
			} else {
				a.palm = formCut(palm, point{298, 195}, point{303, 150}, 282, 138, 334, 138, 328, 183, 312, 196, 300, 201, 289, 200, 284, 189, 283, 167)
			}
			a.relaxed = true
		}
		arts[i] = a
	}
	return arts
}

func formCut(src *image.RGBA, a, b point, poly ...float64) formPart {
	lo, hi := image.Pt(384, 416), image.Pt(0, 0)
	for i := 0; i < len(poly); i += 2 {
		x, y := int(poly[i]), int(poly[i+1])
		lo.X, lo.Y = min(lo.X, x), min(lo.Y, y)
		hi.X, hi.Y = max(hi.X, x), max(hi.Y, y)
	}
	c := gg.NewContext(hi.X-lo.X, hi.Y-lo.Y)
	c.Translate(-float64(lo.X), -float64(lo.Y))
	for i := 0; i < len(poly); i += 2 {
		c.LineTo(poly[i], poly[i+1])
	}
	c.ClosePath()
	c.Clip()
	c.DrawImage(src, 0, 0)
	offset := point{float64(lo.X), float64(lo.Y)}
	return formPart{c.Image().(*image.RGBA), a.sub(offset), b.sub(offset)}
}

func cutFormArt(face, walk, stand *image.RGBA) formArt {
	var r formArt
	// The two front atlas layouts differ in the position of the neck,
	// cuffs and ankles. Detect the narrower stance by the ankle contour.
	narrow := stand.RGBAAt(125, 378).A < 80
	if narrow {
		r.head = formCut(face, point{194, 249}, point{194, 22}, 55, 0, 335, 0, 335, 245, 273, 245, 253, 230, 236, 238, 212, 250, 190, 254, 167, 250, 146, 237, 113, 229, 57, 245)
		r.body = formCut(stand, point{190, 275}, point{190, 177}, 141, 183, 156, 169, 181, 178, 199, 179, 228, 171, 240, 181, 243, 211, 253, 274, 220, 283, 157, 283, 129, 274, 139, 219)
		r.pelvis = formCut(stand, point{190, 279}, point{190, 301}, 144, 270, 236, 270, 236, 293, 216, 300, 168, 300, 144, 294)
		r.thigh = formCut(stand, point{165, 279}, point{164, 323}, 137, 269, 190, 275, 189, 303, 187, 332, 177, 342, 145, 342, 133, 333)
		r.shin = formCut(stand, point{164, 323}, point{165, 364}, 136, 316, 150, 304, 176, 304, 188, 316, 188, 367, 134, 367)
		r.shoe = formCut(stand, point{165, 364}, point{165, 396}, 127, 358, 190, 358, 190, 408, 127, 408)
		r.upper = formCut(stand, point{145, 180}, point{119, 144}, 93, 124, 112, 117, 127, 120, 153, 163, 158, 187, 143, 199, 127, 187)
		r.lower = formCut(stand, point{119, 144}, point{96, 89}, 69, 91, 109, 76, 135, 143, 128, 156, 104, 158)
		r.palm = formCut(stand, point{96, 89}, point{84, 53}, 45, 30, 118, 30, 117, 70, 108, 84, 87, 95, 45, 95)
	} else {
		r.head = formCut(face, point{194, 227}, point{194, 22}, 74, 0, 310, 0, 310, 203, 246, 205, 226, 220, 193, 232, 165, 224, 139, 207, 74, 202)
		r.body = formCut(stand, point{193, 261}, point{193, 157}, 134, 169, 149, 149, 176, 159, 204, 161, 234, 151, 248, 168, 252, 198, 259, 257, 225, 268, 160, 268, 126, 258, 133, 202)
		r.pelvis = formCut(stand, point{193, 263}, point{193, 292}, 143, 255, 244, 255, 231, 293, 208, 301, 181, 301, 152, 290)
		r.thigh = formCut(stand, point{163, 266}, point{148, 314}, 134, 253, 190, 271, 187, 302, 168, 332, 122, 331, 116, 316)
		r.shin = formCut(stand, point{148, 314}, point{131, 361}, 121, 302, 140, 293, 169, 296, 174, 315, 151, 366, 93, 366)
		r.shoe = formCut(stand, point{131, 361}, point{131, 393}, 86, 355, 160, 355, 160, 405, 86, 405)
		r.upper = formCut(stand, point{141, 175}, point{115, 143}, 84, 126, 99, 117, 125, 115, 149, 157, 159, 178, 141, 193, 123, 190)
		r.lower = formCut(stand, point{115, 143}, point{101, 102}, 79, 105, 117, 88, 135, 137, 128, 155, 103, 161)
		r.palm = formCut(stand, point{101, 102}, point{89, 63}, 53, 40, 127, 40, 125, 83, 114, 98, 87, 108, 50, 108)
	}
	r.fist = formCut(walk, point{271, 238}, point{299, 238}, 271, 212, 313, 212, 313, 265, 270, 265)
	r.upper.trim(17, 17)
	r.lower.trim(17, 17)
	r.thigh.trim(23, 23)
	r.shin.trim(23, 23)
	return r
}

// A rigid piece (head, hand, shoe) gets one uniform scale, never a
// changing width or height. Pivots are mirrored with the rest of the pose.
func (p formPart) place(c *gg.Context, a, b point, width float64, mirror bool) {
	dir := p.b.sub(p.a)
	dst := b.sub(a)
	c.Push()
	defer c.Pop()
	c.Translate(a.x, a.y)
	c.Rotate(math.Atan2(dst.y, dst.x))
	if mirror {
		width = -width
	}
	c.Scale(dst.length()/dir.length(), width)
	c.Rotate(-math.Atan2(dir.y, dir.x))
	c.DrawImage(p.art, -int(p.a.x), -int(p.a.y))
}

// Wrap each cut at its pivot along the outline of the sleeve or trouser
// leg. The two rounded margins overlap even in a deeply folded guard.
func (p *formPart) trim(start, end float64) {
	axis := p.b.sub(p.a)
	size := axis.length()
	for y := 0; y < p.art.Rect.Dy(); y++ {
		for x := 0; x < p.art.Rect.Dx(); x++ {
			v := point{float64(x) + .5, float64(y) + .5}.sub(p.a)
			t := (v.x*axis.x + v.y*axis.y) / size
			n := (v.x*axis.y - v.y*axis.x) / size
			r := mix(start, end, clamp(t/size))
			extra := max(-t, t-size, 0.)
			if math.Hypot(n, extra) > r {
				i := y*p.art.Stride + x*4
				clear(p.art.Pix[i : i+4])
			}
		}
	}
}
