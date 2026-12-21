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

func TestOptionalSheets(t *testing.T) {
	root := t.TempDir()
	im := image.NewRGBA(image.Rect(0, 0, 512, 384))
	for k := 0; k < 12; k++ {
		x, y := 128*(k%4), 128*(k/4)
		draw.Draw(im, image.Rect(x+5, y+10, x+119, y+122), image.NewUniform(color.RGBA{byte(80 + k), 0, 0, 255}), image.Point{}, draw.Src)
	}
	save := func(name string, src image.Image) {
		f, err := os.Create(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, src); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	save("slide.png", image.NewRGBA(image.Rect(0, 0, 512, 385)))
	save("play.png", im)
	save("baji.png", im)
	if err := os.WriteFile(filepath.Join(root, "scoot.png"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	var set Frames
	set.loadExtras(root, Baji)
	if set[Scoop] != nil {
		t.Fatal("loaded unrelated sheet")
	}
	set.LoadExtras(root)
	for _, base := range []int{Climb, PushOff, CloudHands} {
		if set[base] != nil {
			t.Fatal("did not fall back", base)
		}
	}
	for _, base := range []int{Scoop, HorseStance} {
		for k := 0; k < 12; k++ {
			pose := set[base+k]
			if pose == nil {
				t.Fatal("missing cell", base, k)
			}
			r, _, _, a := pose.At(192, 210).RGBA()
			if r>>8 != uint32(80+k) || a != 65535 {
				t.Fatal("cell order", base, k)
			}
		}
	}
}
func TestScooterCycleAndPins(t *testing.T) {
	prev := 0.
	seen := [12]bool{}
	for i := 0; i < 352; i++ {
		n, x := stroke(float64(i) * .01)
		seen[n] = true
		if x < prev || x-prev > 3.83 {
			t.Fatal("wheel slipped", i, x, prev)
		}
		prev = x
	}
	for i, ok := range seen {
		if !ok {
			t.Fatal("skipped recovery", i)
		}
	}
	for _, dir := range []float64{1, -1} {
		for _, sole := range stance {
			p := pinned(339, 401, 314, dir, .27, sole.x, sole.y)
			if q := p.mark(sole.x, sole.y); math.Hypot(q.x-339, q.y-401) > 1e-6 {
				t.Fatal(q)
			}
		}
	}
}
func TestFormsAndMixedPacks(t *testing.T) {
	c := testCast()
	for j := 24; j < len(c[0]); j++ {
		c[0][j] = c[0][0]
	}
	for _, hard := range []bool{true, false} {
		seen := [12]bool{}
		k := Taiji
		if hard {
			k = Baji
		}
		s := New(k, c)
		for t0 := 0.; t0 < s.Duration(); t0 += 1. / FPS {
			id, _, _, pulse, _, _ := practice(t0, hard)
			if !hard && pulse != 0 {
				t.Fatal("force applied to slow form")
			}
			seen[id] = true
		}
		for i, ok := range seen {
			if !ok {
				t.Fatal(k, i)
			}
		}
	}
	for k := 0; k < SceneCount; k++ {
		st := New(k, c)
		for _, at := range []float64{.43, st.Duration() * .71} {
			if st.Frame(at).RGBAAt(0, 0).A != 0 {
				t.Fatal("opaque corner", k)
			}
		}
	}
	for i := 0; i < 4; i++ {
		start := float64(i) * tossPeriod
		palm := func(who int, t float64, solo bool) point { _, _, p := tossPose(who, t, solo); return p }
		for _, u := range []float64{release, catchTime} {
			a, _ := trajectory(start+u-.0001, false, palm)
			b, _ := trajectory(start+u+.0001, false, palm)
			if math.Hypot(a.x-b.x, a.y-b.y) > .3 {
				t.Fatal("lost contact", i, u)
			}
		}
	}
}
