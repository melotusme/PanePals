package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/fogleman/gg"
)

func TestCloudFootContacts(t *testing.T) {
	// Red only appears in the sole of the source shoe. Check the rendered
	// contacts, including the crouch, rather than just the ankle coordinates.
	blank := image.NewRGBA(image.Rect(0, 0, 384, 416))
	stand := image.NewRGBA(blank.Rect)
	draw.Draw(stand, image.Rect(153, 387, 177, 396), image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	r := cutFormArt(blank, blank, stand)
	for _, dir := range []float64{1, -1} {
		for n := 0; n < 42; n++ {
			at := float64(n) / FPS
			top := cloudCrest(at, dir, true)
			g := gg.NewContext(118, 70)
			g.Translate(59-top.x, 32-top.y)
			r.rideCloud(g, top, dir, at)
			im := g.Image().(*image.RGBA)
			var sole [2]int
			for y := 0; y < 70; y++ {
				for x := 0; x < 118; x++ {
					c := im.RGBAAt(x, y)
					if c.R > 180 && c.G < 60 {
						sole[x/59] = y
					}
				}
			}
			for _, y := range sole {
				if math.Abs(float64(y)-34) > 1 {
					t.Fatalf("t=%.3f direction %.0f: shoe lost cloud, rows %v", at, dir, sole)
				}
			}
		}
	}
}
func TestCloudCompression(t *testing.T) {
	rest, dip, rise := cloudAt(0), cloudAt(.36), cloudAt(.8)
	if dip.hip.y <= rest.hip.y+15 || rise.hip.y > rest.hip.y || rise.wave.fore <= 90 {
		t.Fatal("missing compression, extension or wave")
	}
	prev := rest
	for t0 := 0.; t0 < DepartDuration; t0 += 1. / FPS {
		a := cloudAt(t0)
		if math.Abs(a.hip.y-prev.hip.y) > 5 || math.Abs(a.wave.fore-prev.wave.fore) > 24 || math.Abs(a.wave.fore-a.wave.upper) > 135 {
			t.Fatal("abrupt launch or elbow reversal", t0, a)
		}
		prev = a
	}
}
