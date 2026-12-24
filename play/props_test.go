package play

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func requireProps(t *testing.T) {
	t.Helper()
	if os.Getenv("PANEPALS_PROP_DIR") == "" {
		t.Skip("Set PANEPALS_PROP_DIR to run local artwork integration checks")
	}
}

func TestLocalLayer(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PANEPALS_PROP_DIR", dir)
	load := func() uint8 { return propLayer("test", 4, 4)().RGBAAt(1, 1).A }
	if load() != 0 {
		t.Fatal("missing layer")
	}
	file := filepath.Join(dir, "cel-prop-test.png")
	if err := os.WriteFile(file, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if load() != 0 {
		t.Fatal("corrupt layer")
	}
	for _, n := range []int{6, 4} {
		f, err := os.Create(file)
		if err != nil {
			t.Fatal(err)
		}
		mask := image.NewRGBA(image.Rect(0, 0, n, n))
		draw.Draw(mask, mask.Rect, image.White, image.Point{}, draw.Src)
		if err := png.Encode(f, mask); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if (load() == 255) != (n == 4) {
			t.Fatal("wrong dimensions accepted or valid mask rejected")
		}
	}
}

// Probe the actual whole-cel playback path. The two soles in this drawing
// are deliberately six pixels apart vertically, as in a three-quarter view.
func TestCloudUnderBothShoes(t *testing.T) {
	requireProps(t)
	shoe := image.NewRGBA(image.Rect(0, 0, 130, 280))
	red := color.RGBA{255, 0, 0, 255}
	for _, r := range []image.Rectangle{image.Rect(0, 247, 40, 280), image.Rect(90, 241, 130, 274)} {
		draw.Draw(shoe, r, image.NewUniform(red), image.Point{}, draw.Src)
	}
	for _, kind := range []int{StarTop, StarTop + alternateCut, Fly} {
		var f Frames
		for _, key := range sceneSheets[BaseScene(kind)] {
			for n := range 8 {
				f[celBase(key)+n] = shoe
			}
		}
		s := New(kind, Cast{f, f})
		for _, tick := range []int{0, 11, 23, 35, 43, 64, 75, 90, 116} {
			if kind == Fly && tick > 43 {
				continue
			}
			im := s.Frame(float64(tick) / FPS)
			// Scan in each half for two independent red runs. At each
			// centre, an intact support must extend under the bottom pixel.
			for i := range 2 {
				count := 0
				start := -1
				for x := i * W / 2; x < (i+1)*W/2; x++ {
					y := H - 1
					for y >= 0 && im.RGBAAt(x, y) != red {
						y--
					}
					if y < 0 {
						if start >= 0 && x-start > 16 {
							count++
						}
						start = -1
						continue
					}
					if start < 0 {
						start = x
					}
					for dy := 1; dy <= 14; dy++ {
						if im.RGBAAt(x, y+dy).A != 255 {
							t.Fatalf("scene %d tick %d: gap below shoe at %d,%d", kind, tick, x, y+dy)
						}
					}
				}
				if count != 2 {
					t.Fatalf("scene %d tick %d rider %d: %d shoes", kind, tick, i, count)
				}
			}
		}
	}
}

func TestStairExposureAndRunout(t *testing.T) {
	last := 0
	seen := map[[2]int]bool{}
	for tick := 0; float64(tick)/FPS < climbDuration; tick++ {
		a := stairExposure(float64(tick) / FPS)
		if a.tread < last || a.tread > last+1 || a.tread > stairCount {
			t.Fatal(tick, a)
		}
		last = a.tread
		seen[[2]int{celBase(a.key), a.cell}] = true
	}
	if last != 6 || len(seen) != 16 {
		t.Fatalf("ended on %d with %d poses", last, len(seen))
	}
	requireProps(t)
	for j := 0; j <= stairCount; j++ {
		p := celStep(j)
		for _, off := range []float64{-15, 0, 15} {
			if trackLayer().RGBAAt(int(p.x+off), int(p.y)).A < 250 {
				t.Fatalf("missing surface on stair %d", j)
			}
		}
	}
	for i := 0; i <= 100; i++ {
		p := celChute(float64(i) / 100)
		if trackLayer().RGBAAt(int(p.x), int(p.y)).A < 250 ||
			railLayer().RGBAAt(int(p.x), int(p.y+12)).A < 200 {
			t.Fatalf("missing bed or near wall at %v", p)
		}
	}
	end := celChute(1)
	if slideExit(0) != end || slideExit(runoutTime) != (point{723, end.y}) || slideExit(.42) != (point{exitX, 523}) {
		t.Fatal("runout missed the lip or ground")
	}
}

func TestSlideForegroundAndOptionalDrawings(t *testing.T) {
	requireProps(t)
	// The near post at the first step must interrupt a solid test figure.
	// The foreground walk must remain visible as it crosses the same post.
	actor := image.NewRGBA(image.Rect(0, 0, 100, 200))
	paint := color.RGBA{244, 5, 185, 255}
	draw.Draw(actor, actor.Rect, image.NewUniform(paint), image.Point{}, draw.Src)
	var f Frames
	for _, key := range append([]string{"steps", "stride"}, sceneSheets[Slide]...) {
		for n := range 8 {
			f[celBase(key)+n] = actor
		}
	}
	s := New(Slide, Cast{f})
	x, y := 122, 447
	rail := railLayer().RGBAAt(x, y)
	if rail.A != 255 || s.Frame(climbDuration/6+.03).RGBAAt(x, y) != rail {
		t.Fatal("missing foreground post")
	}
	if New(Slide, Cast{f, f}).Frame(4.97-2.62+2.38*.82).RGBAAt(x, y) != paint {
		t.Fatal("walker goes behind the post")
	}
}
