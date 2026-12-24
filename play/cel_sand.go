package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// The hands, handle and shovel are inked into one drawing. Register the
// shoes, allowing the digging edge to pass below the sole in poses 1–3.
// Measurements are relative to the trimmed atlas, in source pixels.
type beachDrawing struct {
	art       *image.RGBA
	base      point
	zoom, dir float64
}

func (b beachDrawing) paint(c *gg.Context) {
	drawCel(c, b.art, b.base.x, b.base.y, b.zoom*float64(b.art.Rect.Dy()), b.dir)
}
func (b beachDrawing) fromRight(dx, dy float64) point {
	return b.base.add(point{b.dir * b.zoom * (float64(b.art.Rect.Dx())*.5 - dx), -b.zoom * dy})
}

func sandExposure(u float64) int {
	for n, end := range [...]float64{.075, .18, .29, .43, .55, .67, .82, .94} {
		if u < end {
			return n
		}
	}
	if u < 1.035 {
		return 4
	}
	return 0
}

const (
	sandFloor    = 475.
	stanceOffset = 261.
	reach        = 126.
)

func (s *Stage) scoopDrawing(i, n int, center float64) (beachDrawing, point) {
	art := s.cel(i, "sand", n)
	// Fixed magnification across the whole sheet preserves changes in
	// silhouette as the child leans down and straightens again.
	z := .89
	d := 1. - 2*float64(i)
	foot := center - stanceOffset*d
	// Register the back heel, not the centre of the bounding box. Loose
	// hair moves the left crop edge by up to 26px in the second layout.
	ankle := [...]float64{78, 86, 94, 89, 80, 77, 76, 79}[n]
	overhang := [...]float64{2, 6, 8, 7, 2, 1, 1, 2}[n]
	if s.cel(i, "sand", 0).Rect.Dy() > 294 {
		ankle = [...]float64{82, 83, 92, 95, 82, 96, 102, 93}[n]
		overhang = [...]float64{1, 5, 9, 7, 2, 1, 2, 2}[n]
	}
	b := beachDrawing{art, point{foot + d*z*(float64(art.Rect.Dx())*.5-ankle), sandFloor + z*overhang}, z, d}
	// Mark the bowl at contact and lift. The last mark is just inside
	// the upturned edge, at the actual point of release.
	rim := [...]float64{30, 20, 16, 20, 78, 135, 182, 110}[n]
	return b, b.fromRight(28, rim)
}

// After the sixth scoop the two games use different complete drawings.
// The second player finishes pouring just before picking up the prop.
func beachFinish(kind, i int, t float64) (frame int, u float64) {
	u = t - 6.38 - .10*float64(i)
	if u < 0 {
		return -1, u
	}
	if kind == Castle {
		// Invert, press, two pats, release the mould, hold and lower.
		for j, end := range [...]float64{.14, .28, .42, .57, .69, .81, .93, 1.07, 1.24, 1.68, 1.81, 1.94, 2.01} {
			if u < end {
				return [...]int{0, 1, 2, 3, 4, 5, 4, 5, 6, 7, 6, 2, 0}[j], u
			}
		}
	}
	if kind == Treasure {
		// Discover the stone, cup it in both hands and lift it to the light.
		for j, end := range [...]float64{.18, .34, .50, .62, .76, .90, 1.04, 1.41, 1.54, 1.65, 1.75, 1.84, 1.94, 2.01} {
			if u < end {
				return [...]int{0, 1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1}[j], u
			}
		}
	}
	return -1, u
}

func (s *Stage) finishDrawing(i, n int, foot, d float64) beachDrawing {
	key := "castle"
	if s.Kind == Treasure {
		key = "treasure"
	}
	art := s.cel(i, key, n)
	// The second layout has a wider hair silhouette. The shoe offsets
	// refer to the original cutouts and do not depend on player order.
	wide := s.cel(i, key, 0).Rect.Dy() > 280
	z := .96
	ankle := [...]float64{78, 79, 75, 72, 75, 75, 74, 75}[n]
	if wide {
		z = .91
		ankle = [...]float64{96, 96, 92, 72, 75, 75, 89, 94}[n]
	}
	w := float64(art.Rect.Dx())
	if s.Kind == Treasure {
		ankle = [...]float64{80, 83, 82, 76, 79, 84, 92, 95}[n]
		if wide {
			ankle = [...]float64{84, 85, 85, 95, 104, 109, 120, 136}[n]
		}
		if n <= 2 {
			ankle = w - 22 - 79/z
		}
	} else if n >= 3 && n <= 6 {
		// Register the inverted bucket, whose wide rim touches the sand,
		// until both hands have lifted it vertically away.
		ankle = w - 39 - 82/z
	}
	return beachDrawing{art, point{foot + d*z*(w*.5-ankle), sandFloor + 2}, z, d}
}

