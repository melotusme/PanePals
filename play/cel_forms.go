package play

import (
	"image"
	"math"

	"github.com/fogleman/gg"
)

// Each entry starts a hold on an entire drawing. Absolute times let a
// delayed render skip a hold without changing the duration of a phrase.
type celHold struct {
	at    float64
	frame int
}

func heldCel(t float64, score []celHold) int {
	n := score[0].frame
	for _, h := range score[1:] {
		if h.at > t {
			break
		}
		n = h.frame
	}
	return n
}

// A and C carry the opening and level palm press. B and D carry the
// higher cloud hands and the close. The intermediate cels are also used
// on the way back through the guard, with shorter holds than at the turns.
var taiSheets = [...]string{"tai-a", "tai-b", "tai-c", "tai-d"}
var taiHolds = []celHold{
	// Open the stance and float the wrists up before settling.
	{0, 0}, {.54, 16}, {.94, 1}, {1.21, 17}, {1.48, 18}, {1.76, 2},
	{2.15, 18}, {2.44, 17}, {2.69, 3}, {3.04, 19}, {3.36, 4},
	// Roll and press, draw back, repeat into a wider stance.
	{3.7, 20}, {3.96, 5}, {4.21, 21}, {4.45, 6}, {4.86, 22},
	{5.14, 5}, {5.42, 20}, {5.68, 7}, {6.02, 19}, {6.29, 4},
	{6.59, 20}, {6.85, 5}, {7.12, 21}, {7.39, 6}, {7.77, 22},
	{8.03, 5}, {8.28, 20}, {8.56, 7}, {8.84, 23}, {9.12, 29},
	// Cloud hands: low to high, then open like a crane's wings.
	{9.4, 8}, {9.69, 25}, {9.95, 24}, {10.21, 9}, {10.52, 24},
	{10.8, 25}, {11.07, 8}, {11.34, 30}, {11.6, 29}, {11.87, 13},
	{12.15, 29}, {12.44, 10}, {12.82, 26}, {13.12, 11}, {13.51, 27},
	{13.8, 12}, {14.16, 27}, {14.44, 28}, {14.72, 24}, {14.99, 9},
	{15.32, 24}, {15.6, 25}, {15.9, 8}, {16.22, 29}, {16.52, 23},
	// Return through the press and gather above the waist.
	{16.83, 7}, {17.13, 20}, {17.4, 5}, {17.68, 21}, {17.95, 6},
	{18.37, 22}, {18.66, 21}, {18.94, 5}, {19.22, 20}, {19.5, 23},
	{19.78, 29}, {20.06, 30}, {20.33, 8}, {20.6, 25}, {20.88, 24},
	{21.14, 9}, {21.46, 28}, {21.72, 27}, {22.01, 12}, {22.36, 27},
	// Fold, uncross, lower the palms, gather the feet.
	{22.66, 28}, {22.96, 25}, {23.26, 29}, {23.56, 13}, {23.87, 14},
	{24.32, 13}, {24.61, 29}, {24.88, 30}, {25.14, 23}, {25.41, 7},
	{25.66, 3}, {25.91, 17}, {26.16, 1}, {26.42, 16}, {26.72, 31},
	{27.04, 15}, {27.47, 0},
}

// Nominal height as a fraction of the standing drawing. These are fixed
// for each whole exposure, keeping head size consistent as knees bend.
var taiHeight = [...]float64{
	1, .964, .961, .932, .925, .922, .915, .924,
	.896, .896, .896, .896, .896, .896, .896, .965,
	.982, .951, .952, .93, .921, .918, .915, .913,
	.889, .889, .889, .889, .889, .889, .894, .965,
}

// Short attacks punctuate longer anticipations. Punch, stamp, elbow,
// second punch and double palm land on the same beats as the accents.
var bajiSheets = [...]string{"baji", "baji-b"}
var bajiHolds = []celHold{
	{0, 0}, {.27, 8}, {.44, 9}, {.56, 1}, {.82, 9}, {.99, 2}, {1.18, 10}, {1.28, 3},
	{1.47, 10}, {1.58, 2}, {1.74, 11}, {1.9, 12}, {2.04, 4},
	{2.39, 12}, {2.5, 11}, {2.57, 13}, {2.66, 5}, {2.76, 14}, {2.84, 6},
	{3.01, 14}, {3.1, 2}, {3.17, 10}, {3.23, 3}, {3.43, 10}, {3.55, 2},
	{3.72, 9}, {3.85, 1}, {4.06, 14}, {4.22, 15}, {4.36, 7},
	{4.7, 15}, {4.89, 14}, {5.05, 9}, {5.25, 1}, {5.46, 9}, {5.66, 8}, {5.92, 0},
}
var bajiHeight = [...]float64{
	1, .94, .94, .94, .97, .93, .93, .93,
	.954, .927, .931, .946, .949, .929, .928, .93,
}

