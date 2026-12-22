package play

import (
	"bytes"
	_ "embed"
	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
	"image"
	"image/draw"
	"image/png"
	"math"
	"sync"
)

//go:embed track.png
var trackPNG []byte

//go:embed rail.png
var railPNG []byte

var slideLayers = sync.OnceValues(func() (*image.RGBA, *image.RGBA) {
	layer := func(data []byte) *image.RGBA {
		src, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		dst := image.NewRGBA(image.Rect(0, 0, W, H))
		xd.BiLinear.Scale(dst, dst.Rect, src, src.Bounds(), draw.Src, nil)
		return dst
	}
	return layer(trackPNG), layer(railPNG)
})

const climbDuration = 8 * .46
const slideTurn = 3.85 + (climbDuration - 2.37)

// Project from the same centimetre coordinates as tools/playground.py.
// Positive depth goes away from the camera, positive elevation goes up.
func project(x, depth, z float64) point {
	return point{x, 288 + .916515139*(242-z) - .4*depth}
}
func track(r float64) point {
	return project(273+459*r, 144-120*ease(r), 211-178*ease(r))
}
func contact(c *gg.Context, at point, rx, ry, slope, alpha float64) {
	c.Push()
	defer c.Pop()
	c.Translate(at.x, at.y)
	c.Rotate(slope)
	c.Scale(rx, ry)
	for j := 12; j >= 1; j-- {
		r := float64(j) / 12
		c.SetRGBA(.18, .07, .025, alpha*(1-r*.84)/5)
		c.DrawCircle(0, 0, r)
		c.Fill()
	}
}

func (s *Stage) slide(im *image.RGBA, c *gg.Context, t float64, front bool) {
	if !front {
		guide(c)
	}
	for i, f := range s.Cast {
		elapsed := t - (slideTurn-.19)*float64(i)
		u := elapsed - 1.08
		if elapsed >= 0 {
			// Allow a full weight transfer on each tread without slowing the descent.
			u = min(elapsed/climbDuration, 1)*2.37 + max(0., elapsed-climbDuration) - 1.08
		}
		// The second player walks onto the ladder as soon as it is clear.
		turn := u < -1.08 && u >= -1.42 && s.costumes[i].shirt != nil
		if front != ((u < -1.08 && !turn) || u >= 3.36) {
			continue
		}
		p := pose{height: 214, dir: 1}
		n := 0
		switch {
		case turn:
			a := climbStride(0)
			a.step = (u + 1.08) / .34
			a.paint(im, c, f, s.costumes[i])
			continue
		case u < -1.08:
			walk := 1.7
			if s.costumes[i].shirt != nil {
				walk -= .34
			}
			r := ease((u + 2.78) / walk)
			p.foot = point{332 - 277*r, 530 - 29*r}
			p.tilt = .053 * math.Sin(4*t)
			p.nod = .073 * math.Sin(4*t-.5)
			if r > 0 {
				p.dir = -1
				n = 9 + int(12*r)%6
				p.foot.y -= 10 * math.Pow(math.Sin(4*pi*r), 2)
			} else if t > .45 {
				n = 3 + int(t*3)%2
				p.dir = -1
			}
			contact(c, p.foot, 84, 11, 0, .31)
		case u < 1.29:
			climbStride((u+1.08)/2.37).paint(im, c, f, s.costumes[i])
			continue
		case u < 1.93:
			// Stay on the platform until both feet are down, squat, then sit.
			if k := s.costumes[i]; k.shirt != nil {
				r := clamp((u - 1.29) / .64)
				at, body := sitOnDeck(r)
				contact(c, point{at.x, track(0).y}, 36, 8, 0, .48*ease(r))
				body.drawRide(im, k, at, climbProjection, 1, Slide)
				if r < .29 {
					wrapRail(c, rails[0].end, 0)
				}
				continue
			}
			r := ease((u - 1.43) / .5)
			at := project(237+36*r, 144, 212-r)
			p.foot = at
			if f[Climb] != nil {
				n = Climb + 3
				p = pinned(at.x, at.y, 242, 1, 0, 172, 343)
				p.bend = .21 * r
				if r > .54 {
					n = Climb + 4
					p = pinned(at.x, at.y, 279, 1, -.04, 143, 305)
				}
			}
			contact(c, at, 35, 7, 0, .38)
		case u < 3.36:
			elapsed := (u - 1.93) / 1.43
			// Acceleration on entry, peak speed on the steepest part, run out
			// with horizontal momentum so the passenger clears the last lip.
			r := elapsed * elapsed * (2.43 - 1.43*elapsed)
			at := track(r)
			at.x -= 19 * ease((r-.72)/.28)
			at.y += 12 * math.Sin(pi*r)
			slope := math.Atan2(211*6*r*(1-r), 459)
			contact(c, at.add(point{19, 3}), 101+25*r, 22, slope, .53)
			contact(c, at.add(point{8, -4}), 69, 12, slope, .36)
			p.foot = at
			p.height = 222 + 49*ease(r)
			p.tilt = -.14 * math.Sin(pi*r)
			if f[Climb] != nil {
				n = Climb + 4
				if r > .072 {
					n = Climb + 5
				}
				if r > .47 {
					n = Climb + 6
				}
				if r > .948 {
					n = Climb + 7
				}
				p = pinned(at.x, at.y, 279+42*ease(r), 1, .79*slope-.038, 143, 305)
			} else if r > .25 {
				n = 2
			}
			p.nod = -.045 * math.Sin(2*pi*r)
		case u < 4.02:
			r := (u - 3.36) / .66
			at := track(1).add(point{-19, 0}).to(point{704, 536}, ease(r))
			at.x += 7 * math.Sin(2*pi*r)
			at.y -= 16 * math.Sin(pi*r)
			p.foot = at
			p.height = 271
			p.bend = .38 * beat(r, .38, .76, 1)
			n = 2
			if f[Climb] != nil {
				n = Climb + 7
				p = pinned(at.x, at.y, 321, 1, .1*math.Sin(2*pi*r), 143, 305)
				p.nod = .1 * math.Sin(2*pi*r)
			}
			contact(c, point{at.x, 538}, 100, 16, 0, .39*ease(r))
		case i == 0 && len(s.Cast) > 1 && u < 5.2:
			r := ease((u - 4.02) / 1.18)
			p.foot = point{704 - 348*r, 536 - 11*math.Pow(math.Sin(5*pi*r), 2)}
			p.height = 235
			p.dir = -1
			n = 9 + int(12*r)%6
			contact(c, point{p.foot.x, 538}, 75, 12, 0, .3)
		default:
			p.foot = point{704, 536}
			if i == 0 && len(s.Cast) > 1 {
				p.foot.x = 356
				p.dir = -1
			}
			p.height = 235
			p.tilt = .056 * math.Sin(5*u)
			p.nod = .076 * math.Sin(5*u-.7)
			n = 3 + int(3*u)%2
			if i == 0 && u > slideTurn+1.57 && u < slideTurn+2.55 && f[Climb] != nil {
				n = Climb + 10
				p.dir = 1
				p.height = 269
			}
			contact(c, p.foot, 76, 11, 0, .29)
		}
		p.paint(im, f[n])
	}
}