func (s *Stage) beachResult(c *gg.Context, i, n int, u, t, foot, d float64) {
	actor := s.finishDrawing(i, n, foot, d)
	if s.Kind == Treasure {
		height := [...]float64{21, 18, 19, 66, 96, 128, 186, 229}[n]
		if s.cel(i, "treasure", 0).Rect.Dy() > 280 {
			height = [...]float64{21, 18, 19, 86, 98, 129, 189, 249}[n]
		}
		gem := actor.fromRight(23, height)
		if n < 3 {
			contact(c, point{gem.x, sandFloor}, 24, 6, 0, .45)
		}
		actor.paint(c)
		if n < 3 {
			oval(c, sandMid, gem.x, 476, 21, 5)
			oval(c, sandLight, gem.x-2, 477, 17, 4)
		}
		gleam := beat(u, .01, .20, .44) + beat(u, .99, 1.19, 1.53)
		if gleam > 0 {
			star(c, gem.x+15*d, gem.y-13, 16*gleam, milk)
			star(c, gem.x+32*d, gem.y-23, 10*gleam, gold)
		}
		return
	}
	x := foot + 82*d
	// The compacted sand has the same tapered profile as the bucket.
	// Draw it behind the moving lip so it appears only as the pail lifts.
	if h := 54 * ease((8.30-t)/.33); u >= 1.07 && h > 1 {
		oval(c, sandDark, x, 475, 34, 6)
		shape(c, "#F5BA64", 2, x-31, 475, x-22, 475-h, x+22, 475-h, x+31, 475)
		line(c, sandLight, 4, x-25, 473, x-18, 475-h)
		line(c, sandDark, 5, x+25, 473, x+18, 475-h)
		oval(c, "#D68C47", x, 475-h, 23, 7)
		oval(c, sandLight, x, 474-h, 22, 5)
		for j := 0.; j < 14; j++ {
			dot(c, "#D88F46", x+15*math.Sin(j*2.4), 473-h*j/16, 1.6)
		}
	}
	if n >= 3 && n <= 5 {
		oval(c, sandDark, x, 475, 39, 6)
		for _, hit := range []float64{.42, .69, .93} {
			a := (u - hit) / .16
			if a <= 0 || a >= 1 {
				continue
			}
			for j := -3; j <= 3; j++ {
				dx := float64(j)
				dot(c, sandDark, x+dx*(14+6*a), 473-4*a*(1-a)*(16-math.Abs(dx)), 3*(1-a))
			}
		}
	}
	actor.paint(c)
	if n == 0 && u < .15 {
		load := actor.fromRight(37, 123)
		oval(c, sandMid, load.x, load.y, 26, 6)
		oval(c, sandLight, load.x, load.y-2, 22, 5)
	}
}

