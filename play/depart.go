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
			settle := beat(u, .06, .42, .76)
			p.foot = point{x + 58*d*math.Sin(pi*lift), 435 + 32*settle - 634*lift}
			p.bend = .75 * settle
			p.tilt = -.13 * math.Sin(2*pi*lift)
			cloud(c, p.foot.x, p.foot.y+39)
			n := 16
			if f[Climb] != nil && u < .51 {
				n = Climb + 8
				p.height = 342
				p.bend *= .45
			} else if f[Scoop] != nil && u >= .51 {
				n = Scoop + 6
				p.height = 340
			}
			p.paint(im, f[n])
			for j := 0; j < 6; j++ {
				v := float64(j)
				star(c, p.foot.x+107*math.Cos(v*4), p.foot.y+59+42*v, 15*math.Sin(pi*lift), gold)
			}
		case Scoot:
			s.ride(im, c, f, i, t, x)
		case Garden:
			dip := ease((u - .46) / 1.19)
			p.foot.y += 354*dip - 25*beat(u, 0, .39, .77)
			p.tilt = .16 * math.Sin(pi*dip)
			n := 3 + int(4*t)%2
			if dip > .12 {
				n = 20
				if f[Scoop] != nil {
					n = Scoop + 10
				}
			}
			if dip > .61 {
				n = 19
			}
			p.paint(im.SubImage(image.Rect(0, 0, W, 497)).(*image.RGBA), f[n])
			growth := ease((t+.14)/.79) * (1 - ease((t-1.92)/.71))
			if growth > .001 {
				hedge(c, u, x, 507, 1.55*growth)
			}
		}
	}
	if s.Kind == Garden {
		butterfly(c, t, 432+186*math.Sin(3*t), 107+29*math.Sin(5*t)-184*ease((t-1)/1.58))
	}
}
