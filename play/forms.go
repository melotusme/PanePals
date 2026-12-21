package play

import (
	"github.com/fogleman/gg"
	"image"
	"math"
)

// The beats are absolute, so slow machines can drop a frame without
// accumulating timing errors between the two partners.
type movement struct {
	at          float64
	cell        int
	shift, sink float64 // lateral weight transfer and knee flexion
}

var taiChi = []movement{
	{0, 0, 0, 0}, {.57, 1, 0, .04}, {1.29, 2, -7, .36}, {1.98, 3, -19, .22},
	{2.74, 4, 7, .25}, {3.42, 5, 25, .37}, {4.06, 6, -10, .16}, {4.72, 7, 19, .32},
	{5.39, 6, -18, .11}, {6.10, 7, 16, .28}, {6.86, 8, -9, .04}, {7.77, 9, 22, .4},
	{8.63, 10, 0, .29}, {9.59, 11, 0, .01}, {10.8, 11, 0, 0},
}
var bajiQuan = []movement{
	{0, 0, 0, 0}, {.56, 1, 0, .12}, {.99, 2, -14, .19}, {1.28, 3, 21, 0},
	{1.71, 2, -8, .14}, {2.04, 4, -11, 0}, {2.52, 5, 0, .36}, {2.84, 6, 9, .12},
	{3.23, 7, 22, .16}, {3.85, 8, -15, .1}, {4.36, 9, 26, .19},
	{5.02, 10, 0, .25}, {5.65, 11, 0, 0}, {6.4, 11, 0, 0},
}

func practice(t float64, hard bool) (cell int, weight, sink, force float64, wrist point, step float64) {
	moves := taiChi
	if hard {
		moves = bajiQuan
	}
	k := 0
	for k < len(moves)-2 && moves[k+1].at <= t {
		k++
	}
	a, b := moves[k], moves[k+1]
	// Movement begins with the waist before the upper body changes guard.
	v := ease((t - a.at) / (b.at - a.at))
	if hard {
		for _, m := range moves {
			switch m.cell {
			case 3, 5, 6, 7, 9:
				force += beat(t, m.at-.13, m.at+.037, m.at+.27)
			}
		}
	}
	// Aim the palm at the next guard, follow a curved path between
	// contacts and retract after extension. Limit reach to one forearm.
	if !hard {
		palm := [...]point{{239, 245}, {265, 168}, {247, 224}, {256, 169}, {292, 118}, {304, 128}, {269, 92}, {290, 111}, {254, 74}, {297, 123}, {204, 158}, {249, 242}}
		width := [...]float64{20, 50, 65, 66, 95, 100, 65, 74, 84, 106, 56, 22}
		guide := func(from, to int, u float64) {
			size := math.Hypot(palm[to].x-palm[from].x, palm[to].y-palm[from].y)
			r := min(.48, 27/max(1., size)) * u
			wrist.x += (palm[to].x - palm[from].x) * r
			wrist.y += (palm[to].y - palm[from].y) * r
			step += max(-18., min(18., (width[to]-width[from])*.48)) * u
		}
		if k > 0 {
			guide(a.cell, moves[k-1].cell, 1-ease((t-a.at)/.29))
		}
		guide(a.cell, b.cell, ease((t-b.at+.34)/.34))
		wrist.y -= 8 * math.Sin(pi*v)
	}
	return a.cell, mix(a.shift, b.shift, v), mix(a.sink, b.sink, v), force, wrist, step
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
		cell, shift, bend, pulse, wrist, step := practice(u, hard)
		n := CloudHands + cell
		if hard {
			n = HorseStance + cell
		}
		breath := math.Sin(u * 2.92)
		p := pinned(x, y, size, d, 0, 181, 350)
		if f[n] != nil {
			sole := edge(f[n], 25, 315, 341, 361, false, point{181, 350})
			p = pinned(x, y, size, d, 0, 181, sole.y)
		}
		p.weight = shift
		p.bend = bend + .036*(1+breath)
		p.nod = -.016*breath - .032*pulse
		if !hard {
			p.reach = wrist.add(point{6 * math.Sin(4.1*u), 6 * math.Cos(4.1*u)})
			p.step = step
			breeze(c, x, y, d, u, size, false)
		} else {
			p.reach.x = 14 * pulse
			p.weight += 9 * pulse
		}
		if f[n] == nil {
			// Older packs have no dedicated forms. Use a short standing exercise.
			n = [...]int{15, 16, 15, 13, 11, 13, 4, 3, 16, 13, 15, 15}[cell]
			if hard {
				n = [...]int{15, 15, 10, 13, 11, 15, 13, 12, 10, 13, 15, 15}[cell]
			}
			p.foot = point{x, y}
			p.height = size * .81
			p.plant = 1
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
