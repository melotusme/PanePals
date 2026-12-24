package play

import (
	"image"
	"image/draw"
	"math"

	"github.com/fogleman/gg"
)

// Ride drawings use the tight box of the entire cel. Registration is
// measured in the drawing, so a change of posture doesn't move a contact.
func (s *Stage) celRides(c *gg.Context, t float64) {
	switch s.Kind {
	case Swing, Hang, SwingStand, PushHang, PushStand:
		s.celSwing(c, t)
	case Bounce:
		s.celBounce(c, t)
	}
}

type swingDrawing struct {
	height, seatX, seatY float64
	near, far            point
}

// Seat and rope contacts in each of the eight original sitting poses.
// Horizontal registration is relative to the rightmost edge, leaving
// room for a hairstyle projecting behind the back.
var swingDrawings = [...]swingDrawing{
	{287, 112, 232, point{107, 128}, point{14, 135}},
	{297, 96, 239, point{122, 128}, point{17, 127}},
	{282, 111, 234, point{150, 125}, point{39, 121}},
	{262, 132, 234, point{183, 129}, point{67, 117}},
	{229, 136, 226, point{198, 122}, point{80, 105}},
	{239, 122, 223, point{177, 122}, point{59, 105}},
	{284, 92, 232, point{129, 123}, point{16, 122}},
	{282, 107, 226, point{112, 120}, point{14, 133}},
}

func swingDrawingAt(a, d, velocity float64) int {
	// The return strokes have their own drawings, including a tuck
	// under the seat before the backward turn.
	phase := math.Atan2(velocity*d, -a*d)
	if phase < 0 {
		phase += 2 * pi
	}
	return int(math.Floor(phase*4/pi+.5)) % 8
}

func (s *Stage) seatedCel(c *gg.Context, i, n int, at, top point, scale, d float64) {
	im := s.cel(i, "swing", n)
	a := swingDrawings[n]
	z := scale
	// Allow for the extra height above the crown in ponytail drawings.
	if im0 := s.cel(i, "swing", 0); float64(im0.Rect.Dx())/float64(im0.Rect.Dy()) > .60 {
		a.height += 10
		a.seatY += 10
		a.near.y += 10
		a.far.y += 10
		if n == 4 {
			a.seatX -= 11
			a.seatY -= 2
		}
		if n == 7 {
			a.seatX -= 7
		}
	}
	x := at.x + d*(a.seatX-a.height*.5*float64(im.Rect.Dx())/float64(im.Rect.Dy()))*z
	y := at.y + (a.height-a.seatY)*z
	for k, hand := range []point{a.near, a.far} {
		f := float64(2*k-1) * d
		grip := point{at.x + d*(a.seatX-hand.x)*z, at.y + (hand.y-a.seatY)*z}
		hook := top.x + f*53*z
		if s.Kind != Swing {
			bar(c, coral, 9, hook-15, top.y, hook+15, top.y)
		}
		s.swingCord(c, point{hook, top.y}, grip)
		s.swingCord(c, grip, point{at.x + f*53*z, at.y})
		bolt(c, hook, top.y)
	}
	drawCel(c, im, x, y, a.height*z, d)
	// Only the downward segment passes in front of the sleeve.
	grip := point{at.x + d*(a.seatX-a.near.x)*z, at.y + (a.near.y-a.seatY)*z}
	end := point{at.x - d*53*z, at.y}
	from := grip.to(end, .14)
	s.swingCord(c, from, end)
}

func (s *Stage) swingCord(c *gg.Context, a, b point) {
	if !s.drawCord(c, a, b) {
		bar(c, gold, 5, a.x, a.y, b.x, b.y)
	}
}

func pushCelAt(turn float64) int {
	switch {
	case turn < -.58 || turn > .58:
		return 0
	case turn < -.36:
		return 1
	case turn < -.18:
		return 2
	case turn < -.07:
		return 3
	case turn < .08:
		return 4
	case turn < .20:
		return 5
	case turn < .37:
		return 6
	default:
		return 7
	}
}

