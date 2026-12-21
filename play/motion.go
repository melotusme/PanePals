package play

import (
	"image"
	"image/draw"
	"math"
)

// Pose coordinates use a 384 x 416 canvas. The arms and head can follow
// through independently while the ankle stays on the support.
type point struct{ x, y float64 }

func (p point) add(q point) point { return point{p.x + q.x, p.y + q.y} }
func (p point) turn(a float64) point {
	sn, cs := math.Sincos(a)
	return point{p.x*cs - p.y*sn, p.x*sn + p.y*cs}
}
func mix(a, b, t float64) float64           { return a + (b-a)*t }
func (p point) to(q point, t float64) point { return point{mix(p.x, q.x, t), mix(p.y, q.y, t)} }
func beat(t, start, peak, end float64) float64 {
	return ease((t-start)/(peak-start)) * ease((end-t)/(end-peak))
}

// bend is the knee compression, tilt rotates about the support, nod about
// the neck. reach moves the inner wrist, tapering to zero at the shoulder.
type pose struct {
	foot                                point
	height, dir, tilt, nod, bend, plant float64
	kick                                float64
	reach, scoop                        point
}

// Bound offsets in source pixels before both prop placement and rasterization.
// Larger requests used to fold the sampling grid over itself at the wrist.
func (p pose) bounded() pose {
	p.bend = min(.24, max(0., p.bend))
	p.kick = min(14., max(0., p.kick))
	p.plant = min(.32, max(0., p.plant))
	p.nod = min(.055, max(-.055, p.nod))
	p.reach = p.reach.limit(10)
	p.scoop = p.scoop.limit(7)
	return p
}
func (v point) limit(radius float64) point {
	if n := math.Hypot(v.x, v.y); n > radius {
		return point{v.x * radius / n, v.y * radius / n}
	}
	return v
}

func (p pose) local(x, y float64) point {
	p = p.bounded()
	scale := p.height / 416
	return p.foot.add(point{x * scale * p.dir, (y + 48*p.bend) * scale}.turn(p.tilt * p.dir))
}
func (p pose) wrist(x, y float64) point {
	p = p.bounded()
	return p.local(x+p.reach.x, y+p.reach.y)
}

