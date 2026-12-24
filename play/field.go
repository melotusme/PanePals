package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func meadow(c *gg.Context) {
	shade(c, 432, 522, 357)
	oval(c, "#95CDA3", 432, 516, 365, 25)
	oval(c, "#CDE5A0", 432, 511, 354, 21)
	for i := 0; i < 53; i++ {
		x := 103 + float64(i)*12.6
		y := 514 + 12*math.Sin(x*1.63)
		line(c, []string{"#91C892", milk, "#AFE0A8"}[i%3], 3, x, y, x+6, y-2)
	}
	for _, x := range []float64{94, 741} {
		for j := -2; j <= 2; j++ {
			u := float64(j)
			line(c, "#39887F", 6, x, 515, x+u*10, 486+5*math.Abs(u))
			line(c, "#78C59A", 3, x, 514, x+u*10, 485+5*math.Abs(u))
		}
	}
	for i := 0; i < 4; i++ {
		x := float64(i) * 25
		bloom(c, 92+x, 516-9*math.Cos(x/5), 8+float64(i%2)*3, x, milk)
		bloom(c, 753-x, 517-9*math.Sin(x/5), 9, x, lemon)
	}
}

// A short compression before take-off and on landing. Keep both knees
// relaxed while standing, including the hand-off at the start of the loop.
func kiteHop(t, start, end float64) (up, bend float64) {
	u := clamp((t - start) / (end - start))
	return 4 * u * (1 - u), .16 * (beat(t, start-.22, start-.07, start) + beat(t, end, end+.075, end+.23))
}

func kiteHelper(t float64) pose {
	first, load := kiteHop(t, 3.54, 4.2)
	next, settle := kiteHop(t, 5.12, 5.85)
	return pose{foot: point{560, 515 - 22*first - 30*next}, height: 308, dir: 1,
		tilt: .018 * math.Sin(t*pi/2), nod: -.039 * math.Sin(t*pi), bend: load + settle}
}

func kitePilot(f Frames, t, pull float64, solo bool) (pose, int, point) {
	x := 203.
	if solo {
		x += 79
	}
	tilt := .023*math.Sin(pi*t/2) - .024*pull
	// The reel and raised arm belong to one painted stance. Keep them
	// together through the entire pull, even when the line goes slack.
	if f[Scoop+9] != nil {
		p := pinned(x, 514, 346, 1, tilt, 173, 351)
		p.nod = -.05 * pull
		p.bend = .095 * beat(t, 2.8, 3.58, 4.12)
		return p, Scoop + 9, p.mark(278, 90)
	}
	p := pose{foot: point{x, 514}, height: 294, dir: 1, tilt: tilt, nod: -.04 * pull}
	return p, 16, p.mark(283, 46)
}

