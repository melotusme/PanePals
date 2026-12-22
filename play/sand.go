package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

const sandLight = "#FFE3A4"
const sandDark = "#D98C46"
const sandMid = "#F6BE71"

func shape(c *gg.Context, fill string, edge float64, points ...float64) {
	for i := 0; i < len(points); i += 2 {
		c.LineTo(points[i], points[i+1])
	}
	c.ClosePath()
	c.SetHexColor(fill)
	c.FillPreserve()
	c.SetHexColor(ink)
	c.SetLineWidth(edge)
	c.Stroke()
}

const (
	scoopPeriod  = 1.08
	scoopRelease = .67
	grainSpread  = .14
)

// Dig, lift and tip use a single time base. Sand first leaves the bed,
// then the blade, then settles at the destination, in that order.
func sandCut(u float64) float64    { return ease((u - .26) / .19) }
func sandTipped(u float64) float64 { return clamp((u - scoopRelease) / grainSpread) }
func sandLanding(k int, fraction float64) float64 {
	return float64(k)*scoopPeriod + scoopRelease + .36 + fraction*(grainSpread+.065)
}
func sandSettled(t float64, k int) float64 {
	return clamp((t - sandLanding(k, 0)) / (sandLanding(k, 1) - sandLanding(k, 0)))
}

type shovelStroke struct {
	body         pose
	cell         int
	pivot        point
	angle, scoop float64
	palms        [2]point
	digger       diggingPose
}

func (a shovelStroke) blade(x, y float64) point {
	v := point{x, y}.turn(a.angle)
	v.x *= a.body.dir
	return a.pivot.add(v)
}
func (a shovelStroke) load() point { return a.blade(110, -11) }

func (s *Stage) scoopAt(t, center float64, i int) shovelStroke {
	d := 1. - 2*float64(i)
	period := scoopPeriod * float64(len(s.Cast))
	// The six turns are interleaved only for a pair. Inactive players wait
	// with the blade just above their own divot, looking towards the throw.
	u := 0.
	if t >= float64(i)*scoopPeriod && t < 6*scoopPeriod {
		u = math.Mod(t-float64(i)*scoopPeriod, period)
	}
	reach := ease((u-.02)/.22) * ease((.58-u)/.18)
	throw := beat(u, .43, .68, 1.07)
	nod := .034*math.Sin(4*pi*t/8.5+float64(i)) + .04*reach - .04*throw
	if len(s.Cast) > 1 {
		// Follow the other child's throw down to the sand.
		nod += .13 * beat(u, 1.76, 2.01, 2.16)
	}
	foot := center - 270*d
	// The depth of the cut drives the angle at the hands. On the
	// treasure hunt pull the load back and bank it beside the digger.
	pull := 0.
	if s.Kind == Treasure {
		pull = beat(u, .48, .79, 1.07)
	}
	y := 455 + 36*ease((u-.05)/.24) - 145*ease((u-.38)/.35) + 109*ease((u-.78)/.29) - 23*pull
	scoop := sandCut(u) * (1 - sandTipped(u))
	if i < len(s.sandBodies) && s.sandBodies[i].legs.art != nil {
		digger := diggingMotion(reach, throw, y, nod, pull)
		grip := digger.hand.to(digger.free, .5)
		a := shovelStroke{body: pose{foot: point{foot, 468}, dir: d}, pivot: point{foot + d*grip.x, grip.y}, scoop: scoop, angle: digger.angle, digger: digger}
		a.palms = [2]point{a.blade(-19, 0), a.blade(19, 0)}
		return a
	}
	tilt := .079*reach - .035*throw
	height := 374.
	n := Scoop + 1
	f := s.Cast[i]
	// The hinge is between the two palms. Register both drawings to the
	// same back heel, compensating for their different wrist heights.
	near, far := point{207, 266}, point{253, 260}
	sole := edge(f[n], 60, 312, 180, 360, false, point{120, 340})
	if sole.y > 344 {
		near, far = point{208, 274}, point{237, 270}
	}
	if reach > .8 {
		n = Scoop
		near, far = point{192, 318}, point{220, 313}
		if sole.y > 344 {
			near, far = point{210, 315}, point{230, 310}
		}
		sole = edge(f[n], 60, 314, 180, 360, false, point{120, 340})
		tilt -= .094
	}
	p := pinned(foot-49*d, 468, height, d, tilt, sole.x, sole.y)
	p.nod = nod
	if f[Scoop] == nil {
		n = 0
		p = pose{foot: point{foot, 469}, height: 304, dir: d, tilt: tilt, nod: nod, bend: .21 * reach}
		near, far = point{245, 285}, point{272, 284}
	}
	a := shovelStroke{body: p, cell: n, palms: [2]point{p.mark(near.x, near.y), p.mark(far.x, far.y)}}
	a.pivot = a.palms[0].to(a.palms[1], .5)
	a.angle = math.Asin(max(-.78, min(.79, (y-a.pivot.y)/121)))
	a.scoop = scoop
	return a
}