// Pin the extended palm to the rounded end of the board. Registration
// uses the hand band, excluding the ponytail, forehead and bent knee.
// Feet stay on the ground through the catch, crouch and release.
type pushPlacement struct{ x, z float64 }

func pushAt(im *image.RGBA, n int, turn, edge float64) pushPlacement {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	height := [...]float64{210, 207, 202, 192, 190, 183, 195, 206}[n]
	if n == 4 && float64(w)/float64(h) > .53 {
		height = 212
	}
	z := min(height/float64(h), 188./float64(w))
	reach := 0
	for y := h * 36 / 100; y < h*59/100; y++ {
		for x := w - 1; x >= reach; x-- {
			if im.Pix[y*im.Stride+4*x+3] >= 128 {
				reach = x + 1
				break
			}
		}
	}
	rest := 133 - z*celSoleOffset(im)
	touch := edge - 6 - z*(float64(reach)-float64(w)*.5)
	weight := ease((turn+.36)/.19) * ease((.38-turn)/.19)
	return pushPlacement{rest + (touch-rest)*weight, z}
}

func (s *Stage) celSwing(c *gg.Context, t float64) {
	push := s.Kind == Swing || s.Kind == PushHang || s.Kind == PushStand
	pair := len(s.Cast) > 1
	base, length, period, amp, scale := point{432, 10}, 421., 2.7, .45, .78
	if s.Kind == Swing {
		base, length, period, amp, scale = point{422, 62}, 392, 2.4, .418, .87
	} else if push {
		// The two edge sets keep their own fixtures and period. Place the
		// rear turnaround at the same height as the playground board.
		base, length, amp, scale = point{445, 10}, 449, .418, .87
	} else if pair {
		amp = .34
	}
	if (s.Kind == SwingStand || s.Kind == PushStand) && !s.prop(c, "stand", 0, 0) {
		for _, x := range []float64{22, W - 22} {
			tube(c, x, 12, x, H-9, 18, 0x155e69, 0x269595, 0x77dac7)
			bar(c, foam, 12, x-11, H-9, x+11, H-9)
		}
		tube(c, 22, 10, W-22, 10, 19, 0xb34132, 0xf47157, 0xffbe88)
	}
	if s.alternate {
		// Independent boards. A small phase lead keeps both riders inside
		// the frame even when the leading feet are fully extended.
		for i := range s.Cast {
			d := 1. - 2*float64(i)
			pivot := point{432 - 149*d, base.y}
			phase := 2*pi*t/period - float64(i)*.82
			angle := .226 * math.Cos(phase)
			at := pivot.add(point{length * math.Sin(angle), length * math.Cos(angle)})
			s.seatBoard(c, at.x, at.y, 58)
			n := swingDrawingAt(math.Cos(phase), d, -math.Sin(phase))
			s.seatedCel(c, i, n, at.add(point{0, -1}), pivot, scale*.91, d)
		}
		return
	}
	phase := 2 * pi * t / period
	a := amp * math.Cos(phase)
	at := base.add(point{length * math.Sin(a), length * math.Cos(a)})
	half := 62.
	if pair && !push {
		half = 175
	}
	s.seatBoard(c, at.x, at.y, half)
	if push && pair {
		turn := math.Mod(t, period) - period/2
		n := pushCelAt(turn)
		im := s.cel(1, "push", n)
		placement := pushAt(im, n, turn, at.x-half)
		foot := point{placement.x + placement.z*celSoleOffset(im), 525}
		shade(c, foot.x, 526, 63)
		// The board is away. Return to the push sheet before the catch.
		height := placement.z * float64(im.Rect.Dy())
		if n != 0 || !s.standingIdle(c, 1, foot, height, 1, t, false) {
			drawCel(c, im, placement.x, foot.y, height, 1)
		}
	}
	for i := range s.Cast {
		if push && i > 0 {
			break
		}
		d, off := 1.-2*float64(i), 0.
		if !push && pair {
			off = -112 * d
		}
		n := swingDrawingAt(math.Cos(phase), d, -math.Sin(phase))
		s.seatedCel(c, i, n, at.add(point{off, -1}), base.add(point{off, 0}), scale, d)
	}
}

