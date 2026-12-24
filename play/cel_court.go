package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// The reference mark is a point on a complete drawing: the top of a shoe,
// the sweet spot of a racket, or a palm. No limb is animated separately.
type courtDrawing struct {
	art     *image.RGBA
	x, d, z float64
	mark    point
	angle   float64
}

func (a courtDrawing) paint(c *gg.Context) {
	shade(c, a.x, ground, 76)
	drawCel(c, a.art, a.x, ground, a.z*float64(a.art.Rect.Dy()), a.d)
}

func (s *Stage) onCourt(i int, key string, n int, shift float64) courtDrawing {
	art := s.cel(i, key, n)
	x, d := s.origin(i)
	z := 1.1
	if key == "badminton" {
		z = 1.03
	} else if key == "overhead" {
		// Allow extra space above the crown for the rising racket on this sheet.
		z = 1.15
	}
	// Let the leading foot travel, while keeping the balancing foot planted.
	off := celSoleOffset(art)
	if key == "throw" || key == "catch" || key == "windup" || key == "badminton" || key == "overhead" {
		off = math.Max(-28, math.Min(28, off))
	}
	x += d * (shift - z*off)
	w := z * float64(art.Rect.Dx())
	x = math.Max(w/2+5, math.Min(float64(max(W, s.width))-w/2-5, x))
	return courtDrawing{art: art, x: x, d: d, z: z}
}

func (a courtDrawing) fromEdge(right bool, inset, up float64) point {
	along := float64(a.art.Rect.Dx())*.5 - inset
	if !right {
		along = -along
	}
	return point{a.x + a.d*a.z*along, ground - a.z*up}
}

func toeTop(art *image.RGBA) float64 {
	h := art.Rect.Dy()
	x := art.Rect.Dx() - 9
	seen := false
	for y := h - 1; y >= h/2; y-- {
		if art.RGBAAt(x, y).A > 110 {
			seen = true
		} else if seen {
			return float64(h - y - 1)
		}
	}
	return float64(h) * .45
}

var strikes = map[int][]celHold{
	// The second strip carries the racket up behind the head, across
	// the crown, and down through the follow-through after contact.
	Badminton: {{-3, 0}, {-.54, 1}, {-.435, 2}, {-.344, 3}, {-.292, 8}, {-.216, 9}, {-.162, 10}, {-.107, 11}, {-.056, 12},
		{-.023, 4}, {.044, 13}, {.098, 5}, {.151, 14}, {.207, 6}, {.281, 15}, {.389, 7}, {.55, 0}},
	Jianzi:   {{-3, 0}, {-.62, 1}, {-.44, 2}, {-.24, 3}, {-.038, 4}, {.078, 5}, {.205, 6}, {.42, 7}, {.7, 0}},
	Football: {{-3, 0}, {-.55, 1}, {-.38, 2}, {-.27, 3}, {-.118, 4}, {-.035, 5}, {.063, 6}, {.25, 7}, {.59, 0}},
}

func (s *Stage) strikeCel(i int, t float64) courtDrawing {
	span := period(s.Kind)
	u := math.Remainder(t-float64(i)*span, span*float64(len(s.Cast)))
	if s.alternate {
		u = math.Remainder(t, span)
	}
	n := heldCel(u, strikes[s.Kind])
	a := s.onCourt(i, sceneSheets[s.Kind][n/8], n%8, 0)
	switch s.Kind {
	case Football:
		a.mark = a.fromEdge(true, -30/a.z, 31)
	case Jianzi:
		// Scan from the sole upwards so a hand above the foot cannot
		// capture the shuttle. The brass base extends 4px below its origin.
		a.mark = a.fromEdge(true, -1, toeTop(a.art)+3)
	case Badminton:
		a.mark = a.fromEdge(true, 21, float64(a.art.Rect.Dy())-23)
	}
	return a
}

// Wind up, pause with the weight on the rear foot, swing through and
// release. The receiving hands close and cushion the bag before switching.
var serveCels = []celHold{
	{0, 0}, {.105, 1}, {.203, 2}, {.283, 3}, {.36, 4}, {.44, 5},
	{.628, 6}, {.704, 7}, {.772, 8}, {.824, 9}, {.865, 10}, {.964, 11}, {1.17, 12},
}
var receiveCels = []celHold{
	{0, 0}, {.98, 1}, {1.38, 2}, {1.66, 3}, {1.815, 4}, {1.93, 5}, {2.01, 6}, {2.09, 7},
}

type gripMark struct {
	key                     string
	n                       int
	shift, inset, up, angle float64
	rear                    bool
}