func (a shovelStroke) draw(im *image.RGBA, c *gg.Context, f Frames, i int, body sandBody) {
	p := a.body
	contact(c, point{p.foot.x, 468}, 87, 12, 0, .28)
	if body.legs.art != nil {
		c.Push()
		c.Translate(p.foot.x, 0)
		c.Scale(p.dir, 1)
		a.digger.draw(c, body)
		c.Pop()
	} else {
		p.paint(im, f[a.cell])
	}
	tip := a.blade(112, 0)
	contact(c, point{tip.x, 476}, 25, 5, 0, .24*ease((473-tip.y)/12)*ease((tip.y-371)/79))
	c.Push()
	c.Translate(a.pivot.x, a.pivot.y)
	c.Scale(p.dir, 1)
	c.Rotate(a.angle)
	col := []string{coral, teal}[i]
	shine := []string{"#FFB895", foam}[i]
	bar(c, "#D99153", 9, -43, 0, 94, 0)
	line(c, lemon, 3, -41, -2, 86, -2)
	bar(c, col, 8, -43, -10, -43, 10)
	line(c, shine, 3, -45, -9, -45, 4)
	shape(c, col, 3, 84, -7, 104, -14, 126, -13, 135, -7, 129, 9, 113, 15, 84, 7)
	line(c, shine, 5, 93, -5, 108, -10)
	line(c, shine, 5, 108, -10, 127, -9)
	line(c, ink, 2, 89, 0, 109, 0)
	if a.scoop > 0 {
		h := a.scoop
		oval(c, sandDark, 110, -9, 23*h, 9*h)
		oval(c, sandLight, 109, -11, 21*h, 9*h)
		for j := 0; j < 9; j++ {
			dot(c, sandDark, 110+h*16*math.Sin(float64(j)*2.3), -10+h*5*math.Cos(float64(j)), 1.3*h)
		}
	}
	c.Pop()
	if body.legs.art != nil {
		c.Push()
		c.Translate(p.foot.x, 0)
		c.Scale(p.dir, 1)
		a.digger.grip(c, body)
		c.Pop()
		return
	}
	for _, at := range a.palms {
		p.fingers(im, f[a.cell], at, 19)
	}
}

func (s *Stage) sand(im *image.RGBA, c *gg.Context, t float64) {
	center := 432.
	if len(s.Cast) == 1 {
		center = 513
	}
	var cuts [2]float64
	filled, removed := 0., 0.
	for k := 0; k < 6; k++ {
		cut := sandCut(t - float64(k)*scoopPeriod)
		cuts[k%len(s.Cast)] += cut
		removed += cut
		filled += sandSettled(t, k)
	}
	// Let the finished construction settle back into the sand between loops.
	reset := ease((t - 7.83) / .65)
	filled *= 1 - reset
	removed *= 1 - reset
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		pit := center - 129*d
		depth := cuts[i] * float64(len(s.Cast)) / 6 * (1 - reset)
		sandPit(c, pit, depth, false)
		var actor sandBody
		if i < len(s.sandBodies) {
			actor = s.sandBodies[i]
		}
		s.scoopAt(t, center, i).draw(im, c, f, i, actor)
		sandPit(c, pit, depth, true)
	}
	switch s.Kind {
	case Castle:
		sandCastle(c, center, t, filled)
	case Treasure:
		buriedChest(c, center, t, removed)
		for i := range s.Cast {
			spill := 0.
			for k := i; k < 6; k += len(s.Cast) {
				spill += sandSettled(t, k)
			}
			h := spill * float64(len(s.Cast)) * (1 - reset)
			if h > 0 {
				sandHeap(c, center-(1-2*float64(i))*168, 516, 14+8*h, 5*h)
			}
		}
	default:
		sandCrab(c, center, t, filled)
		sandHeap(c, center, 495, 48+8*filled, 9+13*filled)
	}
	for k := 0; k < 6; k++ {
		s.spray(c, t, center, k)
	}
}

func (s *Stage) spray(c *gg.Context, t, center float64, k int) {
	start := float64(k)*scoopPeriod + scoopRelease
	if t < start || t > sandLanding(k, 1) {
		return
	}
	i := k % len(s.Cast)
	d := 1 - 2*float64(i)
	// Each pellet inherits the location of the moving blade on its own
	// release frame. Its landing is also the trigger for the surface change.
	for j := 0; j < 27; j++ {
		f := float64(j) / 26
		release := start + f*grainSpread
		end := sandLanding(k, f)
		if t < release || t > end {
			continue
		}
		u := (t - release) / (end - release)
		a := s.scoopAt(release, center, i)
		origin := a.load()
		spread := math.Sin(float64(j) * 2.41)
		arc := 55. + 13*math.Cos(float64(j)*1.71)
		target := point{center + spread*21, 486 - 13*(float64(k)+f)}
		switch s.Kind {
		case Treasure:
			// Spill over the back edge so the load clears the lip on the
			// way down to the nearer bank.
			arc += 24
			origin = a.blade(103, -14)
			prior := k / len(s.Cast)
			target = point{center - 168*d + spread*17, 516 - 5*float64(len(s.Cast))*(float64(prior)+f)}
		case Castle:
			target = castleLanding(center, k, f)
			target.x += spread * 16
		}
		pos := origin.to(target, u)
		pos.y -= 4 * u * (1 - u) * arc
		dot(c, []string{sandDark, sandLight, sandMid, "#E5A053"}[j%4], pos.x, pos.y, 2.5+float64(j%4))
	}
}