// A short compression precedes every flight, with the crouch reversed
// into a push-off. High jumps alternate a tuck and a star at the apex.
func bounceDrawing(t float64) (n int, rise, sag float64) {
	peaks := [...]float64{74, 127, 168, 137, 74}
	for j, h := range peaks {
		duration := math.Sqrt(8 * h / 1090)
		if t < .33 {
			n = 1
			if t < .08 {
				n = 7
			} else if t > .235 {
				n = 2
			}
			return n, 0, math.Sin(pi * t / .33)
		}
		t -= .33
		if t < duration {
			u := t / duration
			n = 3
			if u > .72 {
				n = 6
			} else if u > .27 {
				n = 4 + j%2
			}
			return n, h * 4 * u * (1 - u), 0
		}
		t -= duration
	}
	if t < .26 {
		return 7, 0, math.Sin(pi * t / .26)
	}
	return 0, 0, 0
}
func (s *Stage) celBounce(c *gg.Context, t float64) {
	n, rise, sag := bounceDrawing(t)
	var second int
	var otherRise, otherSag float64
	if s.alternate {
		second, otherRise, otherSag = bounceDrawing(max(0, t-.61))
		if t < .61 {
			second, otherSag = 0, 0
		}
		sag = max(sag, otherSag)
	}
	if mat := s.props["mat"]; mat != nil {
		c.Push()
		c.Translate(432, 436+9*sag)
		c.Scale(1, 1-.09*sag)
		c.DrawImage(mat, -280, -45)
		c.Pop()
	} else {
		oval(c, "#203852", 432, 436, 269, 41)
		oval(c, "#365975", 432, 436+9*sag, 254, 37-3*sag)
		oval(c, "#51748A", 432, 438+16*sag, 218, 25-4*sag)
		for _, d := range []float64{-1, 1} {
			line(c, "#779AB1", 4, 432+d*215, 435, 432, 435+24*sag)
		}
	}
	for i := range s.Cast {
		d, x := 1.-2*float64(i), 432.
		if len(s.Cast) == 2 {
			x -= 108 * d
		}
		n, rise := n, rise
		idleTime := t
		if s.alternate && i == 1 {
			n, rise = second, otherRise
			if t >= .61 {
				idleTime -= .61
			}
		}
		floor := 438 + 18*sag
		contact(c, point{x, floor}, 70-.2*rise, 10, 0, .4-.0018*rise)
		if n == 0 && s.standingIdle(c, i, point{x, floor}, 231, d, idleTime, false) {
			continue
		}
		frame := s.cel(i, "jump", n)
		height := [...]float64{231, 205, 224, 229, 192, 209, 235, 204}[n]
		// Keep both feet over the same patch of canvas even in asymmetrical drawings.
		centre := [...]float64{.53, .47, .34, .47, .50, .50, .50, .35}[n]
		w := float64(frame.Rect.Dx()) * height / float64(frame.Rect.Dy())
		drawCel(c, frame, x+d*(.5-centre)*w, floor-rise, height, d)
	}
	rise = max(rise, otherRise)
	if rise > 55 {
		for _, d := range []float64{-1, 1} {
			for j := 0; j < 3; j++ {
				u := float64(j)
				star(c, 432+d*(214+24*u), 355-.58*rise+26*u, (12-2*u)*ease((rise-55)/65), []string{lemon, coral, foam}[j])
			}
		}
	}
}

// Project the same six tread centres and lane as tools/playground.py.
// Index zero is the patch of turf at the foot of the stairs.
const stairRun = 46.
const stairCount = 6

func celStep(i int) point {
	j := float64(i)
	return project(76+stairRun*j, -9+8*j, 3+27*j)
}
func celChute(t float64) point {
	u := ease(t)
	return project(408+292*t, 39-43*u, 165-148*u)
}

func stepTime(t float64) (int, float64) {
	p := stairCount * clamp(t/climbDuration)
	j := min(int(p), stairCount-1)
	return j, p - float64(j)
}