func (s *Stage) celSand(_ *image.RGBA, c *gg.Context, t float64) {
	if s.Kind == Kite {
		if s.alternate {
			for i := range s.Cast {
				// Mirror the entire second line, including its hand and reel.
				c.Push()
				c.Translate(float64(i)*W, 184)
				c.Scale(.63*(1-2*float64(i)), .63)
				pilot := *s
				pilot.Cast = s.Cast[i : i+1]
				pilot.celKite(c, t+float64(i)*1.25)
				c.Pop()
			}
			return
		}
		s.celKite(c, t)
		return
	}
	center := 432.
	if len(s.Cast) == 1 {
		// Balance the lone player against the mound, with the same
		// reach and throw distance as either player in a duet.
		center += stanceOffset / 2
	}
	// Advance the second shovel by one beat for a shared pour. The
	// grains and excavation use the same clock as the matching drawing.
	local := func(i int) float64 {
		if s.alternate && i == 1 {
			return t + scoopPeriod
		}
		return t
	}
	var cuts, deposits [2]float64
	reset := 1 - ease((t-7.83)/.65)
	for k := 0; k < 6; k++ {
		i := k % len(s.Cast)
		cuts[i] += sandCut(local(i)-float64(k)*scoopPeriod) * reset
		deposits[i] += sandSettled(local(i), k) * reset
	}
	for i := range s.Cast {
		elapsed := local(i) - float64(i)*scoopPeriod
		u := 0.
		if elapsed >= 0 && t < 6*scoopPeriod {
			u = math.Mod(elapsed, scoopPeriod*float64(len(s.Cast)))
		}
		n := sandExposure(u)
		actor, blade := s.scoopDrawing(i, n, center)
		depth := cuts[i] * float64(len(s.Cast)) / 6
		foot := center - stanceOffset*actor.dir
		pit := foot + reach*actor.dir
		end, at := beachFinish(s.Kind, i, t)
		// Sand falls back into the near cut as the mould comes down.
		// The bucket and the impression need a solid pad to stand on.
		if s.Kind == Castle {
			depth *= 1 - ease(at/.42)
		}
		sandPit(c, pit, depth, false)
		contact(c, point{foot, sandFloor - 3}, 83, 11, 0, .17)
		if end >= 0 {
			contact(c, point{foot, sandFloor}, 55, 7, 0, .5)
			sandPit(c, pit, depth, true)
			s.beachResult(c, i, end, at, t, foot, actor.dir)
			continue
		}
		contact(c, point{foot - 45*actor.dir, sandFloor}, 29, 6, 0, .6)
		contact(c, point{foot + 46*actor.dir, sandFloor - 5}, 33, 6, 0, .57)
		actor.paint(c)
		if s.Kind == Treasure {
			// A glint at the edge of the excavation cues the pickup.
			shine := beat(t, 6.11, 6.35+.1*float64(i), 6.51) + beat(t, 8.30, 8.39, 8.49)
			star(c, center-182*actor.dir, 459, 18*shine, foam)
		}
		if load := sandCut(u) * (1 - sandTipped(u)); load > 0 {
			oval(c, sandDark, blade.x, blade.y, 21*load, 9*load)
			oval(c, sandLight, blade.x, blade.y-2*load, 18*load, 8*load)
			for j := 0.; j < 8; j++ {
				dot(c, sandDark, blade.x+load*13*math.Sin(2.4*j), blade.y+load*(4*math.Cos(j)-2), load*1.4)
			}
		}
		sandPit(c, pit, depth, true)
	}
	filled := deposits[0] + deposits[1]
	switch s.Kind {
	case Treasure:
		buriedChest(c, center, t, cuts[0]+cuts[1])
		for i := range s.Cast {
			h := deposits[i] * float64(len(s.Cast))
			if h > 0 {
				sandHeap(c, center-(1-2*float64(i))*spoilOffset, spoilFloor, 10+6*h, 5*h)
			}
		}
	case Castle:
		buildCastle(c, center, t, filled, s.alternate)
	default:
		sandCrab(c, center, t, filled)
		if filled > 0 {
			sandHeap(c, center, heapFloor, 22*clamp(filled)+11*filled, heapRise*filled)
		}
	}
	for k := 0; k < 6; k++ {
		t := local(k % len(s.Cast))
		if t >= float64(k)*scoopPeriod+scoopRelease && t <= sandLanding(k, 1) {
			s.celPour(c, center, k, t)
		}
	}
}

const (
	heapFloor   = 495.
	heapRise    = 14.5
	spoilFloor  = 515.
	spoilOffset = stanceOffset - reach
)

// Both scoops arrive together in the simultaneous cut. The outer towers
// take one scoop apiece, while the gate, keep and mound take both.
func (s *Stage) sandTarget(center float64, k int, f float64) point {
	filled := float64(k) + f
	if s.alternate {
		filled = float64(k-k%2) + 2*f
	}
	switch s.Kind {
	case Castle:
		return castleSurface(center, k, filled, s.alternate)
	case Treasure:
		n := len(s.Cast)
		side := 1 - 2*float64(k%n)
		return point{center - side*spoilOffset, spoilFloor - 5*float64(n)*(float64(k/n)+f)}
	}
	return point{center, heapFloor - heapRise*filled}
}

// The entire pour takes place in the high hold. Every pellet starts on
// the painted blade and ends on the course exposed by that same pellet.
func (s *Stage) celPour(c *gg.Context, center float64, k int, t float64) {
	i := k % len(s.Cast)
	_, origin := s.scoopDrawing(i, sandExposure(scoopRelease), center)
	for j := 0; j < 27; j++ {
		f := float64(j) / 26
		launch := float64(k)*scoopPeriod + scoopRelease + f*grainSpread
		arrival := sandLanding(k, f)
		if t < launch || t > arrival {
			continue
		}
		u := (t - launch) / (arrival - launch)
		spread := math.Sin(float64(j) * 2.41)
		target := s.sandTarget(center, k, f)
		target.x += 12 * spread
		if s.Kind == Treasure {
			// The spill falls in front of the pit. Carry it past the
			// lowering shovel before it drops to the near bank.
			target.x += (1 - 2*float64(i)) * 32 * (1 - u)
		}
		// Throw up from the lip, then accelerate down to the new surface.
		arc := 42 + .22*(target.y-origin.y) + 8*math.Cos(float64(j)*1.71)
		p := origin.to(target, u)
		p.y -= 4 * u * (1 - u) * arc
		dot(c, [...]string{sandDark, sandLight, sandMid, "#E5A053"}[j%4], p.x, p.y, 2.5+float64(j%4))
	}
}

