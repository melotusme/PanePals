package play

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPassClearsShoe(t *testing.T) {
	for n := 1; n <= 2; n++ {
		s := New(Football, testCast()[:n])
		span := period(Football)
		for i := range s.Cast {
			at := span * float64(i)
			_, start := s.shot(i, at)
			_, end := s.shot((i+1)%n, at+span)
			x, d := s.origin(i)
			for j := 1; j <= int(.3*FPS*4); j++ {
				elapsed := float64(j) / (4 * FPS)
				u := elapsed / span
				ball := start.to(end, passFraction(Football, u))
				if n == 1 {
					ball.x += 152 * math.Sin(pi*u)
				}
				a, _ := s.shot(i, at+elapsed)
				toe := a.world(a.front.add(point{35, 5}.turn(a.frontAngle)), x, d)
				// Even the horizontal gap must clear the 33px ball radius.
				if d*(ball.x-toe.x) < 33 {
					t.Fatalf("shoe overtakes pass at %.3f, x gap %.2f", elapsed, d*(ball.x-toe.x))
				}
			}
		}
	}
}

func TestSillReach(t *testing.T) {
	for _, inside := range []bool{false, true} {
		hold := watchButterfly(3.2, inside).hand
		for j := 0; j <= 8*FPS; j++ {
			at := float64(j) / FPS
			p := watchButterfly(at, inside)
			a, b := p.shoulders()
			for _, chain := range [][3]point{{a, p.nearElbow, p.hand}, {b, p.farElbow, p.free}} {
				first, last := chain[1].sub(chain[0]), chain[2].sub(chain[1])
				if first.length() < 47 || first.length() > 51 || last.length() < 49 || last.length() > 54 || first.x*last.y-first.y*last.x >= 0 {
					t.Fatalf("elbow folded backwards or stretched at %.3f: %v", at, chain)
				}
			}
			if at >= 3.1 && at <= 3.68 && (p.hand != hold || p.insect.sub(p.free).length() > 36 || p.insect.y >= p.free.y) {
				t.Fatalf("lost grip or butterfly at %.3f: %v", at, p)
			}
		}
		if watchButterfly(0, inside).insect.sub(watchButterfly(8, inside).insect).length() > .001 {
			t.Fatal("flight loop")
		}
	}
}

func TestSillPortrait(t *testing.T) {
	// An asymmetric gaze in an opaque silhouette. The blue eye should stay
	// visible and on the correct side of the head, even during the wave.
	for _, kind := range []int{PeekLeft, PeekRight, InsideLeft, InsideRight} {
		var f Frames
		for n := 0; n < 8; n++ {
			art := image.NewRGBA(image.Rect(0, 0, 180, 280))
			draw.Draw(art, art.Rect, image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
			draw.Draw(art, image.Rect(136, 50, 156, 67), image.NewUniform(color.RGBA{0, 0, 255, 255}), image.Point{}, draw.Src)
			f[celBase(sceneSheets[kind][0])+n] = art
		}
		s := New(kind, Cast{f})
		for _, at := range []float64{.90, 1.01, 3.25, 6.3, 6.95} {
			im := s.Frame(at)
			left, right, eyes, center := W, 0, 0, 0
			for y := 110; y < 440; y++ {
				for x := 0; x < W; x++ {
					px := im.RGBAAt(x, y)
					if px.R == 255 && px.G == 0 && px.B == 0 {
						left = min(left, x)
						right = max(right, x)
					}
					if px.B == 255 && px.G == 0 && px.R == 0 {
						eyes++
						center += x
					}
				}
			}
			if eyes < 600 || left >= right || (2*center > eyes*(left+right)) != (kind == PeekLeft || kind == InsideLeft) || (left < W/2) != (kind == PeekRight || kind == InsideLeft) {
				t.Fatalf("lost gaze at %.2f on rim %d, bounds [%d,%d], eye pixels %d", at, kind, left, right, eyes)
			}
		}
	}
}

func TestJumpStrip(t *testing.T) {
	dir := t.TempDir()
	if LoadDailyJump(dir) != nil {
		t.Fatal("unexpected frames for a basic pack")
	}
	height := 312
	write := func(page int, missing bool) {
		im := image.NewRGBA(image.Rect(0, 0, 1152, height*2))
		for n := range 8 {
			if missing && n == 6 {
				continue
			}
			r := image.Rect(50, 78, 201, 296).Add(image.Pt(n%4*288, n/4*height))
			draw.Draw(im, r, image.NewUniform(color.RGBA{uint8(page*8 + n), 4, 8, 255}), image.Point{}, draw.Src)
		}
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("hop-%d.png", page)))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, im); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for n := range 7 {
		write(n, false)
	}
	if LoadDailyJump(dir) != nil {
		t.Fatal("accepted partial jump")
	}
	write(7, true)
	if LoadDailyJump(dir) != nil {
		t.Fatal("accepted an empty drawing")
	}
	write(7, false)
	poses := LoadDailyJump(dir)
	if len(poses) != 64 {
		t.Fatal(len(poses))
	}
	for n, im := range poses {
		if im.Rect != image.Rect(0, 0, 288, 312) || im.RGBAAt(50, 295).R != uint8(n) || im.RGBAAt(50, 295).A != 255 || im.RGBAAt(50, 296).A != 0 {
			t.Fatal("changed registration or order", n)
		}
	}
	height = 468
	write(0, false)
	if LoadDailyJump(dir) != nil {
		t.Fatal("accepted mismatched sheets")
	}
	for page := 1; page < 8; page++ {
		write(page, false)
	}
	tall := LoadDailyJump(dir)
	if len(tall) != 64 || tall[63].Rect.Dy() != 468 || tall[63].RGBAAt(50, 295).R != 63 {
		t.Fatal("tall strips")
	}
}