// Older packs have four poses per step. The rear leg remains the
// support until the leading sole has come down on the next tread.
func stairCel(t float64) (n int, sole point) {
	j, phase := stepTime(t)
	n = 4 * (j % 2)
	switch {
	case phase < .22:
		n += 2
	case phase < .47:
		n += 3
	case phase < .73:
		j++
	default:
		n++
		j++
	}
	return n, celStep(j)
}

// Each pair of strides has its own passing and plant poses. 'front'
// selects the forward shoe in the drawing, independent of which leg
// is currently bearing weight. The contact changes only on touchdown.
type stairPose struct {
	key         string
	cell, tread int
	height      float64
	front       bool
}

func stairExposure(t float64) stairPose {
	j, u := stepTime(t)
	alternate := j%2 != 0
	switch {
	case u < .12:
		if j == 0 {
			return stairPose{"stride", 7, j, 188, false}
		}
		return stairPose{"stride", 0, j, 184, true}
	case u < .22:
		if !alternate {
			return stairPose{"stride", 4, j, 193, true}
		}
		return stairPose{"stride", 1, j, 192, true}
	case u < .31:
		if !alternate {
			return stairPose{"stride", 3, j, 198, true}
		}
		return stairPose{"stride", 2, j, 198, true}
	case u < .42:
		return stairPose{"stride", 5, j, 198, false}
	case u < .53:
		return stairPose{"stride", 6, j, 198, false}
	case u < .65:
		if alternate {
			return stairPose{"steps", 5, j, 196, false}
		}
		return stairPose{"steps", 1, j, 195, false}
	case u < .77:
		if alternate {
			return stairPose{"steps", 6, j + 1, 191, true}
		}
		return stairPose{"steps", 0, j + 1, 193, true}
	case u < .88:
		if alternate {
			return stairPose{"steps", 7, j + 1, 196, true}
		}
		return stairPose{"steps", 2, j + 1, 194, true}
	default:
		if alternate {
			return stairPose{"steps", 4, j + 1, 201, true}
		}
		return stairPose{"steps", 3, j + 1, 201, true}
	}
}

func (s *Stage) stairDrawing(c *gg.Context, i int, u float64) {
	a := stairExposure(u)
	sole := celStep(a.tread)
	if s.Cast[i][celBase("steps")] == nil || s.Cast[i][celBase("stride")] == nil {
		n, at := stairCel(u)
		a = stairPose{key: "climb", cell: n, height: 199, front: n%4 < 2}
		sole = at
	}
	im := s.cel(i, a.key, a.cell)
	z := a.height / float64(im.Rect.Dy())
	// The rear foot in a passing pose can be as low as the planted
	// foot. Only search in the support shoe's half of the drawing.
	lo, hi := 0., .59
	if a.front {
		lo, hi = .60, 1
		if a.key == "stride" {
			lo = .46
		}
	}
	p, w := solePatch(im, lo, hi)
	if w == 0 || -p.y*z > 52 {
		p, _ = solePatch(im, 0, 1)
	}
	contact(c, sole, 21, 5, 0, .6)
	drawCel(c, im, sole.x-z*p.x, sole.y-z*p.y+1, a.height, 1)
}

func (s *Stage) slideDrawing(c *gg.Context, i, n int, at point, angle, d float64) {
	im := s.cel(i, "slide", n)
	h := [...]float64{200, 173, 156, 160, 168, 168, 162, 156}[n]
	m := [...]float64{.44, .27, .25, .23, .29, .38, .40, .25}[n]
	if im0 := s.cel(i, "slide", 0); float64(im0.Rect.Dx())/float64(im0.Rect.Dy()) > .52 {
		m += [...]float64{.11, .09, .1, .13, .10, .03, .03, .09}[n]
	}
	w := h * float64(im.Rect.Dx()) / float64(im.Rect.Dy())
	c.Push()
	defer c.Pop()
	c.Translate(at.x, at.y)
	c.Rotate(angle)
	// Raised toes and extended socks change the bottom of a seated
	// drawing. On the chute register the seat, then land on the feet.
	offset := 0.
	if n >= 2 && at.y < 523 {
		x := int(m * float64(im.Rect.Dx()))
		for y := im.Rect.Dy() - 1; y >= im.Rect.Dy()/2; y-- {
			if im.RGBAAt(x, y).A >= 128 {
				offset = float64(im.Rect.Dy()-1-y) * h / float64(im.Rect.Dy())
				offset = min(offset, 20) * (1 - ease((at.y-celChute(1).y)/(523-celChute(1).y)))
				break
			}
		}
	}
	drawCel(c, im, d*(.5-m)*w, offset, h, d)
}

