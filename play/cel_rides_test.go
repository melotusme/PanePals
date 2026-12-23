package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func TestCelRideTiming(t *testing.T) {
	for _, d := range []float64{-1, 1} {
		for i := 0; i < 8; i++ {
			u := float64(i) * pi / 4
			if n := swingDrawingAt(-d*math.Cos(u), d, d*math.Sin(u)); n != i {
				t.Fatalf("swing exposure %d, want %d", n, i)
			}
		}
	}
	for i, turn := range []float64{-.7, -.45, -.27, -.12, 0, .14, .28, .49} {
		if n := pushCelAt(turn); n != i {
			t.Fatalf("push exposure %d, want %d", n, i)
		}
	}
	last := celStep(0)
	var seen [8]bool
	for frame := 0; frame <= int(math.Ceil(climbDuration*FPS)); frame++ {
		n, sole := stairCel(float64(frame) / FPS)
		seen[n] = true
		if sole.x < last.x || sole.x-last.x > stairRun || sole.y > last.y {
			t.Fatalf("missed stair at %d: %v -> %v", frame, last, sole)
		}
		last = sole
	}
	if last != celStep(stairCount) {
		t.Fatal("missed landing", last)
	}
	for i, v := range seen {
		if !v {
			t.Fatal("missing climbing cel", i)
		}
	}
}

func TestCelBounceContact(t *testing.T) {
	var seen [8]bool
	for frame := 0; frame < 195; frame++ {
		n, air, sag := bounceDrawing(float64(frame) / FPS)
		seen[n] = true
		if air < 0 || air > 168 || sag < 0 || sag > 1 || air*sag > 0 || (air > 0) != (n >= 3 && n <= 6) {
			t.Fatalf("invalid trampoline contact at %d: %d %.2f %.2f", frame, n, air, sag)
		}
	}
	for i, v := range seen {
		if !v {
			t.Fatal("missing trampoline cel", i)
		}
	}
}

func TestRideCelsStayIntact(t *testing.T) {
	// Only a single, flat colour per source. The renderer must preserve
	// the source pixels across changes of equipment, pose and direction.
	for _, kind := range []int{Swing, Slide, Bounce, Hang, SwingStand} {
		paints := [2]color.RGBA{{16, 111, 233, 255}, {183, 18, 90, 255}}
		cast := make(Cast, 2)
		for i, paint := range paints {
			actor := image.NewRGBA(image.Rect(0, 0, 65, 100))
			draw.Draw(actor, actor.Rect, image.NewUniform(paint), image.Point{}, draw.Src)
			for _, key := range sceneSheets[kind] {
				for n := 0; n < 8; n++ {
					cast[i][celBase(key)+n] = actor
				}
			}
		}
		for players := 1; players <= 2; players++ {
			s := New(kind, cast[:players])
			for _, u := range []float64{.07, .26, .52, .75, .94} {
				im := s.Frame(s.Duration() * u)
				var count [2]int
				for y := 0; y < H; y += 5 {
					for x := 0; x < W; x += 5 {
						for i, paint := range paints {
							if im.RGBAAt(x, y) == paint {
								count[i]++
							}
						}
					}
				}
				for i := range s.Cast {
					if count[i] < 300 {
						t.Fatalf("missing actor %d in scene %d at %.2f", i, kind, u)
					}
					if s.cel(i, sceneSheets[kind][0], 0).RGBAAt(0, 0) != paints[i] {
						t.Fatal("source cel mutated")
					}
				}
			}
		}
	}
}
