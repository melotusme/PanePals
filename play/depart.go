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
func scooter(c *gg.Context, x, y, wheel float64, col string) {
	for _, off := range []float64{-76, 79} {
		dot(c, ink, x+off, y, 28)
		dot(c, lemon, x+off, y, 21)
		for j := 0; j < 3; j++ {
			a := wheel + 2*pi*float64(j)/3
			line(c, coral, 4, x+off, y, x+off+18*math.Cos(a), y+18*math.Sin(a))
		}
		bolt(c, x+off, y)
	}
	bar(c, col, 11, x-76, y-18, x+72, y-18)
	bar(c, col, 9, x+79, y-9, x+58, y-154)
	bar(c, lemon, 9, x+36, y-154, x+79, y-154)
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
			p.paint(im, f[16])
			for j := 0; j < 6; j++ {
				v := float64(j)
				star(c, p.foot.x+107*math.Cos(v*4), p.foot.y+59+42*v, 15*math.Sin(pi*lift), gold)
			}
		case Scoot:
			// Depart in front-to-back order so the scooters cannot collide.
			u = t - .32*float64(len(s.Cast)-1-i)
			drive := ease((u - .39) / 1.91)
			push := beat(u, 0, .32, .6) + beat(u, .74, .91, 1.12)
			x += 903*drive - 17*push
			y := 490 + 3*math.Sin(14*drive)
			scooter(c, x, y, 903*drive/28, []string{teal, coral}[i])
			p.foot = point{x, y - 21}
			p.dir = 1
			p.tilt = .054 + .084*push
			p.bend = .22 * push
			n := 13
			if push > .55 {
				n = 10
			}
			p.paint(im, f[n])
		case Garden:
			dip := ease((u - .46) / 1.19)
			p.foot.y += 354*dip - 25*beat(u, 0, .39, .77)
			p.tilt = .16 * math.Sin(pi*dip)
			n := 3 + int(4*t)%2
			if dip > .12 {
				n = 20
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