// Synchronise each exposure with distance covered. The approach and
// exit use a level walk cycle, separate from the climbing drawings.
func (s *Stage) walkToSlide(c *gg.Context, i int, from, to, floor, progress float64) {
	x := mix(from, to, progress)
	n := (2 + int((from-x)/24)) % 8
	frame := s.cel(i, "ridewalk", n)
	h := [...]float64{197, 195, 201, 197, 196, 195, 201, 197}[n]
	w := float64(frame.Rect.Dx()) * h / float64(frame.Rect.Dy())
	center := [...]float64{.49, .46, .50, .49, .50, .46, .47, .49}[n]
	if first := s.cel(i, "ridewalk", 2); float64(first.Rect.Dx())/float64(first.Rect.Dy()) > .50 {
		center = [...]float64{.54, .60, .64, .56, .54, .59, .63, .56}[n]
	}
	contact(c, point{x, floor}, 43, 8, 0, .32)
	drawCel(c, frame, x+(center-.5)*w, floor, h, -1)
}

const (
	descentEnd = climbDuration + 2.17
	runoutTime = .20
	exitX      = 738.
	standUpEnd = .8
	walkBack   = 1.64
	waitX      = 312.
	returnX    = 658.
	turnTime   = .42
)

// Stay level and behind the lip for the last 23 pixels. The seated
// drawing clears the lip before dropping onto the grass.
func slideExit(v float64) point {
	end := celChute(1)
	if v < runoutTime {
		return point{end.x + 23*v/runoutTime, end.y}
	}
	q := clamp((v - runoutTime) / (.42 - runoutTime))
	return point{mix(end.x+23, exitX, q*(2-q)), mix(end.y, 523, q*q)}
}

func (s *Stage) slideInterval() float64 {
	if s.alternate {
		return 3.28
	}
	return 4.97
}