var serveMarks = [...]gripMark{
	{"throw", 0, 0, 22, 119, 0, false}, {"throw", 1, -3, 15, 96, -.14, true},
	{"windup", 0, -6, 43, 86, -.3, true}, {"windup", 1, -9, 15, 104, -.43, true},
	{"windup", 2, -11, 14, 109, -.57, true}, {"windup", 3, -15, 14, 134, -.65, true},
	{"windup", 4, -9, 36, 89, -.49, true}, {"windup", 5, 0, 115, 62, -.29, true},
	{"windup", 6, 10, 39, 87, -.07, false}, {"windup", 7, 21, 16, 127, .09, false},
	{"throw", 5, 27, 14, 170, .23, false}, {"throw", 6, 29, 14, 188, .35, false}, {"throw", 7, 12, 24, 123, 0, false},
}
var receiveMarks = [...]gripMark{
	{"catch", 0, 0, 26, 113, 0, false}, {"catch", 1, 0, 24, 132, 0, false},
	{"catch", 2, 7, 23, 150, 0, false}, {"catch", 3, 14, 24, 176, .26, false},
	{"catch", 4, 14, 23, 151, .16, false}, {"catch", 5, 9, 26, 126, .1, false},
	{"catch", 6, 4, 25, 106, .04, false}, {"catch", 7, 0, 23, 116, 0, false},
}

func (s *Stage) bagCel(i int, t float64) courtDrawing {
	j := int(math.Floor((t + 1e-8) / tossPeriod))
	u := t - float64(j)*tossPeriod
	m := receiveMarks[heldCel(u, receiveCels)]
	if (s.alternate || i == j%len(s.Cast)) && u < 1.38 {
		m = serveMarks[heldCel(u, serveCels)]
	}
	a := s.onCourt(i, m.key, m.n, m.shift)
	a.mark = a.fromEdge(!m.rear, m.inset, m.up)
	a.angle = a.d * m.angle
	return a
}

func (s *Stage) celToss(c *gg.Context, t float64) {
	t = math.Mod(t, 4*tossPeriod)
	for i := range s.Cast {
		s.bagCel(i, t).paint(c)
	}
	for pass := 0; pass < s.passes(); pass++ {
		p, angle := trajectory(t, len(s.Cast) == 1, func(i int, t float64, _ bool) (point, float64) {
			i ^= pass
			a := s.bagCel(i, t)
			return a.mark, a.angle
		})
		if pass == 1 {
			u := clamp((math.Mod(t, tossPeriod) - release) / (catchTime - release))
			p.y += 4 * 105 * u * (1 - u)
			angle -= 4 * pi * u * (1 - 2*float64(int(t/tossPeriod)%2))
		}
		shade(c, p.x, ground, 15+p.y/20)
		s.drawBag(c, p, angle, math.Mod(t, tossPeriod)-release)
	}
}
func (s *Stage) passes() int {
	if s.alternate {
		return 2
	}
	return 1
}
func (s *Stage) celCourt(t float64) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, max(W, s.width), H))
	c := gg.NewContextForRGBA(im)
	if s.Kind == Bag {
		s.celToss(c, t)
		return im
	}
	span := period(s.Kind)
	// Show the backswing before the first strike. Begin on the last
	// incoming shot so the cycle wraps without an extra wait.
	t = math.Mod(t+span*6-.54, span*6)
	j := int(t / span)
	u := t/span - float64(j)
	for i := range s.Cast {
		s.strikeCel(i, t).paint(c)
	}
	for pass := 0; pass < s.passes(); pass++ {
		from, to := (j+pass)%len(s.Cast), (j+pass+1)%len(s.Cast)
		a := s.strikeCel(from, float64(j)*span).mark
		b := s.strikeCel(to, float64(j+1)*span).mark

		dx := b.x - a.x
		r := passFraction(s.Kind, u)
		p := a.to(b, r)
		if len(s.Cast) == 1 {
			p.x += 152 * math.Sin(pi*u)
			dx = 152 * pi * math.Cos(pi*u)
		}
		peak := float64(225 + 26*(j%3))
		angle := .24 * math.Sin(2*pi*u)
		switch s.Kind {
		case Badminton:
			peak = min(83+float64(j%3)*13, min(a.y, b.y)-49)
			if len(s.Cast) > 1 {
				dx *= 1.55 - 1.1*u
			}
			angle = math.Atan2(-dx, 4*peak*(2*u-1))
		case Football:
			peak = 48 + float64(j%3)*41
			angle = (p.x - a.x) / 33
			if j%3 == 0 && !s.alternate {
				// A lower pass travels in two arcs, losing energy on the bounce.
				const bounce = .56
				const turf = ground - 33
				if u < bounce {
					p.y = mix(a.y, turf, u/bounce) - 740*u*(bounce-u)
				} else {
					p.y = mix(turf, b.y, (u-bounce)/(1-bounce)) - 740*(u-bounce)*(1-u)
				}
				peak = 0
			}
		}
		// Keep a full ball diameter between the two arcs at midcourt.
		if s.alternate {
			switch s.Kind {
			case Football:
				peak = []float64{142, 38}[pass]
			case Badminton:
				if pass == 1 {
					peak -= 66
				}
				angle = math.Atan2(-dx, 4*peak*(2*u-1))
			case Jianzi:
				peak -= float64(pass) * 104
			}
		}
		p.y -= 4 * peak * u * (1 - u)
		shade(c, p.x, 520, 13+p.y/24)
		s.shuttle(c, s.Kind, p, angle)
	}
	return im
}
