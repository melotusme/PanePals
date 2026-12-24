package play

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestCelStripIsAtomicAndSceneLocal(t *testing.T) {
	dir := t.TempDir()
	sheet := image.NewRGBA(image.Rect(0, 0, 384, 192))
	write := func(name string) {
		f, err := os.Create(filepath.Join(dir, "cel-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, sheet); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for n := 0; n < 8; n++ {
		if n == 7 {
			write("windup")
		}
		p := image.Pt(96*(n%4), 96*(n/4))
		draw.Draw(sheet, image.Rect(12, 7, 62, 87).Add(p), image.NewUniform(color.RGBA{uint8(n + 80), 40, 10, 255}), image.Point{}, draw.Src)
		sheet.SetRGBA(p.X, p.Y, color.RGBA{A: 12})
	}
	write("catch")
	write("swing")
	write("stride")
	write("steps")
	write("idle")
	var rider Frames
	rider.loadExtras(dir, Slide)
	for _, key := range []string{"steps", "stride", "idle"} {
		if rider[celBase(key)+7] == nil || rider[celBase("swing")] != nil {
			t.Fatalf("slide did not load %s independently", key)
		}
	}
	var f Frames
	f.loadExtras(dir, Bag)
	for n := range 8 {
		if f[celBase("idle")+n] != nil || f[celBase("windup")+n] != nil || f[celBase("swing")+n] != nil || f[celBase("steps")+n] != nil || f[celBase("stride")+n] != nil {
			t.Fatal("loaded partial or unrelated sheet")
		}
		art := f[celBase("catch")+n].(*image.RGBA)
		if art.Rect != image.Rect(0, 0, 200, 320) || art.RGBAAt(99, 159).R != uint8(n+80) {
			t.Fatal("crop, scale or drawing order", n, art.Rect)
		}
	}
}

func TestEveryStageUsesWholeDrawings(t *testing.T) {
	seen := map[string]bool{"steps": true, "stride": true, "idle": true} // optional sequences
	cast := testCast()
	for k, keys := range sceneSheets {
		if len(keys) == 0 {
			t.Fatal("missing scene", k)
		}
		for _, key := range keys {
			if _, ok := basicCels[key]; !ok {
				t.Fatal("missing basic pack mapping", key)
			}
			seen[key] = true
		}
		s := New(k, cast)
		if !s.hasCels() || len(s.costumes)+len(s.formArt)+len(s.sandBodies) != 0 {
			t.Fatal("expected intact fallback", k)
		}
		for i := range cast {
			for n, slot := range cast[i] {
				if n < 24 && slot != s.Cast[i][n] || n >= firstCel && slot != nil {
					t.Fatal("mutated shared pack", k, i, n)
				}
			}
		}
	}
	if len(seen) != len(celKeys) {
		t.Fatal("unused or duplicated sheets")
	}
}

func TestWholePoseContacts(t *testing.T) {
	// A shoe below a hand, separated by transparent pixels.
	im := image.NewRGBA(image.Rect(0, 0, 190, 290))
	draw.Draw(im, image.Rect(145, 157, 190, 207), image.White, image.Point{}, draw.Src)
	draw.Draw(im, image.Rect(150, 70, 190, 120), image.White, image.Point{}, draw.Src)
	if toeTop(im) != 133 {
		t.Fatal("tap missed upper surface of shoe")
	}
	for n := 1; n <= 2; n++ {
		cast := testCast()[:n]
		for _, width := range []int{W, 2 * W, 6 * H} {
			s := New(Bag, cast)
			s.width = width
			palm := func(i int, t float64, _ bool) (point, float64) {
				pose := s.bagCel(i, t)
				return pose.mark, pose.angle
			}
			for j := 0; j < 4; j++ {
				start := float64(j) * tossPeriod
				if s.bagCel(j%n, start+.46).mark != s.bagCel(j%n, start+.6).mark {
					t.Fatal("no pause during windup")
				}
				for _, at := range []float64{release, catchTime} {
					a, _ := trajectory(start+at-.00001, n == 1, palm)
					b, _ := trajectory(start+at+.00001, n == 1, palm)
					if math.Hypot(a.x-b.x, a.y-b.y) > .1 {
						t.Fatal("bag popped off palm", n, width, j, at, a, b)
					}
				}
			}
			for _, kind := range []int{Football, Jianzi, Badminton} {
				stage := New(kind, cast)
				stage.width = width
				for j := 0; j < 6; j++ {
					i := j % n
					at := float64(j) * period(kind)
					a := stage.strikeCel(i, at)
					if a.mark.x <= 0 || a.mark.x >= float64(width) || a.mark.y >= ground || a.mark.y < 60 || a.art != stage.strikeCel(i, at-.015).art || a.art != stage.strikeCel(i, at+.015).art {
						t.Fatal("strike missing or clipped", kind, i, width, a.mark)
					}
				}
			}
		}
	}
}
