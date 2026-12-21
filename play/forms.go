package play

import (
	"github.com/fogleman/gg"
	"image"
	"math"
)

// The beats are absolute, so slow machines can drop a frame without
// accumulating timing errors between the two partners.
type movement struct {
	at   float64
	cell int
	lean float64 // radians around the soles, positive toward the partner
}

// The drawings already contain the changes in stance, reach and depth.
// Ease into each guard, then let the body settle before changing cells.
var taiChi = []movement{
	{0, 0, 0}, {.55, 1, -.006}, {1.17, 2, .005}, {1.69, 3, -.012},
	{2.37, 4, .004}, {2.91, 5, .016}, {3.77, 6, -.013}, {4.36, 7, .011},
	{5.05, 6, -.013}, {5.69, 7, .011}, {6.43, 8, -.009}, {7.46, 9, .015},
	{8.47, 10, -.006}, {9.37, 11, 0}, {10.8, 11, 0},
}
var bajiQuan = []movement{
	{0, 0, 0}, {.56, 1, 0}, {.99, 2, -.016}, {1.28, 3, .018},
	{1.71, 2, -.009}, {2.04, 4, -.012}, {2.52, 5, 0}, {2.84, 6, .009},
	{3.23, 7, .016}, {3.85, 8, -.015}, {4.36, 9, .017},
	{5.02, 10, 0}, {5.65, 11, 0}, {6.4, 11, 0},
}

// Cells 0..11 are sheet A and 12..23 sheet B. Revisit the intervening
// guards as the palms reverse direction, then bring the feet together.
var longForm = []movement{
	{0, 12, 0}, {.46, 0, -.004}, {.72, 13, -.007}, {.96, 1, -.005},
	{1.33, 14, .005}, {1.63, 2, 0}, {1.85, 15, -.012},
	{2.20, 3, -.004}, {2.48, 16, .005}, {2.82, 4, .01}, {3.04, 17, .016},
	{3.48, 4, .01}, {3.68, 5, .003}, {3.89, 6, -.012}, {4.20, 7, .005},
	{4.53, 3, .011}, {4.80, 5, .002}, {5.07, 6, -.013}, {5.39, 7, .011},
	{5.74, 6, 0}, {6.00, 18, -.007}, {6.29, 8, -.011}, {6.63, 19, -.009},
	{7.05, 18, -.006}, {7.27, 20, .002}, {7.49, 9, .008}, {7.78, 21, .016},
	{8.22, 9, .006}, {8.44, 20, 0}, {8.68, 22, -.006}, {9.02, 10, 0},
	{9.32, 23, 0}, {9.62, 11, 0}, {9.96, 12, 0}, {10.8, 12, 0},
}

func (f *Frames) form(hard bool) (int, []movement) {
	if hard {
		return HorseStance, bajiQuan
	}
	if f[FormA] != nil && f[FormB] != nil {
		return FormA, longForm
	}
	return CloudHands, taiChi
}

func practice(t float64, hard bool, moves []movement) (int, float64) {
	k := 0
	for k < len(moves)-2 && moves[k+1].at <= t {
		k++
	}
	a, b := moves[k], moves[k+1]
	start := a.at
	if hard {
		start = max(start, b.at-.16)
	}
	return a.cell, mix(a.lean, b.lean, ease((t-start)/(b.at-start)))
}

// Rotate the entire illustration about the support foot. Find the lowest
// painted row after rotation so even wide lunges stay on the floor.
func grounded(src image.Image, x, y, size, d, angle float64) pose {
	p := pinned(x, y, size, d, angle, 181, 350)
	im, ok := src.(*image.RGBA)
	if !ok || im.Rect != image.Rect(0, 0, 384, 416) {
		return p
	}
	sn, cs := math.Sincos(angle)
	bottom := -416.
	for j := 397; j >= 36; j-- {
		if float64(j+1-398)*cs+181*math.Abs(sn) < bottom {
			break
		}
		for i := 11; i < 373; i++ {
			if im.Pix[j*im.Stride+4*i+3] > 135 {
				bottom = max(bottom, float64(j+1-398)*cs+float64(i-192)*sn)
			}
		}
	}
	if bottom > -416 {
		p.foot.y = y - bottom*size/416
	}
	return p
}

