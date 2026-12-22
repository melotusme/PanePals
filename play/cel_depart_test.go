package play

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestCelDepartureDrawings(t *testing.T) {
	for _, kind := range []int{Fly, Garden, Scoot} {
		var f Frames
		var colors [8]color.RGBA
		for i := range colors {
			colors[i] = color.RGBA{R: 83, G: uint8(10 + i), B: 237, A: 255}
			actor := image.NewRGBA(image.Rect(0, 0, 60, 100))
			draw.Draw(actor, actor.Rect, image.NewUniform(colors[i]), image.Point{}, draw.Src)
			f[celBase(sceneSheets[kind][0])+i] = actor
		}
		s := New(kind, Cast{f, f})
		var seen [8]bool
		// Run on the actual playback clock to catch cels hidden entirely
		// behind foliage, below the deck, or above the edge of the stage.
		for frame := 0; frame <= 54; frame++ {
			im := s.Frame(float64(frame) / FPS)
			for y := 0; y < H; y += 8 {
				for x := 0; x < W; x += 8 {
					c := im.RGBAAt(x, y)
					if c.R == 83 && c.B == 237 && c.A == 255 && c.G >= 10 && c.G < 18 {
						seen[c.G-10] = true
					}
				}
			}
		}
		for i, ok := range seen {
			if !ok {
				t.Fatalf("scene %d never exposes drawing %d", kind, i)
			}
		}
		last := s.Frame(s.Duration())
		for j := 3; j < len(last.Pix); j += 4 {
			if last.Pix[j] != 0 {
				t.Fatalf("scene %d did not fully exit at (%d,%d)", kind, (j/4)%W, (j/4)/W)
			}
		}
	}
}
func TestCelDepartureTiming(t *testing.T) {
	for _, h := range flightHolds {
		top := cloudCrest(flightTime(h.at), 1, true)
		if h.frame >= 5 && top.y < 269 {
			t.Fatalf("wave %d clipped at %.2fs", h.frame, h.at)
		}
	}
	for i := 0; i <= 2; i++ {
		at := float64(i) * 1.06
		for _, sample := range []struct {
			t    float64
			want int
		}{{.36, 3}, {.5, 4}, {.71, 5}, {.9, 6}, {1.02, 7}} {
			phase, _ := stroke(at + sample.t)
			if i == 2 {
				if scooterCels[phase] != 7 {
					t.Fatal("another push while coasting")
				}
			} else if scooterCels[phase] != sample.want {
				t.Fatalf("unexpected scooter phase at %.2fs", at+sample.t)
			}
		}
	}
}
