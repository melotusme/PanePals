package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/fogleman/gg"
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

// A distinctive patch in the neutral face must survive every pose. The old
// sheets have a different colour everywhere, including over their faces.
func TestMartialPortrait(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 384, 416))
	draw.Draw(base, base.Rect, image.NewUniform(color.RGBA{B: 255, A: 255}), image.Point{}, draw.Src)
	head := image.NewRGBA(base.Rect)
	mark := image.Rect(134, 64, 196, 195)
	draw.Draw(head, mark, image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	for _, narrow := range []bool{false, true} {
		arms := image.NewRGBA(base.Rect)
		copy(arms.Pix, base.Pix)
		arms.SetRGBA(191, 366, color.RGBA{})
		if narrow {
			arms.SetRGBA(125, 378, color.RGBA{})
		}
		frames := Frames{0: head, 1: head, 9: base, 16: arms, FormA + 4: base, HorseStance: base}
		r := buildFormArt(Cast{frames})[0]
		if r.head.art == nil {
			t.Fatal("standard atlas rejected")
		}
		for _, hard := range []bool{false, true} {
			score := softScore
			if hard {
				score = hardScore
			}
			for _, k := range score {
				g := gg.NewContext(430, 420)
				g.Translate(215, 400)
				if narrow {
					g.Scale(-1, 1)
				}
				r.paint(g, k.at, hard, narrow)
				im := g.Image().(*image.RGBA)
				sum := 0
				for j := 0; j < len(im.Pix); j += 4 {
					sum += int(im.Pix[j])
				}
				// This left-side facial marker must also remain on the left
				// when painting in the mirrored player slot.
				if k.at == 0 && im.RGBAAt(193, 97).R < 240 {
					t.Fatal("portrait mirrored with body")
				}
				area := float64(sum) / 255
				expected := float64(mark.Dx()*mark.Dy()) * .69 * .69
				if math.Abs(area-expected) > .01*expected {
					t.Fatalf("portrait clipped or deformed at %.2f, area %.1f, expected %.1f", k.at, area, expected)
				}
			}
		}
	}
}

func TestMartialArmLimits(t *testing.T) {
	for _, score := range [][]formBeat{softScore, hardScore} {
		for i := 1; i < len(score); i++ {
			if score[i].at <= score[i-1].at {
				t.Fatal("unordered poses")
			}
		}
		for t0 := 0.; t0 < score[len(score)-1].at; t0 += 1. / 120 {
			k := formAt(score, t0)
			for _, a := range []formArm{k.left, k.right} {
				if math.Abs(a.fore-a.upper) > 135 || math.Abs(a.hand-a.fore) > 50 {
					t.Fatalf("excessive elbow or wrist flexion at %.3f: %+v", t0, a)
				}
			}
		}
	}
}
