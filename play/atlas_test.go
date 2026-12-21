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
	save("taiji-a.png", im)
	var partial Frames
	partial.loadExtras(root, Taiji)
	if base, _ := partial.form(false); base != CloudHands {
		t.Fatal("accepted incomplete pair")
	}
	save("taiji-b.png", im)
	var complete Frames
	complete.loadExtras(root, Taiji)
	base, moves := complete.form(false)
	if base != FormA || complete[HorseStance] != nil {
		t.Fatal("wrong sheets")
	}
	var seen [24]bool
	for i := 0; i < 324; i++ {
		cell, _ := practice(float64(i)/FPS, false, moves)
		if complete[base+cell] == nil {
			t.Fatal("missing frame", cell)
		}
		seen[cell] = true
	}
	for i, ok := range seen {
		if !ok {
			t.Fatal("unused drawing", i)
		}
	}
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
		_, moves := c[1].form(hard)
		s := New(k, c)
		for t0 := 0.; t0 < s.Duration(); t0 += 1. / FPS {
			id, lean := practice(t0, hard, moves)
			if math.Abs(lean) > .02 {
				t.Fatal("excessive lean", lean)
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

func TestFormGroundContact(t *testing.T) {
	cell := image.NewRGBA(image.Rect(0, 0, 384, 416))
	// A raised heel and a planted toe at opposite ends of a wide stance.
	feet := []image.Point{{48, 386}, {336, 384}}
	for _, pt := range feet {
		cell.SetRGBA(pt.X, pt.Y, color.RGBA{A: 255})
	}
	for _, d := range []float64{-1, 1} {
		for _, moves := range [][]movement{taiChi, bajiQuan, longForm} {
			hard := &moves[0] == &bajiQuan[0]
			for frame := 0; frame < 11*FPS; frame++ {
				_, a := practice(float64(frame)/FPS, hard, moves)
				p := grounded(cell, 210, 507, 414, d, a)
				bottom := 0.
				for _, pt := range feet {
					q := p.local(float64(pt.X-192), float64(pt.Y+1-398))
					bottom = max(bottom, q.y)
				}
				if math.Abs(bottom-507) > 1e-6 {
					t.Fatal(frame, d, bottom)
				}
			}
		}
	}
}

func TestBoundedMotion(t *testing.T) {
	p := pose{height: 416, dir: 1, bend: .75, kick: 65, plant: 1, nod: -.15, reach: point{30, 40}, scoop: point{0, -29}}
	b := p.bounded()
	if b.bend > .24 || b.kick > 14 || b.plant > .32 || b.nod < -.055 || b.scoop.y < -7 || b.reach != (point{6, 8}) {
		t.Fatal(b)
	}
	if p.wrist(50, -180) != b.local(56, -172) {
		t.Fatal("prop detached from bounded wrist")
	}
}
