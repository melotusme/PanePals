package play

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

func TestDisplayDropAndCrop(t *testing.T) {
	work := image.Rect(-1720, -300, -120, 620)
	for side, at := range []image.Point{{-1730, 150}, {-110, 150}, {-920, -320}, {-920, 649}} {
		body := image.Rect(-60, -75, 60, 75).Add(at)
		for k := StarLeft; k <= StarBottom; k++ {
			p := Placement{k, k - StarLeft, true}
			f, d := p.ScreenDrop(work, body, at, 24)
			if (side == p.Side) == math.IsInf(d, 1) {
				t.Fatal("wrong edge", at, k, d)
			}
			if side != p.Side {
				continue
			}
			rect := p.Frame(work, work, 150, f)
			if rect.Empty() || !rect.In(work) || ![]bool{rect.Min.X == work.Min.X, rect.Max.X == work.Max.X, rect.Min.Y == work.Min.Y, rect.Max.Y == work.Max.Y}[side] {
				t.Fatal(rect)
			}
		}
	}
	for _, k := range []int{InsideLeft, PeekRight, StarLeft, 127} {
		if CropX(k) != 0 {
			t.Fatal(k)
		}
	}
	for _, k := range []int{InsideRight, PeekLeft, StarRight, 128} {
		if CropX(k) != W/2 {
			t.Fatal(k)
		}
	}
}

func TestStarExposure(t *testing.T) {
	for _, strip := range [][]rimDrawing{sideStrip, cloudStrip, leapStrip} {
		for i, d := range strip {
			if d.cell < 0 || d.cell >= 8 || d.tick >= 120 || i > 0 && strip[i-1].tick >= d.tick || exposed(strip, d.tick) != d {
				t.Fatal(d)
			}
		}
	}
	for k := StarLeft; k <= StarBottom; k++ {
		for _, code := range []int{k, k + alternateCut} {
			s := New(code, testCast())
			if s.Code() != code || s.Duration() != 4 || !ValidScene(code) {
				t.Fatal(code)
			}
			for _, n := range []int{0, 16, 43, 49, 63, 81, 104, 119} {
				im := s.Frame(float64(n) / FPS)
				if k <= StarRight {
					// The entire actor and all accents must be in the displayed half.
					hidden := W/2 - CropX(code)
					for y := 0; y < H; y++ {
						for x := hidden; x < hidden+W/2; x++ {
							if im.Pix[im.PixOffset(x, y)+3] > 0 {
								t.Fatalf("cropped %d frame %d at %d,%d", code, n, x, y)
							}
						}
					}
				}
			}
		}
	}
}

func TestTapDirectionsAndFallback(t *testing.T) {
	f := testCast()[0]
	seen := map[int]bool{}
	for _, q := range []struct {
		x, y float64
		pair [2]int
	}{
		{0, 0, [2]int{7, 3}}, {0, .3, [2]int{0, 1}}, {.3, .3, [2]int{1, 2}}, {.3, 0, [2]int{2, 3}}, {.3, -.3, [2]int{4, 5}}, {0, -.3, [2]int{5, 6}},
	} {
		for n, k := range q.pair {
			if TapChoice(q.x, q.y, n) != k || TapChoice(-q.x, q.y, n) != k {
				t.Fatal(q, n)
			}
			seen[k] = true
			strip := f.Tap(t.TempDir(), k)
			if len(strip) != 26 || strip[0] == nil || strip[25] == nil {
				t.Fatal(k)
			}
		}
	}
	if len(seen) != 8 {
		t.Fatal(seen)
	}
}

func TestSubjectHighlight(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 4, 4))
	im.SetRGBA(1, 1, color.RGBA{32, 48, 96, 128})
	Highlight(im, 255)
	if im.RGBAAt(1, 1) != (color.RGBA{128, 128, 128, 128}) || im.RGBAAt(0, 1) != (color.RGBA{}) {
		t.Fatal("alpha changed")
	}
	for _, kind := range []int{Swing, PushHang, PushStand, StarLeft, StarTop, StarBottom, Bag, Forehead} {
		s := New(kind, testCast())
		at := 1.1
		normal := s.WindowFrame(at, true, false, W)
		lit := s.LitFrame(at, true, false, W, JoinLight(1))
		if bytes.Equal(normal.Pix, lit.Pix) || !bytes.Equal(normal.Pix, s.WindowFrame(at, true, false, W).Pix) {
			t.Fatal("missing or persistent light", kind)
		}
		for j := 3; j < len(lit.Pix); j += 4 {
			if lit.Pix[j] != normal.Pix[j] {
				t.Fatal("alpha", kind)
			}
		}
		if kind == Swing && normal.RGBAAt(422, 59) != lit.RGBAAt(422, 59) {
			t.Fatal("flashing swing frame")
		}
	}
	if JoinLight(6) != 0 || JoinLight(120) != 0 {
		t.Fatal("looping light")
	}
}

func TestPushRolesAndHandoff(t *testing.T) {
	for _, k := range []int{Swing, PushHang, PushStand} {
		cast := testCast()
		for i := range 2 {
			s := New(k, cast)
			s.JoinSwing(k, .74)
			next := New(k, Cast{cast[1], cast[0]})
			next.JoinSwing(k, s.SwingTime(.33))
			if math.Abs(next.SwingTime(.05)-1.12) > .00001 {
				t.Fatal("lost phase", k)
			}
			at := s.Duration() / 6
			im := s.Frame(at)
			// The upright used to extend 41 pixels above the rear of the seat.
			for x := 174; x <= 187; x++ {
				for y := 378; y < 401; y++ {
					p := im.RGBAAt(x, y)
					if p.R == 244 && p.G == 113 && p.B == 87 {
						t.Fatal("red handle", k, i)
					}
				}
			}
			cast[0], cast[1] = cast[1], cast[0]
		}
	}
}
