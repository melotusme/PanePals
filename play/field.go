package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

func meadow(c *gg.Context) {
	shade(c, 432, 516, 359)
	for _, x := range []float64{92, 744} {
		grass(c, x, 513)
	}
	for i := 0; i < 3; i++ {
		x := float64(i) * 28
		bloom(c, 132+x, 517-6*math.Sin(x), 9+float64(i), x, milk)
		bloom(c, 710-x, 521-6*math.Cos(x), 10, x, lemon)
	}
	for i := 0; i < 24; i++ {
		x := 125 + float64(i)*26
		y := 534 + 5*math.Sin(x)
		line(c, []string{foam, teal, lemon}[i%3], 5, x, y, x+8, y-2)
	}
}

// Feet stay put through the launch. The runner loads the knees before
// each hop and travels in a ballistic arc until both feet land again.
func kiteHop(t, start, end float64) (up, bend float64) {
	u := clamp((t - start) / (end - start))
	return 4 * u * (1 - u), .22 * (beat(t, start-.22, start-.07, start) + beat(t, end, end+.075, end+.23))
}

func (s *Stage) kite(im *image.RGBA, c *gg.Context, t float64) {
	// A low launch, a dip in the breeze and a climb. Wind reaches the
	// trailing ribbons progressively later than it reaches the sail.
	gust := math.Sin(2.7 * t)
	lift := ease((t-.45)/1.84) - .43*beat(t, 2.52, 3.59, 4.74)
	sail := point{699 + 59*math.Sin(t*1.57) + 13*gust, 282 - 171*lift + 23*gust}
	// A second delayed gust moves the bows and the folds of the sail.
	roll := .31 + .19*math.Sin(t*2-.45)
	var helper pose
	partnerFrame := 4
	if len(s.Cast) > 1 {
		// Lift the kite from the second player's outstretched hand. They
		// take two short runs after it and jump when the line goes taut.
		run := ease((t-2.25)/1.5) + .72*ease((t-4)/1.1)
		first, load := kiteHop(t, 3.54, 4.2)
		next, settle := kiteHop(t, 5.12, 6.01)
		hop := first + next
		helper = pose{foot: point{499 + 87*run, 510 - 53*first - 90*next}, height: 249, dir: 1, tilt: .048 * gust, nod: -.055 * lift, bend: load + settle}
		n := 4
		switch {
		case t < 2.25:
			helper.dir = -1
			helper.tilt = -.093 * beat(t, 0, .52, 1.18)
			held := helper.local(-113, -235).add(point{0, -98}.turn(roll))
			if s.Cast[1][Scoop] != nil {
				n = Scoop + 3
				helper.dir = 1
				helper.height = 304
				held = helper.mark(275, 185).add(point{0, -98}.turn(roll))
			}
			sail = held.to(sail, ease((t-.48)/1.77))
		case hop > 0:
			n = 16
			if s.Cast[1][Scoop] != nil {
				n = Scoop + 6
				helper.height = 279
			}
		case t >= 6.01 || helper.bend > 0:
			n = 3 + int(t*3)%2
			if s.Cast[1][Scoop] != nil {
				n = Scoop + 3
				helper.height = 304
			}
		default:
			n = 9 + int(run*11)%6
			helper.foot.y -= 9 * math.Pow(math.Sin(pi*run*4), 2)
		}
		partnerFrame = n
	}
	tail := sail.add(point{0, 98}.turn(roll))
	for j := 1; j <= 14; j++ {
		a := float64(j)
		angle := -.36 + .45*math.Sin(3.9*t-.49*a)
		next := tail.add(point{-10 * math.Sin(angle), 9 * math.Cos(angle)})
		line(c, ink, 3, tail.x, tail.y, next.x, next.y)
		if j%4 == 1 {
			c.Push()
			c.Translate(next.x, next.y)
			c.Rotate(angle)
			col := []string{foam, coral, gold, foam}[j/4]
			shape(c, col, 3, -14, -9, 0, 0, 14, -9, 14, 9, 0, 0, -14, 9)
			c.Pop()
		}
		tail = next
	}
	// The spool is attached to the leading hand. The line hangs slack
	// during the dip and straightens under tension.
	stride := ease(t/2.72) + .62*ease((t-4)/2.4)
	x := 163 + 155*stride
	if len(s.Cast) == 1 {
		x += 31
	}
	p := pose{foot: point{x, 514 - 10*math.Pow(math.Sin(6*pi*stride), 2)}, height: 281, dir: 1, tilt: -.07*lift + .048*gust, nod: -.097 * lift, reach: point{5, -15 * lift}}
	n := 13
	p.plant = 1
	if t < 2.5 || (t > 4 && t < 6.25) {
		n = 9 + int(stride*10)%6
		p.plant = 0
	}
	// The reel follows the leading fist as the arms swap on each stride.
	grips := [6]point{{92, -162}, {80, -162}, {83, -195}, {96, -199}, {78, -171}, {83, -195}}
	grip := grips[n-9]
	hand := p.wrist(grip.x, grip.y)
	if n == 13 && p.plant == 1 && s.Cast[0][Scoop] != nil {
		n = Scoop + 9
		p = pinned(x, 514, 314, 1, -.068*lift+.035*gust, 175, 343)
		hand = p.mark(277, 90)
	}
	contact(c, point{x, 516}, 71, 10, 0, .28)
	c.SetHexColor(ink)
	c.SetLineWidth(2.7)
	c.MoveTo(hand.x, hand.y)
	c.QuadraticTo((hand.x+sail.x)/2, (hand.y+sail.y)/2+82-61*lift, sail.x, sail.y)
	c.Stroke()
	if n != Scoop+9 {
		c.Push()
		c.Translate(hand.x, hand.y)
		c.Rotate(.4 + .16*gust)
		bar(c, lemon, 12, 0, -14, 0, 14)
		for _, y := range []float64{-15, 15} {
			bar(c, teal, 5, -9, y, 9, y)
		}
		c.Pop()
	}
	p.paint(im, s.Cast[0][n])
	if n == Scoop+9 {
		// The thread runs from the painted reel across the sleeve and
		// under the raised fist, then emerges on the far side.
		reel := p.mark(178, 193)
		line(c, ink, 2, reel.x, reel.y, hand.x, hand.y)
		p.fingers(im, s.Cast[0][n], hand, 13)
	}
	c.Push()
	c.Translate(sail.x, sail.y)
	c.Rotate(roll)
	shape(c, coral, 6, 0, -70, 76, 0, 0, 100, -76, 0)
	shape(c, foam, 3, 0, -70, 76, 0, 0, 0, 0, 100, -76, 0, 0, 0)
	line(c, milk, 4, 0, -66, 0, 94)
	line(c, milk, 4, -72, 0, 72, 0)
	for _, side := range []float64{-1, 1} {
		dot(c, ink, side*24, -12, 5)
		oval(c, "#FFBC8A", side*31, 5, 8, 5)
	}
	c.SetHexColor(ink)
	c.SetLineWidth(4)
	c.DrawArc(0, 7, 14, .2, pi-.2)
	c.Stroke()
	bolt(c, 0, 0)
	c.Pop()
	if len(s.Cast) > 1 {
		helper.paint(im, s.Cast[1][partnerFrame])
	}
}