func (s *Stage) celSlide(im *image.RGBA, c *gg.Context, t float64) {
	interval := s.slideInterval()
	for i := range s.Cast {
		u := t - float64(i)*interval
		switch {
		case u < 0 || u >= descentEnd+runoutTime:
			continue
		case u >= descentEnd:
			at := slideExit(u - descentEnd)
			contact(c, at, 32, 5, 0, .53)
			s.slideDrawing(c, i, 7, at, 0, 1)
		case u < climbDuration:
			s.stairDrawing(c, i, u)
		case u < climbDuration+.6:
			v := (u - climbDuration) / .6
			n := int(4 * v)
			at := celStep(stairCount).to(celChute(0), ease(v))
			contact(c, at, 33, 6, 0, .4)
			s.slideDrawing(c, i, min(n, 3), at, 0, 1)
		default:
			v := clamp((u - climbDuration - .6) / 1.57)
			r := v * v * (2.43 - 1.43*v)
			at := celChute(r)
			n := 3
			switch {
			case r > .909:
				n = 7
			case r > .61:
				n = 6
			case r > .28:
				n = 5
			case r > .07:
				n = 4
			}
			// Follow the surface between hips and heels. At the bottom
			// the feet are already over the level runout.
			ahead := celChute(min(1, r+68./292))
			angle := math.Atan2(ahead.y-at.y, 68)
			contact(c, at.add(point{24, 0}.turn(angle)), 48, 7, angle, .52)
			s.slideDrawing(c, i, n, at, .9*angle, 1)
		}
	}
	// Occlude the riders, then draw the queue and the children who
	// have cleared the exit in front of the whole structure.
	draw.Draw(im, im.Rect, s.front, image.Point{}, draw.Over)
	start := celStep(0)
	for i := range s.Cast {
		u := t - float64(i)*interval
		switch {
		case u < 0:
			r := ease((u + 2.62) / 2.38)
			x := mix(638, start.x, r)
			floor := mix(528, start.y, ease((r-.76)/.24))
			if u > -2.62 && u < -.24 {
				s.walkToSlide(c, i, 638, start.x, floor, r)
			} else {
				d := -1.
				if u >= -.24 {
					d = 1
				}
				contact(c, point{x, floor}, 44, 8, 0, .32)
				s.waitAtSlide(c, i, point{x, floor}, d, t, false)
			}
		case u >= descentEnd+runoutTime:
			v := u - descentEnd
			if v < .42 {
				at := slideExit(v)
				contact(c, point{at.x + 17, 523}, 48, 8, 0, .38*v/.42)
				s.slideDrawing(c, i, 7, at, 0, 1)
			} else if v < standUpEnd {
				contact(c, point{exitX, 523}, 44, 8, 0, .38)
				n := int((standUpEnd - v) * 7)
				s.slideDrawing(c, i, min(n, 2), point{exitX, 523}, 0, 1)
			} else if i == 0 && len(s.Cast) == 2 {
				r := ease((v - standUpEnd) / walkBack)
				if r < 1 {
					s.walkToSlide(c, i, exitX, waitX, 524+21*r, r)
				} else {
					contact(c, point{waitX, 545}, 44, 8, 0, .32)
					s.waitAtSlide(c, i, point{waitX, 545}, 1, v-standUpEnd-walkBack, true)
				}
			} else if i == 1 {
				// Take two steps clear of the runout and face the partner.
				age := v - standUpEnd
				if age < turnTime {
					r := ease(age / turnTime)
					s.walkToSlide(c, i, exitX, returnX, 523+17*r, r)
				} else {
					at := point{returnX, 540}
					contact(c, at, 44, 8, 0, .32)
					s.waitAtSlide(c, i, at, -1, age-turnTime, false)
				}
			} else {
				contact(c, point{exitX, 523}, 44, 8, 0, .32)
				s.waitAtSlide(c, i, point{exitX, 523}, 1, v-standUpEnd, false)
			}
		}
	}
}

// Times are relative to the instant this rider begins waiting. A blink
// lasts four ticks. The rider watching the landing adds two quick claps.
var catchBreath = []celHold{
	{0, 0}, {.23, 1}, {.46, 2}, {.59, 1}, {.79, 0}, {1.08, 3}, {1.52, 0},
	{1.91, 4}, {2.29, 1}, {2.60, 0}, {3.07, 3}, {3.45, 1}, {3.67, 2}, {3.8, 1}, {4.02, 0},
}
var cheer = []celHold{
	{0, 0}, {.24, 4}, {.56, 3}, {.93, 5}, {1.13, 7}, {1.30, 6}, {1.43, 7},
	{1.62, 6}, {1.76, 7}, {1.94, 5}, {2.22, 0}, {2.55, 3}, {3.01, 1}, {3.27, 2},
	{3.40, 1}, {3.64, 4}, {3.96, 0}, {4.27, 3},
}

func (s *Stage) standingIdle(c *gg.Context, i int, foot point, height, d, elapsed float64, watching bool) bool {
	if s.Cast[i][celBase("idle")] == nil {
		return false
	}
	holds := catchBreath
	if watching {
		holds = cheer
	}
	n := heldCel(math.Mod(elapsed, 4.65), holds)
	frame := s.cel(i, "idle", n)
	if frame == nil {
		return false
	}
	// The trimmed box changes with both the ponytail and the applause.
	// Align the shoes, preserving the drawn height of the knee bend.
	h := height * [...]float64{1, .986, .955, 1.012, .951, 1, 1.005, 1}[n]
	drawStandingCel(c, frame, foot, h/float64(frame.Rect.Dy()), d)
	return true
}
func (s *Stage) waitAtSlide(c *gg.Context, i int, foot point, d, elapsed float64, watching bool) {
	if !s.standingIdle(c, i, foot, 200, d, elapsed, watching) {
		s.slideDrawing(c, i, 0, foot, 0, d)
	}
}