// A curved ribbon of falling leaves traces alternating high and low clouds.
// The near half of the orbit passes in front of the sleeves.
func breeze(c *gg.Context, x, y, d, t, size float64, near bool) {
	for i := 0; i < 7; i++ {
		a := t*1.55 + float64(i)*2*pi/7
		z := math.Sin(a)
		if (z > 0) != near {
			continue
		}
		r := math.Sin(pi*clamp((t-.62)/9.15)) * (.75 + .25*z)
		if r < .05 {
			continue
		}
		for j := 8; j >= 0; j-- {
			q := a - .046*float64(j)
			u := x + d*size*.44*math.Cos(q)
			v := y - size*(.36+.113*math.Sin(2*q)+.06*math.Cos(t*1.3)) + z*size*.078
			if j > 0 {
				c.SetRGBA(.19, .66, .58, r*(9-float64(j))*.058)
				c.DrawCircle(u, v, r*(5-.4*float64(j)))
				c.Fill()
				continue
			}
			c.Push()
			c.Translate(u, v)
			c.Rotate(q + .45*math.Sin(4*t+q))
			oval(c, []string{"#69BFA0", "#D6BB70", "#95D6BB"}[i%3], 0, 0, 10*r, 4*r)
			line(c, milk, r, -6*r, 0, 3*r, 0)
			c.Pop()
		}
	}
}

func accents(c *gg.Context, x, y, d, t, size float64) {
	for _, m := range bajiQuan {
		v := (t - m.at) / .32
		if v < 0 || v >= 1 {
			continue
		}
		switch m.cell {
		case 5:
			c.SetRGBA(.99, .7, .26, .88*(1-v))
			c.SetLineWidth(6 * (1 - v))
			c.DrawEllipse(x+d*size*.21, y, 14+140*math.Sqrt(v), 5+22*v)
			c.Stroke()
		case 3, 6, 7, 9:
			for j := -2; j <= 2; j++ {
				a := float64(j) * .36
				r := size*.28 + 83*math.Sqrt(v)
				if m.cell == 6 || m.cell == 7 {
					r -= 50
				}
				p := point{x + d*r*math.Cos(a), y - size*.42 + r*.51*math.Sin(a)}
				c.SetRGBA(1, .65+.1*math.Cos(a), .26, 1-v)
				c.SetLineWidth(5 * (1 - v))
				c.DrawLine(p.x, p.y, p.x+d*33*(1-v)*math.Cos(a), p.y+30*(1-v)*math.Sin(a))
				c.Stroke()
			}
		}
	}
}

// The drawing sheets use a 10.8-unit score. Breathe between phrases,
// never stop between consecutive drawings of the same gesture.
const taiSeconds = 28.

func taiClock(t float64) float64 {
	phrases := [...][2]float64{{0, 0}, {4.4, 1.33}, {8.7, 3.04}, {16.2, 6}, {20, 7.05}, {23, 8.22}, {taiSeconds, 10.8}}
	for i, b := range phrases[1:] {
		if t <= b[0] {
			a := phrases[i]
			r := clamp((t - a[0]) / (b[0] - a[0]))
			return mix(a[1], b[1], .55*r+.45*ease(r))
		}
	}
	return 10.8
}
func (s *Stage) forms(im *image.RGBA, c *gg.Context, t float64) {
	hard := s.Kind == Baji
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		x, y, size := 432., 507., 525.
		if len(s.Cast) > 1 {
			x -= 198 * d
			size = 414
		}
		delay := .26
		if hard {
			delay = .15
		}
		u := max(0., t-delay*float64(i)*beat(t, 0, .87, s.Duration()))
		if !hard {
			u = taiClock(u)
		}
		base, moves := f.form(hard)
		cell, lean := practice(u, hard, moves)
		if !hard {
			// Keep the support foot planted as the weight rolls between guards.
			lean += .009 * math.Sin(2*pi*t/5.8) * math.Sin(pi*clamp(u/10.8))
		}
		n := base + cell
		p := grounded(f[n], x, y, size, d, lean)
		if !hard {
			breeze(c, x, y, d, u, size, false)
		}
		if f[n] == nil {
			// Older packs have no dedicated forms. Use a short standing exercise.
			n = [...]int{15, 16, 15, 13, 11, 13, 4, 3, 16, 13, 15, 15}[cell]
			if hard {
				n = [...]int{15, 15, 10, 13, 11, 15, 13, 12, 10, 13, 15, 15}[cell]
			}
			p.foot = point{x, y}
			p.height = size * .81
		}
		contact(c, point{x, y}, size*.37, 18, 0, .34)
		p.paint(im, f[n])
		if hard {
			accents(c, x, y, d, u, size)
		} else {
			breeze(c, x, y, d, u, size, true)
		}
	}
}
