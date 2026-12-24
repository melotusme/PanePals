package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

const DepartDuration = 2.65

func cloud(c *gg.Context, x, y float64) {
	for j, col := range []string{"#599DB1", "#B3E4F2", "#FFFEF1"} {
		v := y - float64(j)*6
		oval(c, col, x, v, 179, 32)
		for i := -2; i <= 2; i++ {
			u := float64(i)
			oval(c, col, x+61*u, v-9, 51, 68-9*u*u)
		}
	}
}

// Leave room for both cloud rims even when the second rider starts late.
// The crest is the contact surface, shared by shoes and the cloud drawing.
func cloudCrest(u, d float64, pair bool) point {
	lift := ease((u - .45) / 1.89)
	x := 432. + 58*math.Sin(pi*lift)
	if pair {
		x = 432 - d*(196+26*math.Sin(pi*lift))
	}
	return point{x, 388 + 32*beat(u, .06, .42, .76) - 634*lift}
}
func (s *Stage) depart(im *image.RGBA, c *gg.Context, t float64) {
	for i, f := range s.Cast {
		d := 1. - 2*float64(i)
		u := t - .21*float64(i)
		x := 432.
		if len(s.Cast) > 1 {
			x -= 170 * d
		}
		p := pose{foot: point{x, 469}, height: 291, dir: d}
		switch s.Kind {
		case Fly:
			lift := ease((u - .45) / 1.89)
			top := cloudCrest(u, d, len(s.Cast) > 1)
			cloud(c, top.x, top.y+89)
			if i < len(s.formArt) && s.formArt[i].head.art != nil {
				s.formArt[i].rideCloud(c, top, d, u)
			} else {
				n, size := 16, 277.
				if f[Climb] != nil {
					n, size = Climb+10, 326
					if u < .44 {
						n = Climb + 8
					}
					if u > .72 && f[Scoop] != nil {
						n = Scoop + 9
					}
				}
				p = grounded(f[n], top.x, top.y+7, size, d, -.055*math.Sin(2*pi*lift))
				p.bend = .22 * beat(u, .06, .36, .55)
				p.nod = -.04 * math.Sin(pi*lift)
				p.paint(im, f[n])
			}
			for j := 0; j < 6; j++ {
				v := float64(j)
				star(c, top.x+107*math.Cos(v*4), top.y+66+42*v, 15*math.Sin(pi*lift), gold)
			}
		case Scoot:
			s.ride(im, c, f, i, t, x)
		case Garden:
			dip := ease((u - .46) / 1.19)
			p.foot.y += 354 * dip
			p.nod = -.04 * beat(u, 0, .39, .77)
			p.tilt = .16 * math.Sin(pi*dip)
			n := 3 + int(4*t)%2
			if dip > .12 {
				n = 20
			}
			if dip > .61 {
				n = 19
			}
			p.paint(im.SubImage(image.Rect(0, 0, W, 497)).(*image.RGBA), f[n])
			growth := ease((t + .14) / .79)
			if growth > .001 {
				s.hedge(c, u, x, 507+360*ease((t-1.92)/.71), 1.55*growth)
			}
		}
	}
	if s.Kind == Garden {
		butterfly(c, t, 432+186*math.Sin(3*t), 107+29*math.Sin(5*t)-184*ease((t-1)/1.58))
	}
}
