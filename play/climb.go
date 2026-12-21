package play

import (
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// The six tread tops use exactly the centers, depth and half-thickness
// of the staircase in tools/playground.py. Two short steps finish on deck.
func tread(i int) point {
	if i <= 0 {
		return project(55, 21, 0)
	}
	if i >= 7 {
		return project(226+23*float64(i-7), 144, 212)
	}
	r := float64(i-1) / 5
	return project(78+121*r, 38+106*r, 17+183*r+6.5)
}
func soleOn(i, leg int) point {
	offset := 1. - 2*float64(leg)
	return tread(i).add(point{-3 * offset, 3 * offset})
}

type stride struct {
	feet    [2]point
	planted [2]bool
	hip     point
}

// Lift the trailing foot before advancing past the riser. The other
// shoe stays fixed until the new sole has settled and taken the load.
func climbStride(progress float64) stride {
	steps := 8 * clamp(progress)
	j := min(7, int(steps))
	u := steps - float64(j)
	swing := 1 - j%2
	var a stride
	a.feet[j%2] = soleOn(j, j%2)
	a.planted[j%2] = true
	from, to := soleOn(j-1, swing), soleOn(j+1, swing)
	at := from.to(to, ease((u-.32)/.54))
	at.y = mix(from.y, to.y, ease((u-.06)/.54)) - 6*beat(u, .12, .58, .90)
	a.feet[swing] = at
	a.planted[swing] = u <= .06 || u >= .90
	// Let the torso rise with the supporting leg, without bouncing when
	// both shoes touch down.
	low := max(a.feet[0].y, a.feet[1].y)
	high := min(a.feet[0].y, a.feet[1].y)
	a.hip = point{(a.feet[0].x+a.feet[1].x)/2 - 5, max(low-100, min(low-72+15*ease((steps-5.5)/1.5), high-51))}
	return a
}

// The far hand runs along a child-height rail up to the rear deck grip.
func gripX(y float64) float64 { return 246 - (y-177)*.61 }
func guide(c *gg.Context) {
	bar(c, teal, 8, gripX(406), 406, 246, 177)
	bar(c, foam, 6, gripX(406), 406, 90, 404)
	bolt(c, gripX(406), 406)
	bar(c, teal, 8, 246, 177, 292, 159)
	bolt(c, 292, 159)
}

func (a stride) paint(im *image.RGBA, c *gg.Context, f Frames, k wardrobe) {
	for i, on := range a.planted {
		if on {
			contact(c, a.feet[i], 16, 4, 0, .56)
		}
	}
	src, ok := f[Climb].(*image.RGBA)
	if !ok || src.Rect != image.Rect(0, 0, 384, 416) {
		// Basic packs provide only a walk cycle.
		i := 0
		if !a.planted[i] || a.planted[1] && a.feet[1].y > a.feet[0].y {
			i = 1
		}
		p := pose{foot: a.feet[i], height: 204, dir: 1}
		p.paint(im, f[9+i*3])
		return
	}
	const scale = climbScale
	// Use actual soles and palm in the imported cell. The child facing
	// right has the near leg to the left of the trouser seam.
	palm := edge(src, 253, 120, 348, 210, true, point{308, 160})
	split := 181.
	y := a.hip.y + (palm.y-235)*scale
	x := gripX(y) - (palm.x-23-split)*scale
	x = max(a.hip.x-6, min(a.hip.x+6, x))
	hip := point{x, a.hip.y}
	if k.shirt != nil {
		hip.x -= 6
		hip = a.supportedHip(hip)
		a.paintLegs(im, hip, k)
		c.Push()
		c.Translate(hip.x, hip.y)
		c.Scale(climbScale, climbScale)
		c.MoveTo(-181, -235)
		c.LineTo(181, -235)
		c.LineTo(181, -18)
		c.LineTo(64, -18)
		c.CubicTo(55, 34, -62, 20, -65, -12)
		c.LineTo(-181, -12)
		c.ClosePath()
		c.Clip()
		c.DrawImage(src, -181, -271)
		c.Pop()
		return
	}
	// Lower-body scanlines are articulated separately, far leg first.
	// Keep the sock rigid and absorb joint bend above the ankle.
	for _, i := range []int{1, 0} {
		l, r := 70, 181
		if i == 1 {
			l, r = 181, 286
		}
		sole := edge(src, l, 286, r, 360, false, point{float64(l+r) / 2, 343})
		foot := a.feet[i]
		ankle := foot.y - 15
		for row := int(hip.y); row < int(foot.y); row++ {
			v := float64(row) - hip.y
			u := clamp(v / (ankle - hip.y))
			sy := mix(235, sole.y-15/scale, u)
			if u == 1 {
				sy = sole.y + (float64(row)-foot.y)/scale
			}
			dx := mix(hip.x, foot.x-(sole.x-split)*scale, ease(u)) + 2*math.Sin(pi*u)
			climbRow(im, src, row, dx, sy, l, r)
		}
	}
	for row := int(hip.y - 235*scale); row < int(hip.y); row++ {
		climbRow(im, src, row, hip.x, 235+(float64(row)-hip.y)/scale, 0, 362)
	}
}

const climbScale = .57

func climbRow(im, src *image.RGBA, row int, x, sy float64, l, r int) {
	const scale = climbScale
	if row < 0 || row >= H || sy < 0 || sy >= 362 {
		return
	}
	for dst := max(0, int(x+float64(l-181)*scale)); dst < min(W, int(x+float64(r-181)*scale)); dst++ {
		sx := int((float64(dst)-x)/scale + 181)
		off := src.PixOffset(sx+11, int(sy)+36)
		pix := src.Pix[off : off+4]
		if pix[3] == 0 {
			continue
		}
		j := im.PixOffset(dst, row)
		for k := 0; k < 4; k++ {
			im.Pix[j+k] = pix[k] + uint8(int(im.Pix[j+k])*(255-int(pix[3]))/255)
		}
	}
}

// Size both legs together in the same projection. A foot target is the
// underside of its shoe, so the knee bends forward toward the next step.
const climbProjection = .75

// The leg on the lower tread sets the limit on how far the pelvis
// can rise. Keep a small bend in that knee while lifting the other shoe.
func (a stride) supportedHip(hip point) point {
	for i, sole := range a.feet {
		off := []float64{-15, 14}[i]
		dx := (sole.x-hip.x)/climbProjection - off
		reach := math.Sqrt(max(0., math.Pow(2*legLink-1, 2)-dx*dx))
		hip.y = max(hip.y, sole.y-climbProjection*(reach+27))
	}
	return hip
}

func (a stride) legs(hip point) stancePose {
	p := stancePose{hip: point{96, 58}}
	for i, sole := range a.feet {
		foot := p.hip.add(point{(sole.x - hip.x) / climbProjection, (sole.y-hip.y)/climbProjection - 19})
		if i == 0 {
			p.back = foot
		} else {
			p.front = foot
		}
	}
	return p
}

// With the heel tucked up, the knee opens laterally. Shorten both
// projected links equally rather than folding the ankle back on itself.
func stairLeg(p stancePose, front bool) legPose {
	q := p.lowerBody(front)
	mid := q.hip.to(q.ankle, .5)
	offset := q.knee.sub(mid)
	shin := q.ankle.sub(mid)
	const maxSlope = 1.05
	if den := offset.x + maxSlope*offset.y; den > 0 {
		q.knee = mid.to(q.knee, clamp((shin.x+maxSlope*shin.y)/den))
	}
	return q
}

func (a stride) paintLegs(dst *image.RGBA, hip point, k wardrobe) {
	p := a.legs(hip)
	src := image.NewRGBA(image.Rect(0, 0, 248, 200))
	c := gg.NewContextForRGBA(src)
	c.SetLineCapRound()
	leg(c, stairLeg(p, true), k, false)
	leg(c, stairLeg(p, false), k, true)
	x, y := int(hip.x-p.hip.x*climbProjection), int(hip.y-p.hip.y*climbProjection)
	xd.BiLinear.Scale(dst, image.Rect(x, y, x+186, y+150), src, src.Rect, draw.Over, nil)
}
