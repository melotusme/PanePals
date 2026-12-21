package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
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
	a.hip = point{(a.feet[0].x+a.feet[1].x)/2 - 5, min(low-64+19*ease((steps-5.5)/1.5), high-43)}
	return a
}

// The far hand runs along a child-height rail up to the rear deck grip.
func gripX(y float64) float64 { return 271 - (y-177)*.61 }
func guide(c *gg.Context) {
	bar(c, teal, 8, gripX(406), 406, 271, 177)
	bar(c, foam, 6, gripX(406), 406, 112, 404)
	bolt(c, gripX(406), 406)
	bolt(c, 271, 177)
}

func (a stride) paint(im *image.RGBA, c *gg.Context, f Frames) {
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
	x = max(a.hip.x-16, min(a.hip.x+16, x))
	hip := point{x, a.hip.y}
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
