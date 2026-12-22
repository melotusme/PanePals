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
		impact := m.at
		if m.cell == 5 {
			impact += .14
		} // The stamping foot lands after the knee descends.
		v := (t - impact) / .32
		if v < 0 || v >= 1 {
			continue
		}
		switch m.cell {
		case 5:
			c.SetRGBA(.99, .7, .26, .88*(1-v))
			c.SetLineWidth(6 * (1 - v))
			c.DrawEllipse(x+d*size*99/416, y, 14+140*math.Sqrt(v), 5+22*v)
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

// Measure the stance in each drawing independently. Alternating between
// sheets otherwise moves the soles even during a stationary guard.
type formMarks struct {
	top, head, back, front, bottom int
}

func measureForm(im *image.RGBA) formMarks {
	span := func(y int, largest bool) (int, int) {
		left, right, start := 384, 0, -1
		for x := 11; x <= 373; x++ {
			if x < 373 && im.Pix[y*im.Stride+4*x+3] > 135 {
				if start < 0 {
					start = x
				}
				continue
			}
			if start >= 0 && x-start >= 4 {
				if !largest {
					left = min(left, start)
					right = x
				} else if x-start > right-left {
					left = start
					right = x
				}
			}
			start = -1
		}
		return left, right
	}
	var m formMarks
	for y := 36; y < 398; y++ {
		l, r := span(y, false)
		if l >= r {
			continue
		}
		if m.top == 0 {
			m.top = y
		}
		m.bottom = y
	}
	if m.bottom-m.top < 150 {
		return formMarks{}
	}
	l, r := span(m.top+69, true)
	m.head = (l + r) / 2
	y := m.bottom - 13
	l, r = span(y, false)
	if l >= r {
		return formMarks{}
	}
	if r-l < 75 {
		m.back, m.front = l+(r-l)/4, r-(r-l)/4
		return m
	}
	mid := (l + r) / 2
	a, b := mid, mid
	for a > l && im.Pix[y*im.Stride+4*a+3] < 136 {
		a--
	}
	for b < r && im.Pix[y*im.Stride+4*b+3] < 136 {
		b++
	}
	m.back, m.front = (a+l)/2, (b+r)/2
	return m
}

type formStance struct {
	back, front point
	center      point
}

// During the slow form one foot opens at a time. The horse stance is
// entered with a short hop. The knee lift keeps the rear shoe planted.
func stanceAt(t float64, base int, lean float64) formStance {
	hard := base == HorseStance
	back, front := 0., 0.
	height, shift := 338., 0.
	width, lift := 74., 10.
	switch base {
	case HorseStance:
		width, lift = 99, 15
		back = ease((t-.40)/.32) - ease((t-5.49)/.32)
		front = back
		knee := ease((t-1.89)/.30) - ease((t-2.37)/.30)
		shift = -74*knee + 28*beat(t, 2.87, 3.25, 3.83) + 19*beat(t, 4.09, 4.36, 4.88)
		height = 341 - 27*back + 24*knee - 8*beat(t, 2.43, 2.53, 2.75) - 6*beat(t, 3, 3.25, 3.82)
	case FormA:
		front = ease((t-.26)/.4) - ease((t-9.13)/.31)
		back = ease((t-.68)/.38) - ease((t-9.44)/.31)
	default:
		front = ease((t-.28)/.52) - ease((t-9.05)/.52)
		back = ease((t-.87)/.58) - ease((t-9.58)/.52)
	}
	a := point{-20 - (width-20)*back, -lift * math.Sin(pi*back)}
	b := point{20 + (width-20)*front, -lift * math.Sin(pi*front)}
	if hard {
		// Draw the lead foot in before the raised-knee key, then stamp
		// back out of it. The rear contact remains fixed throughout.
		drawIn := ease((t-1.90)/.14) - ease((t-2.52)/.14)
		b.x -= 49 * drawIn
		b.y -= 26 * drawIn
		height -= a.y
	} else {
		shift = .5*(a.x+b.x) + 9*math.Sin(t*2.2)*math.Sin(pi*t/10.8)
		height -= 3 * math.Sin(pi*t/10.8)
	}
	return formStance{a, b, point{shift + lean*300, -height}}
}

// Register the painted head and each planted foot separately. The pant legs
// absorb the small differences in stance width below the waist, keeping the
// upper-body drawing intact. Never blend two faces or duplicate the arms.
func alignForm(src *image.RGBA, m formMarks, s formStance, raised bool) *image.RGBA {
	const floor = 388
	out := image.NewRGBA(src.Rect)
	if raised {
		m.back = (m.back + m.front) / 2
		m.front = m.back
		s.front = s.back
	}
	back := s.back.add(point{float64(192 - m.back), float64(floor - m.bottom)})
	front := s.front.add(point{float64(192 - m.front), float64(floor - m.bottom)})
	top := s.center.add(point{float64(192 - m.head), float64(floor - m.top)})
	for y := 0; y < 416; y++ {
		hip := floor - 136
		if !raised && m.front-m.back < 54 {
			hip = floor - 109
		}
		legs := ease(float64(y-hip) / float64(floor-34-hip))
		if legs == 0 {
			// One rigid translation across the entire upper-body row.
			dx, sy := int(math.Round(top.x)), y-int(math.Round(top.y))
			if sy >= 0 && sy < 416 && dx > -384 && dx < 384 {
				off := max(0, dx) * 4
				start := max(0, -dx) * 4
				copy(out.Pix[y*out.Stride+off:(y+1)*out.Stride], src.Pix[sy*src.Stride+start:(sy+1)*src.Stride])
			}
			continue
		}
		a, b := top.to(back, legs), top.to(front, legs)
		left, right := float64(m.back)+a.x, float64(m.front)+b.x
		mid := (left + right) * .5
		half := max(7., (right-left)*.5-17)
		for x := 0; x < 384; x++ {
			v := clamp((float64(x) - mid + half) / (2 * half))
			if !raised && m.front-m.back < 54 && right-left > float64(m.front-m.back) {
				// Narrow stances have touching shoes. Split along their seam
				// while opening instead of stretching the seam into a band.
				if math.Abs(float64(x)-mid) < (right-left-float64(m.front-m.back))*.5 {
					continue
				}
				if float64(x) < mid {
					v = 0
				} else {
					v = 1
				}
			}
			u, w := x-int(math.Round(mix(a.x, b.x, v))), y-int(math.Round(mix(a.y, b.y, v)))
			if u < 0 || u >= 384 || w < 0 || w >= 416 {
				continue
			}
			i, j := y*out.Stride+x*4, w*src.Stride+u*4
			copy(out.Pix[i:i+4], src.Pix[j:j+4])
		}
	}
	return out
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
		if i < len(s.formArt) && s.formArt[i].head.art != nil {
			if !hard {
				breeze(c, x, y, d, u, size, false)
			}
			contact(c, point{x, y}, size*.37, 18, 0, .34)
			c.Push()
			c.Translate(x, y)
			scale := size / 446.
			c.Scale(d*scale, scale)
			s.formArt[i].paint(c, u, hard, d < 0)
			c.Pop()
			if hard {
				accents(c, x, y, d, u, size)
			} else {
				breeze(c, x, y, d, u, size, true)
			}
			continue
		}
		base, moves := f.form(hard)
		cell, lean := practice(u, hard, moves)
		if !hard {
			// Keep the support foot planted as the weight rolls between guards.
			lean += .009 * math.Sin(2*pi*t/5.8) * math.Sin(pi*clamp(u/10.8))
		}
		n := base + cell
		p := grounded(f[n], x, y, size, d, lean)
		frame := f[n]
		if src, ok := frame.(*image.RGBA); ok && src.Rect == image.Rect(0, 0, 384, 416) {
			if m := measureForm(src); m.bottom > 0 {
				frame = alignForm(src, m, stanceAt(u, base, lean), hard && cell == 4)
				p = pinned(x, y, size, d, 0, 181, 353)
			}
		}
		if !hard {
			breeze(c, x, y, d, u, size, false)
		}
		if f[n] == nil {
			// Older packs have no dedicated forms. Use a short standing exercise.
			n = [...]int{15, 16, 15, 13, 11, 13, 4, 3, 16, 13, 15, 15}[cell]
			if hard {
				n = [...]int{15, 15, 10, 13, 11, 15, 13, 12, 10, 13, 15, 15}[cell]
			}
			frame = f[n]
			p = grounded(frame, x, y, size*.81, d, lean)
		}
		contact(c, point{x, y}, size*.37, 18, 0, .34)
		p.paint(im, frame)
		if hard {
			accents(c, x, y, d, u, size)
		} else {
			breeze(c, x, y, d, u, size, true)
		}
	}
}