func (s *Stage) kite(im *image.RGBA, c *gg.Context, t float64) {
	// Use periodic wind and bring the lower spar back to the same hand
	// before the loop starts again. At full extension the line loses slack.
	wind := t * pi / 4
	pull := ease((t-.48)/1.82) * ease((7.85-t)/1.55)
	roll := .22 + .19*math.Sin(3*wind-.65)
	helper := kiteHelper(t)
	handoff := helper.mark(286, 37).add(point{0, -94}.turn(roll))
	if len(s.Cast) == 1 {
		handoff = point{597, 251}
	}
	breeze := point{700 + 27*math.Sin(2*wind) + 11*math.Sin(5*wind), 111 + 16*math.Sin(3*wind) + 17*beat(t, 2.49, 3.19, 3.8)}
	sail := handoff.to(breeze, pull)
	p, n, hand := kitePilot(s.Cast[0], t, pull, len(s.Cast) == 1)
	contact(c, point{p.foot.x, 516}, 75, 10, 0, .28)
	tie := sail.add(point{0, -40}.turn(roll))
	slack := 26 - 23*pull + 17*beat(t, 2.65, 3.21, 3.67)
	c.SetHexColor(ink)
	c.SetLineWidth(2.8)
	c.MoveTo(hand.x, hand.y)
	c.QuadraticTo((hand.x+tie.x)/2, (hand.y+tie.y)/2+slack, tie.x, tie.y)
	c.Stroke()
	if n == 16 {
		bar(c, foam, 12, hand.x, hand.y-17, hand.x, hand.y+17)
		for _, y := range []float64{-18, 18} {
			bar(c, teal, 5, hand.x-11, hand.y+y, hand.x+11, hand.y+y)
		}
	}
	p.paint(im, s.Cast[0][n])
	if n == Scoop+9 {
		// In the narrower stance the opposite hand holds a smaller
		// spool near the jacket pocket.
		heel := edge(s.Cast[0][n], 66, 310, 185, 361, false, point{127, 350})
		reel := p.mark(174, 187)
		if heel.x > 143 {
			reel = p.mark(212, 191)
		}
		line(c, ink, 2, reel.x, reel.y, hand.x, hand.y)
		p.fingers(im, s.Cast[0][n], hand, 15)
	}
	s.drawKite(c, sail, roll, wind)
	if len(s.Cast) > 1 {
		height := 515 - helper.foot.y
		contact(c, point{helper.foot.x, 516}, 55-height*.35, 9, 0, .33-height*.004)
		helper.paint(im, s.Cast[1][16])
	}
}

func (s *Stage) drawKite(c *gg.Context, sail point, roll, wind float64) {
	// The bows travel with their own knot. Wind propagates along the ribbon
	// with a delay so the tip continues to flutter when the kite turns.
	tail := sail.add(point{0, 93}.turn(roll))
	for j := 1; j <= 18; j++ {
		a := float64(j)
		angle := -.49 + .48*math.Sin(5*wind-.44*a)
		next := tail.add(point{0, 7.8}.turn(angle))
		line(c, "#86504A", 3, tail.x, tail.y, next.x, next.y)
		if j%5 == 3 {
			c.Push()
			c.Translate(next.x, next.y)
			c.Rotate(angle)
			col := []string{coral, gold, foam, coral}[j/5]
			shape(c, col, 2.6, -13, -8, 0, -2, 13, -8, 13, 8, 0, 2, -13, 8)
			dot(c, ink, 0, 0, 4)
			dot(c, milk, 0, 0, 2)
			c.Pop()
		}
		tail = next
	}
	c.Push()
	defer c.Pop()
	c.Translate(sail.x, sail.y)
	c.Rotate(roll)
	if s.prop(c, "kite", -90, -82) {
		return
	}
	// Four fabric panels stretched over a curved bamboo spar.
	shape(c, coral, 5, 0, -73, 79, -2, 0, 96, -79, -2)
	shape(c, "#FFAE69", 2, -79, -2, 0, -73, 0, -10)
	shape(c, "#5BD4BB", 2, -79, -2, 0, -10, 0, 96)
	shape(c, "#35A39E", 2, 79, -2, 0, -10, 0, 96)
	line(c, lemon, 4, 0, -66, 0, 89)
	c.SetHexColor(milk)
	c.SetLineWidth(4)
	c.MoveTo(-75, -3)
	c.QuadraticTo(0, -18, 75, -3)
	c.Stroke()
	for _, d := range []float64{-1, 1} {
		line(c, milk, 2, 4*d, -63, 64*d, -8)
		line(c, foam, 3, 63*d, 6, 5*d, 78)
		dot(c, ink, d*22, -20, 6)
		dot(c, milk, d*22-1, -22, 2)
		oval(c, "#FC9274", d*28, 1, 8, 5)
	}
	c.SetHexColor(ink)
	c.SetLineWidth(4)
	c.DrawArc(0, 4, 13, .15, pi-.15)
	c.Stroke()
	dot(c, ink, 0, -8, 6)
	dot(c, gold, 0, -8, 4)
}
