package play

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/fogleman/gg"
)

func TestCelFormsScore(t *testing.T) {
	for _, kind := range []int{Taiji, Baji} {
		s := New(kind, testCast())
		score, drawings := bajiHolds, 16
		if kind == Taiji {
			score, drawings = taiHolds, 32
		}
		counts := make([]int, drawings)
		prev := 0.
		for i, h := range score {
			if i > 0 && (h.at <= prev || score[i-1].frame == h.frame) {
				t.Fatalf("non-advancing hold in scene %d at %.2fs", kind, h.at)
			}
			if kind == Taiji && i > 0 && (h.at-prev < .2 || h.at-prev > .55) {
				t.Fatalf("rushed or stalled tai chi at %.2fs", h.at)
			}
			prev = h.at
		}
		for f := 0; float64(f) < s.Duration()*FPS; f++ {
			n := heldCel(float64(f)/FPS, score)
			if n < 0 || n >= drawings {
				t.Fatalf("invalid frame %d", n)
			}
			counts[n]++
		}
		for n, count := range counts {
			if count < 2 {
				t.Fatalf("scene %d misses drawing %d", kind, n)
			}
		}
		if heldCel(0, score) != heldCel(s.Duration(), score) {
			t.Fatalf("scene %d lacks closing guard", kind)
		}
	}
	for _, h := range []celHold{{1.28, 3}, {2.66, 5}, {2.84, 6}, {3.23, 3}, {4.36, 7}} {
		if heldCel(h.at, bajiHolds) != h.frame {
			t.Fatal("strike out of time with accent", h)
		}
	}
}

func TestCelFormsPlantedFoot(t *testing.T) {
	// A long reach makes the centre of the crop a poor foot anchor.
	src := image.NewRGBA(image.Rect(0, 0, 120, 160))
	paint := image.NewUniform(color.RGBA{R: 120, A: 255})
	for _, r := range []image.Rectangle{image.Rect(0, 0, 60, 160), image.Rect(60, 48, 120, 66)} {
		draw.Draw(src, r, paint, image.Point{}, draw.Src)
	}
	for _, dir := range []float64{1, -1} {
		dst := image.NewRGBA(image.Rect(0, 0, 260, 200))
		drawStandingCel(gg.NewContextForRGBA(dst), src, point{130, 175}, 1, dir)
		for x := 0; x < 260; x++ {
			if (dst.RGBAAt(x, 174).A > 127) != (x >= 100 && x < 160) || dst.RGBAAt(x, 175).A != 0 {
				t.Fatalf("foot slipped at x=%d facing %.0f", x, dir)
			}
		}
		if dst.RGBAAt(130+int(dir)*70, 70).A != 255 {
			t.Fatal("missing leading arm")
		}
	}
}
