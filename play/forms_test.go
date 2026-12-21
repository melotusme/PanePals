package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func TestFormAnchors(t *testing.T) {
	// Two differently centred drawings, with the same head and shoes.
	for _, offset := range []int{-22, 19} {
		src := image.NewRGBA(image.Rect(0, 0, 384, 416))
		mark := image.NewUniform(color.RGBA{120, 100, 90, 255})
		draw.Draw(src, image.Rect(145+offset, 54, 239+offset, 153), mark, image.Point{}, draw.Src)
		for _, x := range []int{112 + offset, 272 + offset} {
			draw.Draw(src, image.Rect(x-15, 354, x+15, 391), mark, image.Point{}, draw.Src)
		}
		ref := measureForm(src)
		for _, base := range []int{HorseStance, CloudHands, FormA} {
			stance := stanceAt(1.5, base, 0)
			out := measureForm(alignForm(src, ref, stance, false))
			if out.bottom != 388 || math.Abs(float64(out.head)-192) > 1 ||
				math.Abs(float64(out.back)-192-stance.back.x) > 1 || math.Abs(float64(out.front)-192-stance.front.x) > 1 {
				t.Fatal(base, out, stance)
			}
		}
	}
}

func TestFormSupport(t *testing.T) {
	for _, base := range []int{CloudHands, FormA} {
		for n := 0; n <= taiSeconds*FPS; n++ {
			u := taiClock(float64(n) / FPS)
			s := stanceAt(u, base, 0)
			if math.Abs(max(s.front.y, s.back.y)) > 1e-6 || s.front.x-s.back.x < 40 {
				t.Fatal("lost ground", u, s)
			}
			if u >= 1.5 && u <= 9 && (s.front.x != 74 || s.back.x != -74) {
				t.Fatal("drifting guard", u, s)
			}
		}
	}
	for t0 := 1.8; t0 <= 2.7; t0 += 1. / FPS {
		s := stanceAt(t0, HorseStance, 0)
		if s.back.x != -99 || math.Abs(s.back.y) > 1e-6 {
			t.Fatal("rear foot moves on knee lift", t0, s)
		}
	}
}
