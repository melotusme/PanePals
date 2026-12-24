package play

import (
	"bytes"
	"image"
	"math"
	"testing"
)

func TestInteriorAndExterior(t *testing.T) {
	work := image.Rect(-1920, 0, 0, 1080)
	host := image.Rect(-1550, 250, -590, 790)
	for _, inside := range []bool{false, true} {
		for side, k := range []int{PeekLeft, PeekRight, Hang, Treasure} {
			p := Placement{k, side, inside}
			for _, fraction := range []float64{0, .5, 1} {
				b := p.Frame(host, work, 172, fraction)
				if b.Empty() || !b.In(work) || b.In(host) != inside || !inside && b.Overlaps(host) {
					t.Fatal(p, b)
				}
				if inside == p.Frame(work, work, 172, fraction).Empty() {
					t.Fatal("fullscreen", p)
				}
				_, d := p.Drop(host, b, b.Min.Add(b.Size().Div(2)))
				if d != 0 {
					t.Fatal("wrong contact", p, d)
				}
			}
		}
	}
	for _, host := range []image.Rectangle{work, host, image.Rect(-1920, 0, -960, 1080)} {
		b := (Placement{Bag, Bottom, true}).Frame(host, work, 172, .5)
		if b.Dx() != host.Dx() || !b.In(host) || b.Max.Y != host.Max.Y {
			t.Fatal("court", b)
		}
	}
}
func TestSnapImpact(t *testing.T) {
	for _, kind := range []int{PeekLeft, InsideRight, Hammock, Hang, Treasure} {
		s := New(kind, testCast()[:1])
		start := s.WindowFrame(0, true, true, W)
		if !bytes.Equal(start.Pix, s.WindowFrame(.08, true, true, W).Pix) {
			t.Fatal("missing freeze", kind)
		}
		later := s.WindowFrame(s.Duration(), true, true, W)
		if bytes.Equal(start.Pix, later.Pix) {
			t.Fatal("repeated impact", kind)
		}
		for i := 3; i < len(start.Pix); i += 4 {
			if start.Pix[i] == 0 && start.Pix[i-1] != 0 {
				t.Fatal("opaque background")
			}
		}
	}
}
func TestWindowSportResize(t *testing.T) {
	for _, k := range []int{Bag, Badminton, Jianzi, Football} {
		s := New(k, testCast())
		original := s.Duration()
		for _, w := range []int{6 * H, W, 2 * W} {
			im := s.WindowFrame(.42, false, false, w)
			if im.Rect.Dx() != w || im.Rect.Dy() != H {
				t.Fatal(k, w)
			}
			if k == Bag && s.Duration() <= original {
				t.Fatal("no flight extension")
			}
		}
	}
}
func TestSlowForm(t *testing.T) {
	prev := 0.
	for i := 0; i <= taiSeconds*FPS; i++ {
		v := taiClock(float64(i) / FPS)
		if v < prev || v-prev > .03 {
			t.Fatal("uneven clock", i, v)
		}
		prev = v
	}
	if math.Abs(prev-10.8) > 1e-6 || New(Baji, testCast()).Duration() != 6.4 {
		t.Fatal("ending")
	}
}

func TestInteractionResolution(t *testing.T) {
	for _, pet := range []int{94, 124, 172, 182, 320, 448, 1024} {
		for _, kind := range []int{HighFive, Forehead, HighFive + alternateCut} {
			h := StageHeight(kind, pet, true)
			if h > 384 || h*418*416 > pet*363*576 {
				t.Fatal("enlarged greeting", pet, h)
			}
			if pet < 320 && h*100 < pet*116 {
				t.Fatal("undersized greeting", pet, h)
			}
		}
		if StageHeight(Bag, pet, true) > 304 || StageHeight(Bag, pet, false) > H {
			t.Fatal(pet)
		}
		work := image.Rect(-5120, 0, 0, 1440)
		r := (Placement{Bag, Bottom, true}).FrameLimited(work, work, pet, .5, 304)
		if r.Empty() || r.Dy() > 304 || r.Dx() > 6*r.Dy() || r.Min.X+r.Max.X != -5120 {
			t.Fatal("wide court", r)
		}
	}
}
