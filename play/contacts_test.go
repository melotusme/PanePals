package play

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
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
	var strip bytes.Buffer
	if err := WriteJump(&strip, testCast()[0]); err != nil || strip.Len() != 0 {
		t.Fatal("mascot must keep supplied art")
	}
	f := image.NewRGBA(image.Rect(0, 0, 384, 416))
	draw.Draw(f, image.Rect(72, 20, 320, 398), image.NewUniform(color.RGBA{100, 210, 90, 255}), image.Point{}, draw.Src)
	f.SetRGBA(191, 366, color.RGBA{})
	if err := WriteJump(&strip, Frames{0: f, 9: f, 16: f}); err != nil {
		t.Fatal(err)
	}
	const size = 288 * 312 * 4
	if strip.Len() != 17*size {
		t.Fatal("incomplete jump strip")
	}
	for n := 1; n < 17; n++ {
		if bytes.Equal(strip.Bytes()[(n-1)*size:n*size], strip.Bytes()[n*size:(n+1)*size]) {
			t.Fatal("stalled jump at", n)
		}
	}
}
