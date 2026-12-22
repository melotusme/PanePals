package play

import (
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

func isPeek(k int) bool {
	return k == PeekLeft || k == PeekRight || k == InsideLeft || k == InsideRight
}

// Sill space starts on the physical window edge. The artwork faces into
// the room on the inside, back towards the glass on the outside.
type sillPose struct {
	stancePose
	facing float64
	insect point
}

func watchButterfly(u float64, inside bool) sillPose {
	d := -1.
	if inside {
		d = 1
	}
	// A tentative look, a longer visit, then a wave. The hand finds
	// the lip before the child comes up, and lets go after ducking.
	look := beat(u, .20, 1.01, 1.91)
	stay := ease((u-2.13)/.80) - ease((u-4.28)/.66)
	wave := ease((u-5.12)/.88) - ease((u-7.05)/.85)
	pop := beat(u, 3.68, 3.96, 4.31)
	tap := beat(u, 2.68, 3.48, 4.24)
	greet := wave * math.Sin(4*pi*(u-6))
	show := .89*look + stay + .95*wave
	hold := ease(u/.42) - ease((u-7.51)/.49)
	p := sillPose{facing: d}
	center, grip := 88., 52.
	if !inside {
		center, grip = 166, 131
	}
	p.hip = point{d * (mix(-136, center, show) - 9*pop), 42 - 45*show + 9*pop}
	p.lean = d*(.15*look+.20*wave) + .10*tap - .15*pop
	p.gaze = .15*look + .23*tap - .25*pop + .06*greet
	near, far := p.shoulders()
	// Anchor the near hand while leaning, with the elbow solving the
	// gap. The far hand turns palm up and then waves from the elbow.
	p.hand = point{d * mix(-10, grip, hold), -6 + 15*(1-hold)}
	h := math.Sqrt(max(0., 98*98-(p.hand.y-near.y)*(p.hand.y-near.y)))
	p.hand.x = min(near.x+h, max(near.x-h, p.hand.x))
	p.nearElbow = bendArm(near, p.hand)
	upper := 20 + 19*look + 38*tap + 31*wave
	lower := 56 + 28*look + 73*tap + wave*(74+23*greet)
	if !inside {
		upper -= 19*tap + 18*wave
		lower += 12*tap + 5*wave
	}
	p.farElbow = far.add(link(48, upper))
	p.free = p.farElbow.add(link(53, lower))
	p.open = .38 + .56*(tap+wave)
	perch := p.free.add(link(21, lower)).add(point{0, -14})
	land := ease((u-2.41)/.69) - ease((u-3.68)/.76)
	flight := point{d * (204 + 32*math.Sin(u*pi/2)), -150 + 72*math.Cos(u*pi/2) + 14*math.Sin(3*pi*u)}
	if !inside {
		flight.x = -43 - 12*math.Sin(u*pi/2)
	}
	p.insect = flight.to(perch, land)
	return p
}

func (s *Stage) peekOverSill(im *image.RGBA, i int, t, outward float64) {
	p := watchButterfly(t, s.Kind == InsideLeft || s.Kind == InsideRight)
	k := s.costumes[i]
	// Clip the lower body on the far side of the sill. The free hand,
	// perched butterfly and gripping fingers are drawn on the near side.
	const w, h, lip = 312, 318, 273
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	stage := func(dst *image.RGBA) *gg.Context {
		c := gg.NewContextForRGBA(dst)
		c.SetLineCapRound()
		if outward < 0 {
			c.Translate(w, 0)
		}
		c.Translate(0, lip)
		c.Scale(outward, 1)
		return c
	}
	end := 155.
	if p.facing < 0 {
		end = 218
	}
	c := stage(src.SubImage(image.Rect(0, 0, w, lip)).(*image.RGBA))
	c.Scale(p.facing, 1)
	near, far := p.shoulders()
	butterfly(c, pi*t/4, p.insect.x, p.insect.y)
	shirt(c, p.stancePose, k)
	p.head(c, k)
	sleeve(c, near, p.nearElbow, p.hand, k, true)
	sleeve(c, far, p.farElbow, p.free, k, true)
	palm(c, p.free, math.Atan2(p.free.y-p.farElbow.y, p.free.x-p.farElbow.x), p.open, false)
	c = stage(src)
	bar(c, teal, 18, -10, 4, end, 4)
	line(c, foam, 5, -8, -2, end-1, -2)
	line(c, "#236262", 5, 0, 15, end-43, 15)
	leaf(c, end-10, 11, .69, 47, "#6CC282")
	leaf(c, end-7, 12, 1.95, 35, foam)
	bloom(c, end-7, 7, 14, .23, coral)
	c.Scale(p.facing, 1)
	// Fingers straddle the rail. They stay in the same place when
	// the neck and shoulders move to follow the insect.
	c.Push()
	c.Translate(0, p.hand.y+6)
	x := p.hand.x
	oval(c, "#9D6046", x, -6, 17, 10)
	oval(c, skin, x, -6, 15.5, 8.5)
	for j := 0; j < 4; j++ {
		a := x + float64(j)*7 - 10
		b := 7 - math.Abs(float64(j)-1)*2
		line(c, "#965938", 9, a, -6, a+1, b)
		line(c, "#FFCB96", 6.7, a, -6, a+1, b)
	}
	c.Pop()
	scale, y := 1.56, 45
	if len(s.Cast) == 2 {
		scale, y = .90, 288*i
	}
	width := int(w * scale)
	x0 := 0
	if outward < 0 {
		x0 = W - width
	}
	xd.BiLinear.Scale(im, image.Rect(x0, y, x0+width, y+int(h*scale)), src, src.Rect, draw.Over, nil)
}