// A standing pose changes width whenever an arm reaches out. Use the
// centre of the two soles to keep the feet still throughout the turn.
func standOnMeadow(art *image.RGBA, x float64) beachDrawing {
	w, h := art.Rect.Dx(), art.Rect.Dy()
	left, right := w, 0
	for y := max(0, h-20); y < h; y++ {
		for u := 0; u < w; u++ {
			if art.RGBAAt(u, y).A > 128 {
				left = min(left, u)
				right = max(right, u)
			}
		}
	}
	return beachDrawing{art, point{x + float64(w-left-right)*.5, 515}, 1, 1}
}

func kiteExposures(t float64) (int, int) {
	// Raise, pull back, let the line out and catch the next gust.
	phase := math.Mod(t, 8./3)
	pilot := 7
	for n, end := range [...]float64{.22, .46, .69, 1.00, 1.42, 1.87, 2.27} {
		if phase < end {
			pilot = n
			break
		}
	}
	// The helper raises the sail, waves and claps, then takes it back.
	u := min(t, 8-t)
	helper := 3
	switch {
	case u < .23:
		helper = 0
	case u < .46:
		helper = 1
	case u < .69:
		helper = 2
	case u > 1.26:
		helper = [...]int{4, 5, 6, 7, 6, 5, 4, 5, 6, 7, 6, 5}[int((u-1.26)*4)]
	}
	return pilot, helper
}

func (s *Stage) celKite(c *gg.Context, t float64) {
	t = math.Mod(t, 8)
	p, h := kiteExposures(t)
	x := 205.
	if len(s.Cast) == 1 {
		x = 277
	}
	pilot := standOnMeadow(s.cel(0, "kite", p), x)
	fist := pilot.fromRight(14, [...]float64{169, 180, 210, 238, 266, 240, 206, 172}[p])
	reel := point{x + [...]float64{14, 14, 14, 16, 24, 21, 17, 16}[p], 515 - [...]float64{118, 119, 123, 124, 136, 132, 122, 116}[p]}
	wind := pi * t / 4
	pull := ease((t-.76)/.81) * ease((7.24-t)/.81)
	roll := .22 + .19*math.Sin(3*wind-.65) + .35*(1-pull)
	anchor := point{619, 338}
	if s.alternate {
		anchor.x = 507
	}
	var partner beachDrawing
	if len(s.Cast) == 2 {
		partner = standOnMeadow(s.cel(1, "kitehelp", h), 536)
		handoff := min(3, h)
		palm := standOnMeadow(s.cel(1, "kitehelp", handoff), 536)
		anchor = palm.fromRight(19, [...]float64{187, 211, 238, 265}[handoff])
	}
	held := anchor.add(point{0, -94}.turn(roll))
	free := point{698 + 26*math.Sin(2*wind) + 11*math.Sin(5*wind), 110 + 17*math.Sin(3*wind) + 22*beat(t, 2.54, 3.35, 4.07)}
	if s.alternate {
		free.x -= 182
	}
	sail := held.to(free, pull)
	// A slack line hangs below the helper at hand-off. Only the taut
	// segment is visible high against the flying sail.
	tie := sail.add(point{0, 68 - 108*pull}.turn(roll))
	slack := 178 - 175*pull + 17*beat(t, 2.65, 3.21, 3.67)
	c.SetHexColor(ink)
	c.SetLineWidth(2.8)
	c.MoveTo(fist.x, fist.y)
	c.QuadraticTo((fist.x+tie.x)/2, (fist.y+tie.y)/2+slack, tie.x, tie.y)
	c.Stroke()
	contact(c, point{x, 516}, 57, 9, 0, .26)
	pilot.paint(c)
	// Run the thread from the reel to the near edge of the fist.
	stop := fist.add(reel.sub(fist).limit(13))
	line(c, ink, 2, reel.x, reel.y, stop.x, stop.y)
	s.drawKite(c, sail, roll, wind)
	if len(s.Cast) == 2 {
		contact(c, point{536, 516}, 54, 9, 0, .26)
		partner.paint(c)
	}
}
