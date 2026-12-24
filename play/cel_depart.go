package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

var flightHolds = []celHold{
	{0, 0}, {.17, 1}, {.31, 2}, {.52, 1}, {.61, 3}, {.77, 4},
	{.9, 5}, {1.01, 6}, {1.12, 5}, {1.23, 4}, {1.32, 7}, {1.57, 4},
}
var gardenHolds = []celHold{
	{0, 0}, {.13, 1}, {.26, 2}, {.42, 1}, {.53, 2}, {.67, 1},
	{.78, 3}, {.91, 4}, {1.06, 5}, {1.23, 6}, {1.4, 5}, {1.52, 7},
}

// Let the cloud drift up during the wave and accelerate after it.
// Apply the same clock to the whole rider, crest and sparkles.
func flightTime(t float64) float64 {
	v := max(0., t-.45)
	burst := max(0., v-.95)
	return min(t, .45) + .38*v + .2*v*v + .99*burst*burst
}

func NewDuoExit(first, second int, cast Cast, dirs ...string) *Stage {
	if len(cast) != 2 || !IsExit(first) || !IsExit(second) || first == second {
		return New(first, cast, dirs...)
	}
	return newStage(first, second, cast, dirs)
}

func (s *Stage) actorKind(i int) int {
	if i == 1 && s.secondExit != 0 {
		return s.secondExit
	}
	return s.Kind
}

func (s *Stage) celDepart(_ *image.RGBA, c *gg.Context, t float64) {
	var gardenX float64
	for i := range s.Cast {
		d := 1. - 2*float64(i)
		u := t - .21*float64(i)
		x := 432.
		if len(s.Cast) > 1 {
			x -= 170 * d
		}
		switch s.actorKind(i) {
		case PaperPlane, SoapBubble, StarTrain, MagicHat:
			// Keep each prop on its own side, even in a mixed departure.
			out := 1.
			if len(s.Cast) == 2 {
				out = -d
				x = W/2 + 196*out
			}
			c.Push()
			c.Translate(x, 0)
			c.Scale(out, 1)
			s.farewell(c, i, max(0., u))
			c.Pop()
		case Fly:
			flight := flightTime(u)
			top := cloudCrest(flight, d, len(s.Cast) > 1)
			n := heldCel(u, flightHolds)
			frame := s.cel(i, "fly", n)
			z := 269. * [...]float64{1, .97, .9, .98, .99, 1, 1, 1}[n] / float64(frame.Rect.Dy())
			s.cloudRider(c, frame, top, z, d, beat(flight, .06, .42, .76))
			lift := ease((flight - .45) / 1.89)
			for j := 0; j < 6; j++ {
				v := float64(j)
				star(c, top.x+107*math.Cos(v*4), top.y+66+42*v, 15*math.Sin(pi*lift), gold)
			}
		case Garden:
			gardenX = x
			n := heldCel(u, gardenHolds)
			frame := s.cel(i, "garden", n)
			height := 291. * [...]float64{1, .99, .99, .94, .87, .84, .83, .78}[n]
			z := height / float64(frame.Rect.Dy())
			// Let the wave, crouch and peek finish before dropping below
			// the leaves. Only the whole drawing travels behind the hedge.
			y := 495 + 275*ease((u-1.47)/.53)
			if t < .5 {
				contact(c, point{x, y}, 83, 10, 0, .32*(1-ease(t/.5)))
			}
			if y-height < 497 {
				c.Push()
				c.DrawRectangle(0, 0, W, 497)
				c.Clip()
				drawStandingCel(c, frame, point{x, y}, z, d)
				c.ResetClip()
				c.Pop()
			}
			growth := .76*ease((t+.14)/.84) + .52*ease((u-1.38)/.48)
			if growth > .001 {
				s.hedge(c, u, x, 507+360*ease((t-1.92)/.71), growth)
			}
		case Scoot:
			if i == 0 && s.secondExit != 0 {
				// Mirror the rider and the scooter together, away from the partner.
				c.Push()
				c.ScaleAbout(-1, 1, x, 0)
				s.celScooter(c, i, t, x)
				c.Pop()
			} else {
				s.celScooter(c, i, t, x)
			}
		}
	}
	if gardenX != 0 {
		x := 432 + 186*math.Sin(3*t)
		if s.secondExit != 0 {
			x = gardenX + 100*math.Sin(3*t)
		}
		butterfly(c, t, x, 107+29*math.Sin(5*t)-184*ease((t-1)/1.58))
	}
}

// Stroke returns the distance travelled and the phase of each of the two
// pushes. Both feet stay aboard after the recovery on the final stroke.
var scooterCels = [...]int{0, 1, 2, 2, 3, 4, 4, 5, 5, 6, 6, 7}

// The two fists form the leading edge of each rider. Register the grip
// behind them, with room for the end caps on either side of the hands.
func gripAboveSole(im *image.RGBA) float64 {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	top, bottom := h, 0
	for y := h * 35 / 100; y < h*57/100; y++ {
		for x := max(0, w-max(1, h/64)); x < w; x++ {
			if im.Pix[y*im.Stride+x*4+3] >= 128 {
				top = min(top, y)
				bottom = max(bottom, y+1)
			}
		}
	}
	return float64(h) - .5*float64(top+bottom)
}

func (s *Stage) celScooter(c *gg.Context, i int, t, x float64) {
	phase, distance := stroke(t - .18*float64(len(s.Cast)-1-i))
	n := scooterCels[phase]
	frame := s.cel(i, "scoot", n)
	z := 279. * [...]float64{1, .99, .98, .96, .97, .98, .99, 1}[n] / float64(frame.Rect.Dy())
	x += distance
	y := 490. + float64(1-i)*14
	sole := y - 3
	// Only the pushing drawing extends a toe below the deck.
	if n == 3 {
		sole = y + 1
	}
	col, shine := teal, foam
	if i == 1 {
		col, shine = coral, "#FFBE86"
	}

	hub := y - 16
	contact(c, point{x + 14, hub + 20}, 126, 11, 0, .37)
	for _, off := range []float64{-66, 105} {
		s.wheel(c, x+off, hub, distance)
	}
	if deck := s.props["deck"]; deck != nil {
		c.DrawImage(deck, int(x)-118, int(y)-62)
	} else {
		bar(c, col, 9, x-66, hub, x-46, y+1)
		bar(c, col, 8, x-46, y+1, x+83, y+1)
		line(c, shine, 3, x-44, y, x+80, y)
		bar(c, col, 9, x+82, y+1, x+105, hub)
		bar(c, col, 9, x+105, hub, x+90, y-49)
	}

	grip := point{x + 61, sole - z*gripAboveSole(frame) + 4}
	bar(c, "#A5C6C5", 7, x+90, y-49, grip.x, grip.y)
	line(c, milk, 2, x+88, y-49, grip.x-2, grip.y)
	bar(c, col, 9, grip.x-28, grip.y+7, grip.x+35, grip.y-7)
	dot(c, gold, grip.x+35, grip.y-7, 6)
	drawCel(c, frame, grip.x+29-z*float64(frame.Rect.Dx())*.5, sole, z*float64(frame.Rect.Dy()), 1)
	dot(c, ink, grip.x-28, grip.y+7, 6)
	dot(c, shine, grip.x-28, grip.y+6, 4)
}
