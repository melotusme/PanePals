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
	load := func() uint8 {
		im := readProp(dir, "test", image.Pt(2, 2))
		if im == nil {
			return 0
		}
		return im.RGBAAt(1, 1).A
	}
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
	s := New(Slide, nil)
	for j := 0; j <= stairCount; j++ {
		p := celStep(j)
		for _, off := range []float64{-15, 0, 15} {
			if s.back.RGBAAt(int(p.x+off), int(p.y)).A < 250 {
				t.Fatalf("missing surface on stair %d", j)
			}
		}
	}
	for i := 0; i <= 100; i++ {
		p := celChute(float64(i) / 100)
		if s.back.RGBAAt(int(p.x), int(p.y)).A < 250 ||
			s.front.RGBAAt(int(p.x), int(p.y+12)).A < 200 {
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
	rail := s.front.RGBAAt(x, y)
	if rail.A != 255 || s.Frame(climbDuration/6+.03).RGBAAt(x, y) != rail {
		t.Fatal("missing foreground post")
	}
	if New(Slide, Cast{f, f}).Frame(4.97-2.62+2.38*.82).RGBAAt(x, y) != paint {
		t.Fatal("walker goes behind the post")
	}
}

func TestStageSceneryFollowsPackAndSwitchesAtomically(t *testing.T) {
	t.Setenv("PANEPALS_PROP_DIR", "")
	root := t.TempDir()
	base := filepath.Join(root, "Packs", "one")
	style := filepath.Join(root, "Styles", "felt", "two")
	for _, dir := range []string{style, base} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(dir, key string, v uint8) {
		t.Helper()
		size := propSizes[key].Mul(2)
		layer := image.NewRGBA(image.Rectangle{Max: size})
		draw.Draw(layer, layer.Rect, image.NewUniform(color.RGBA{v, 0, 0, 255}), image.Point{}, draw.Src)
		f, err := os.Create(filepath.Join(dir, "cel-prop-"+key+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, layer); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	write(base, "plane", 30)
	write(base, "wing", 60)
	write(style, "plane", 90)
	write(style, "train", 150)
	pair := testCast()
	before := New(PaperPlane, pair, base, style)
	write(style, "wing", 120)
	after := NewDuoExit(PaperPlane, StarTrain, pair, base, style)
	original := New(PaperPlane, pair, base)
	for _, tc := range []struct {
		s           *Stage
		plane, wing uint8
	}{{before, 30, 60}, {after, 90, 120}, {original, 30, 60}} {
		for k, want := range map[string]uint8{"plane": tc.plane, "wing": tc.wing} {
			if im := tc.s.props[k]; im == nil || im.RGBAAt(50, 50).R != want {
				t.Fatalf("%s: expected %d", k, want)
			}
		}
	}
	if after.props["train"] == nil || after.props["train"].RGBAAt(50, 50).R != 150 || before.props["train"] != nil {
		t.Fatal("mixed exit should load both actors' scenery only for that scene")
	}
}

func TestSlideWaitsUseDrawnPosesWithPlantedFeet(t *testing.T) {
	t.Setenv("PANEPALS_PROP_DIR", t.TempDir())
	pair := testCast()
	for i := range pair {
		for n := range 8 {
			im := image.NewRGBA(image.Rect(0, 0, 84, 200))
			paint := color.RGBA{uint8(40 + n*20), uint8(77 + i), 13, 255}
			draw.Draw(im, im.Rect, image.NewUniform(paint), image.Point{}, draw.Src)
			pair[i][celBase("idle")+n] = im
		}
	}
	check := func(s *Stage, who int, x, y int, start float64, watch bool) {
		t.Helper()
		type sample struct {
			delay float64
			pose  int
		}
		samples := []sample{{.08, 0}, {.3, 1}, {.51, 2}, {1.14, 3}}
		if watch {
			samples = []sample{{.32, 4}, {.73, 3}, {1.34, 6}, {1.5, 7}, {1.68, 6}}
		}
		for _, tc := range samples {
			tm := start + tc.delay
			if tm >= s.Duration()-.24 {
				t.Fatalf("pose %d lost in fade", tc.pose)
			}
			frame := s.Frame(tm)
			want := color.RGBA{uint8(40 + tc.pose*20), uint8(77 + who), 13, 255}
			if got := frame.RGBAAt(x, y-3); got != want || frame.RGBAAt(x, y+2) == want {
				t.Fatalf("rider %d at %.2f: foot %v want %v", who, tm, got, want)
			}
		}
	}
	check(New(Slide, pair[:1]), 0, exitX, 523, descentEnd+standUpEnd, false)
	for _, kind := range []int{Slide, Slide + alternateCut} {
		s := New(kind, pair)
		if kind == Slide {
			check(s, 1, 638, 528, 0, false)
		}
		check(s, 0, waitX, 545, descentEnd+standUpEnd+walkBack, true)
		check(s, 1, returnX, 540, s.slideInterval()+descentEnd+standUpEnd+turnTime, false)
	}
}