// Silhouettes with outstretched hands have off-centre bounds. Place the
// midpoint of the shoes on the mark, using the lowest band of the cel.
// A raised knee leaves just the supporting shoe in that band.
func celSoleOffset(im *image.RGBA) float64 {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	left, right := w, 0
	for y := h - max(1, h/20); y < h; y++ {
		for x := 0; x < w; x++ {
			if im.Pix[y*im.Stride+x*4+3] >= 128 {
				left = min(left, x)
				right = max(right, x+1)
			}
		}
	}
	return .5 * float64(left+right-w)
}

func drawStandingCel(c *gg.Context, im *image.RGBA, at point, z, d float64) {
	drawCel(c, im, at.x-d*z*celSoleOffset(im), at.y, z*float64(im.Rect.Dy()), d)
}

// Only the strike drawings emit an accent. The stamp ring and rays
// are painted behind the cel so no line crosses a shoe or fist.
func bajiImpact(c *gg.Context, at point, size, d, t float64) {
	for _, h := range bajiHolds {
		age := (t - h.at) / .26
		if age < 0 || age >= 1 {
			continue
		}
		reach := 0.
		switch h.frame {
		case 5:
			c.SetRGBA(.99, .7, .26, .88*(1-age))
			c.SetLineWidth(6 * (1 - age))
			c.DrawEllipse(at.x+d*size*.27, at.y, 12+size*.24*math.Sqrt(age), 5+15*age)
			c.Stroke()
			continue
		case 3, 7:
			reach = .4
		case 6:
			reach = .245
		default:
			continue
		}
		radius := size * (.06 + .095*math.Sqrt(age))
		for j := -2; j <= 2; j++ {
			angle := float64(j) * .53
			dx, dy := d*math.Cos(angle), math.Sin(angle)
			x, y := at.x+d*size*reach+radius*dx, at.y-size*.56+radius*dy
			length := size * .063 * (1 - age)
			c.SetRGBA(1, .71, .23, 1-age)
			c.SetLineWidth(5 * (1 - age))
			c.DrawLine(x, y, x+length*dx, y+length*dy)
			c.Stroke()
		}
	}
}

func (s *Stage) celForms(_ *image.RGBA, c *gg.Context, t float64) {
	for i := range s.Cast {
		d := 1. - 2*float64(i)
		mark := point{432, 507}
		size := 434.
		if len(s.Cast) > 1 {
			mark.x -= 198 * d
			size = 350
		}
		u := max(0., t-.14*float64(i)*beat(t, 0, .87, s.Duration()))
		if s.alternate {
			u = t
			d = 1
		}
		var key string
		var n int
		var height float64
		if s.Kind == Taiji {
			frame := heldCel(u, taiHolds)
			key, n = taiSheets[frame/8], frame%8
			height = size * taiHeight[frame]
			breeze(c, mark.x, mark.y, d, taiClock(u), size*1.16, false)
		} else {
			bajiImpact(c, mark, size, d, u)
			frame := heldCel(u, bajiHolds)
			key, n = bajiSheets[frame/8], frame%8
			height = size * bajiHeight[frame]
			// Move onto the rear shoe before lifting the front knee.
			// During the stamp the planted shoe stays at the back of
			// the stance, even as the bounding box widens again.
			shift := [16]float64{4: .219, 11: .08, 12: .219, 13: .03}
			mark.x -= d * size * shift[frame]
		}
		cel := s.cel(i, key, n)
		z := height / float64(cel.Rect.Dy())
		contact(c, mark, size*.34, 16, 0, .32)
		drawStandingCel(c, cel, mark, z, d)
		if s.Kind == Taiji {
			breeze(c, mark.x, mark.y, d, taiClock(u), size*1.16, true)
		}
	}
}
