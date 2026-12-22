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
	if i < 0 {
		return point{36, 499}
	}
	offset := 1. - 2*float64(leg)
	return tread(i).add(point{-3 * offset, 3 * offset})
}

type stride struct {
	feet    [2]point
	planted [2]bool
	hip     point
	step    float64
}

// Lift the trailing foot before advancing past the riser. The other
// shoe stays fixed until the new sole has settled and taken the load.
func climbStride(progress float64) stride {
	steps := 8 * clamp(progress)
	j := min(7, int(steps))
	u := steps - float64(j)
	swing := 1 - j%2
	a := stride{step: steps}
	a.feet[j%2] = soleOn(j, j%2)
	a.planted[j%2] = true
	from, to := soleOn(j-1, swing), soleOn(j+1, swing)
	at := from.to(to, ease((u-.22)/.59))
	at.y = mix(from.y, to.y, ease((u-.06)/.54)) - 6*beat(u, .12, .58, .90)
	a.feet[swing] = at
	a.planted[swing] = u <= .06 || u >= .90
	// Let the torso rise with the supporting leg, without bouncing when
	// both shoes touch down.
	low := max(a.feet[0].y, a.feet[1].y)
	high := min(a.feet[0].y, a.feet[1].y)
	// Stand up on the weight-bearing foot, then lower the hips only
	// when both feet have reached the platform.
	height := 92. - 20*ease((steps-6.25)/1.75) - 14*ease((steps-7.35)/.65)
	a.hip = point{(a.feet[0].x+a.feet[1].x)/2 - 3 + 10*(1-ease(steps)), max(low-100, min(low-height, high-51))}
	return a
}

// Two child-height rails, each turning onto a short level deck grip.
type stairRail struct{ start, corner, end point }

var rails = [2]stairRail{
	{point{92, 405}, point{213, 167}, point{271, 166}},
	{point{132, 379}, point{256, 143}, point{302, 136}},
}

func guide(c *gg.Context) {
	for _, r := range rails {
		for j, q := range []point{r.start, r.corner, r.end} {
			bottom := []float64{434., 264., 259.}[j]
			line(c, "#12656B", 10, q.x, q.y, q.x, bottom)
			line(c, "#58C9C3", 6, q.x, q.y, q.x, bottom)
		}
		for i, p := range []point{r.start, r.corner} {
			q := [2]point{r.corner, r.end}[i]
			line(c, "#125858", 12, p.x, p.y, q.x, q.y)
			line(c, teal, 8, p.x, p.y, q.x, q.y)
			line(c, foam, 3, p.x-1, p.y-2, q.x-1, q.y-2)
		}
	}
}

// Project a lightly staggered hand target onto the closest rail segment.
// Keep both grips on the bars as the body moves between treads.
func (r stairRail) grip(target, shoulder point) point {
	best := r.start
	for i, p := range []point{r.start, r.corner} {
		to := [2]point{r.corner, r.end}[i]
		v, w := to.sub(p), target.sub(p)
		projection := func(offset point) float64 { return (v.x*offset.x + v.y*offset.y) / (v.x*v.x + v.y*v.y) }
		center := projection(shoulder.sub(p))
		dist := p.to(to, center).sub(shoulder).length()
		radius := 99 * climbProjection
		if dist > radius {
			continue
		}
		half := math.Sqrt(radius*radius-dist*dist) / v.length()
		lo, hi := max(0., center-half), min(1., center+half)
		if lo > hi {
			continue
		}
		q := p.to(to, max(lo, min(hi, projection(w))))
		if q.sub(target).length() < best.sub(target).length() {
			best = q
		}
	}
	return best
}

func (a stride) climbingPose() (point, stancePose) {
	hip := a.supportedHip(a.hip)
	p := a.legs(hip)
	p.lean = .145 + .035*math.Pow(math.Sin(pi*a.step), 2)
	p.gaze = -.13 + .17*ease((a.step-5.9)/1.7)
	near, far := p.shoulders()
	for i, s := range []point{near, far} {
		d := 1. - 2*float64(i)
		bias := 4 * d * math.Sin(pi*a.step)
		target := hip.add(point{62 + 22*float64(i) + bias, -51 + 14*d - bias})
		shoulder := hip.add(point{climbProjection * (s.x - p.hip.x), climbProjection * (s.y - p.hip.y)})
		q := rails[i].grip(target, shoulder).sub(hip)
		hand := p.hip.add(point{q.x / climbProjection, q.y / climbProjection})
		if a.step < 0 {
			// The waiting child turns, reaches up, then takes the first
			// step only after both hands have settled on the rails.
			hand = s.add(point{30 + 10*float64(i), 47}).to(hand, ease(1+a.step))
		}
		elbow := bendArm(s, hand)
		if i == 0 {
			p.hand, p.nearElbow = hand, elbow
		} else {
			p.free, p.farElbow = hand, elbow
		}
	}
	return hip, p
}