func (p pose) paint(dst *image.RGBA, src image.Image) {
	p = p.bounded()
	// Inverse skinning in pose space. Sample premultiplied colour once, even
	// where the neck, sleeve and knee weights overlap.
	im, ok := src.(*image.RGBA)
	if !ok {
		im = image.NewRGBA(src.Bounds())
		draw.Draw(im, im.Bounds(), src, src.Bounds().Min, draw.Src)
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	sx, sy := float64(w)/384, float64(h)/416
	r := 416 / p.height
	sn, cs := math.Sincos(p.tilt * p.dir)
	ns, nc := math.Sincos(p.nod)

	area := image.Rect(int(p.foot.x-.8*p.height), int(p.foot.y-1.13*p.height), int(p.foot.x+.8*p.height)+1, int(p.foot.y+.2*p.height)+1).Intersect(dst.Bounds())
	for j := area.Min.Y; j < area.Max.Y; j++ {
		dy := (float64(j) + .5 - p.foot.y) * r
		for i := area.Min.X; i < area.Max.X; i++ {
			dx := (float64(i) + .5 - p.foot.x) * r
			x, y := (cs*dx+sn*dy)*p.dir, cs*dy-sn*dx
			if y > 19+p.kick || y < -425 || x < -225 || x > 225 {
				continue
			}
			// Reach for the pavement with the trailing foot only. The
			// supporting foot, waist and both grips stay on the scooter.
			if p.kick > 0 && y > -149 && x < 4 {
				y -= p.kick * ease((-x+4)/63) * ease((y+149)/145)
			}
			if p.bend != 0 {
				// Fold the lower leg out as the hips drop, with zero displacement at the sole.
				leg := clamp((y + 132 - 48*p.bend) / (132 - 48*p.bend))
				x -= 18 * p.bend * 4 * leg * (1 - leg) * max(-1., min(1., x/45))
				y -= 48 * p.bend * (1 - leg)
			}
			// The side stance starts with the back heel raised. Lower the
			// rear shin on the catch and lift it during the follow-through.
			if p.plant > 0 && x < 0 && y > -145 {
				w := p.plant * ease((-x-5)/46) * ease((y+145)/102)
				y -= 37 * w
				x -= 7 * w
			}
			if p.scoop != (point{}) {
				w := ease((x-5)/55) * ease((-y-17)/36) * ease((y+160)/73)
				x -= p.scoop.x * w
				y -= p.scoop.y * w
			}
			if p.reach != (point{}) {
				weight := ease((x+10)/64) * ease((-y-78)/58) * ease((y+260)/62)
				x -= weight * p.reach.x
				y -= weight * p.reach.y
			}
			if p.nod != 0 && y < -155 {
				a := ease((-y - 155) / 83)
				x, y = x+a*((nc-1)*x+ns*(y+202)), y+a*((nc-1)*(y+202)-ns*x)
			}
			u, v := (x+192)*sx-.5, (y+398)*sy-.5
			if u < 0 || v < 0 || u >= float64(w) || v >= float64(h) {
				continue
			}
			a, b := int(u), int(v)
			m := b*im.Stride + 4*a
			right, down := 4, im.Stride
			if a == w-1 {
				right = 0
			}
			if b == h-1 {
				down = 0
			}
			top, bot := im.Pix[m:m+right+4], im.Pix[m+down:m+down+right+4]
			if top[3]|top[right+3]|bot[3]|bot[right+3] == 0 {
				continue
			}
			fu, fv := int((u-float64(a))*256), int((v-float64(b))*256)
			off := dst.PixOffset(i, j)
			d := dst.Pix[off : off+4]
			inv := 0
			for k := 3; k >= 0; k-- {
				t := int(top[k])*(256-fu) + int(top[right+k])*fu
				btm := int(bot[k])*(256-fu) + int(bot[right+k])*fu
				val := (t*(256-fv) + btm*fv + 32768) >> 16
				if k == 3 {
					inv = 255 - val
				}
				d[k] = uint8(val + (int(d[k])*inv+127)/255)
			}
		}
	}
}

// The two actors meet at the same inner palm. The outer feet can fan
// out independently without pulling the hands apart.
func duet(dst *image.RGBA, cast Cast, pivot point, height, bend, sway, open float64) {
	enhanced := true
	for _, f := range cast {
		enhanced = enhanced && f[Scoop] != nil
	}
	for i, f := range cast {
		d := 1. - 2*float64(i)
		if enhanced {
			n := Scoop + 6
			if open > .087 {
				n++
			}
			palm := edge(f[n], 254, 94, 360, 187, true, point{313, 141})
			// Meet at the palm, not the tips of the outstretched fingers.
			// Scale about this shared grip so differently drawn soles reach
			// the same trampoline at touchdown without moving either wrist.
			palm.x -= 25
			if len(cast) == 1 {
				palm.x = 181
			}
			sole := edge(f[n], 30, 228, 333, 361, false, point{181, 334})
			tilt := open*.34 + d*sway*.68
			crouch := min(.24, bend*.4)
			h := 1.18 * height
			down := point{(sole.x - palm.x) * d, sole.y - palm.y - 48*crouch}.turn(tilt * d)
			distance := height * (.54 - .115*bend)
			if down.y > 0 {
				grounded := min(height*1.28, max(height*1.05, distance*416/down.y))
				h = mix(grounded, h, ease(open/.087))
			}
			p := pinned(pivot.x, pivot.y-distance, h, d, tilt, palm.x, palm.y)
			p.bend = crouch
			p.foot.y -= 48 * crouch * h / 416
			p.nod = -.05*open - .33*d*sway
			if len(cast) == 1 {
				p.paint(dst, f[n])
				continue
			}
			// Hide spread fingertips behind the opposite palm. The second
			// hand covers only the inside of the first, keeping both cuffs.
			clip := dst.Bounds()
			if i == 0 {
				clip.Max.X = int(pivot.x + height*.044)
			} else {
				clip.Min.X = int(pivot.x - height*.022)
			}
			p.paint(dst.SubImage(clip).(*image.RGBA), f[n])
			continue
		}
		p := pose{height: height, dir: d, bend: bend, tilt: open + d*sway, nod: -.55*open - .7*d*sway}
		hand := p.local(116, -324)
		if len(cast) == 1 {
			hand.x = 0
		}
		p.foot = point{pivot.x - hand.x, pivot.y + (-324+48*bend)*height/416 - hand.y}
		p.paint(dst, f[16])
	}
}