// Sit down between the rails. Keep the near hand on the bar until
// the far leg is over the lip, then brace against the deck to push off.
func sitOnDeck(t float64) (point, stancePose) {
	start, p := climbStride(1).climbingPose()
	sit := ease(t)
	hip := start.to(point{273, track(0).y - 20}, sit)
	p.lean += .12*beat(t, 0, .36, .74) - .18*sit
	p.gaze += .09 * beat(t, 0, .35, .75)
	near, far := p.shoulders()
	for i, foot := range []*point{&p.back, &p.front} {
		lift := ease((t - .19 + .17*float64(i)) / .78)
		d := 1. - 2*float64(i)
		angle := -1.13 * lift
		ankle := p.hip.add(point{-15 + 29*float64(i), 0}).add(link(legLink, 104)).add(link(legLink, 74-4*d))
		held := foot.add(point{(start.x - hip.x) / climbProjection, (start.y - hip.y) / climbProjection})
		*foot = held.to(ankle.add(point{0, 8}.turn(angle)), lift)
		foot.y -= 7 * math.Sin(pi*lift)
		if i == 0 {
			p.backAngle = angle
		} else {
			p.frontAngle = angle
		}
	}
	for i, hand := range []*point{&p.hand, &p.free} {
		release := ease((t - .29 + .28*float64(i)) / .68)
		held := hand.add(point{(start.x - hip.x) / climbProjection, (start.y - hip.y) / climbProjection})
		*hand = held.to(p.hip.add(point{-39 + 56*float64(i), 15}), release)
		hand.x += (34 + 5*float64(i)) * math.Sin(pi*release)
	}
	p.nearElbow, p.farElbow = bendArm(near, p.hand), bendArm(far, p.free)
	return hip, p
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
	if k.shirt != nil {
		hip, p := a.climbingPose()
		p.drawRide(im, k, hip, climbProjection, 1, Slide)
		if a.step < -.08 {
			return
		}
		for i, h := range []point{p.hand, p.free} {
			at := hip.add(point{climbProjection * (h.x - p.hip.x), climbProjection * (h.y - p.hip.y)})
			v := rails[i].corner.sub(rails[i].start)
			if at.x > rails[i].corner.x {
				v = rails[i].end.sub(rails[i].corner)
			}
			wrapRail(c, at, math.Atan2(v.y, v.x))
		}
		return
	}
	const scale = climbScale
	hip := a.hip
	split := 181.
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

// Render at the artwork's native size, then project the whole actor.
// This keeps sleeves and shoes at a constant width through every step.
func (p stancePose) drawRide(dst *image.RGBA, k wardrobe, at point, scale, d float64, kind int) {
	src := image.NewRGBA(image.Rect(0, 0, 400, 440))
	c := gg.NewContextForRGBA(src)
	c.SetLineCapRound()
	c.Translate(200, 264)
	c.Scale(d, 1)
	c.Translate(-p.hip.x, -p.hip.y)
	if kind == Slide || kind == Swing {
		near, far := p.shoulders()
		sleeve(c, far, p.farElbow, p.free, k, false)
		if kind == Slide {
			relaxedHand(c, k, p.free, p.farElbow)
			leg(c, stairLeg(p, true), k, false)
			leg(c, stairLeg(p, false), k, true)
		} else {
			palm(c, p.free, -.46-.74*p.open, .5+.42*p.open, false)
			leg(c, p.lowerBody(false), k, false)
			leg(c, p.lowerBody(true), k, true)
		}
		shirt(c, p, k)
		p.head(c, k)
		sleeve(c, near, p.nearElbow, p.hand, k, true)
		if kind == Slide {
			relaxedHand(c, k, p.hand, p.nearElbow)
		} else {
			palm(c, p.hand, -.42-.76*p.open, .49+.44*p.open, false)
		}
	} else {
		p.draw(c, k, Bounce)
	}
	x, y := int(math.Round(at.x-200*scale)), int(math.Round(at.y-264*scale))
	xd.BiLinear.Scale(dst, image.Rect(x, y, x+int(400*scale), y+int(440*scale)), src, src.Rect, draw.Over, nil)
}

func bendArm(shoulder, palm point) point {
	v := palm.sub(shoulder)
	h := math.Sqrt(max(0., 50*50-(v.x*v.x+v.y*v.y)/4)) / max(v.length(), .01)
	return shoulder.to(palm, .5).add(point{-v.y * h, v.x * h})
}

// The rail passes behind the curled fingers and in front of the cuff.
func wrapRail(c *gg.Context, at point, angle float64) {
	c.Push()
	defer c.Pop()
	c.Translate(at.x, at.y)
	c.Rotate(angle)
	line(c, "#125858", 10, -10, 0, 10, 0)
	line(c, foam, 6, -10, 0, 10, 0)
	for _, x := range []float64{-5, 0, 5} {
		line(c, "#995D42", 7, x, -7, x+1, 2)
		line(c, "#FFC895", 5.2, x, -7, x+1, 2)
	}
	line(c, "#985739", 8, -5, 5, 3, 3)
	line(c, "#FFBC85", 6, -5, 5, 3, 3)
}
