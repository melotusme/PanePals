package play

import (
	"bytes"
	"encoding/json"
	"image"
	"math"
	"testing"
)

func TestInteriorAndExterior(t *testing.T) {
	work := image.Rect(-1920, 0, 0, 1080)
	host := image.Rect(-1550, 250, -590, 790)
	for _, inside := range []bool{false, true} {
		for side, k := range []int{PeekLeft, PeekRight, Hang, Treasure} {
			p := Placement{k, side, inside}
			for _, fraction := range []float64{0, .5, 1} {
				b := p.Frame(host, work, 172, fraction)
				if b.Empty() || !b.In(work) || b.In(host) != inside || !inside && b.Overlaps(host) {
					t.Fatal(p, b)
				}
				if inside == p.Frame(work, work, 172, fraction).Empty() {
					t.Fatal("fullscreen", p)
				}
				_, d := p.Drop(host, b, b.Min.Add(b.Size().Div(2)))
				if d != 0 {
					t.Fatal("wrong contact", p, d)
				}
			}
		}
	}
	for _, host := range []image.Rectangle{work, host, image.Rect(-1920, 0, -960, 1080)} {
		b := (Placement{Bag, Bottom, true}).Frame(host, work, 172, .5)
		if b.Dx() != host.Dx() || !b.In(host) || b.Max.Y != host.Max.Y {
			t.Fatal("court", b)
		}
	}
}
func TestSnapImpact(t *testing.T) {
	for _, kind := range []int{PeekLeft, InsideRight, Hammock, Hang, Treasure} {
		s := New(kind, testCast()[:1])
		start := s.WindowFrame(0, true, true, W)
		if !bytes.Equal(start.Pix, s.WindowFrame(.08, true, true, W).Pix) {
			t.Fatal("missing freeze", kind)
		}
		later := s.WindowFrame(s.Duration(), true, true, W)
		if bytes.Equal(start.Pix, later.Pix) {
			t.Fatal("repeated impact", kind)
		}
		for i := 3; i < len(start.Pix); i += 4 {
			if start.Pix[i] == 0 && start.Pix[i-1] != 0 {
				t.Fatal("opaque background")
			}
		}
	}
}
func TestWindowSportResize(t *testing.T) {
	for _, k := range []int{Bag, Badminton, Jianzi, Football} {
		s := New(k, testCast())
		original := s.Duration()
		for _, w := range []int{6 * H, W, 2 * W} {
			im := s.WindowFrame(.42, false, false, w)
			if im.Rect.Dx() != w || im.Rect.Dy() != H {
				t.Fatal(k, w)
			}
			if k == Bag && s.Duration() <= original {
				t.Fatal("no flight extension")
			}
		}
	}
}
func TestSlowForm(t *testing.T) {
	prev := 0.
	for i := 0; i <= taiSeconds*FPS; i++ {
		v := taiClock(float64(i) / FPS)
		if v < prev || v-prev > .03 {
			t.Fatal("uneven clock", i, v)
		}
		prev = v
	}
	if math.Abs(prev-10.8) > 1e-6 || New(Baji, testCast()).Duration() != 6.4 {
		t.Fatal("ending")
	}
}

func TestAnimationSizes(t *testing.T) {
	if AnimationPercent(0) != 100 || AnimationPercent(-1) != 100 || AnimationPercent(999) != 100 {
		t.Fatal("missing or invalid preferences must follow pet size")
	}
	for kind := range StageRatios {
		for _, duo := range []bool{false, true} {
			last := 0
			for _, size := range AnimationSizes {
				h := StageHeight(kind, 228, size, duo)
				if h <= last || h != StageHeight(kind+alternateCut, 228, size, duo) {
					t.Fatal("non-increasing size or inconsistent cut", kind, duo, size, h)
				}
				last = h
			}
			delta := StageHeight(kind, 448, 0, duo) - 2*StageHeight(kind, 224, 100, duo)
			if delta < 0 || delta > 1 {
				t.Fatal("large pet clipped by renderer resolution", kind)
			}
		}
	}
	for kind, figure := range map[int]int{HighFive: 390, Slide: 198, Bounce: 220, Swing: 240, Dig: 280, Taiji: 350, Fly: 269} {
		visible := StageHeight(kind, 228, 100, true) * figure / H
		if visible < 190 || visible > 220 {
			t.Fatal("apparent height mismatch", kind, visible)
		}
	}
}

func TestAnimationBounds(t *testing.T) {
	work := image.Rect(-5120, 0, 0, 1440)
	small := image.Rect(-480, 120, 0, 400)
	anchor := image.Rect(-2400, 1000, -2200, 1200)
	for _, pet := range []int{94, 124, 172, 182, 320, 448, 1024} {
		for _, size := range AnimationSizes {
			r := (Placement{Bag, Bottom, true}).FrameSized(work, work, pet, .5, size, true)
			if r.Empty() || !r.In(work) || r.Dx() > 6*r.Dy() || r.Min.X+r.Max.X != -5120 {
				t.Fatal("wide court", r)
			}
			h := StageHeight(Slide, pet, size, true)
			b := FreeStage(small, anchor, h)
			if !b.In(small) || b.Dy()*3 != b.Dx()*2 || b.Empty() {
				t.Fatal("small monitor", b)
			}
			for _, p := range []Placement{{InsideLeft, Left, true}, {Hang, Top, true}, {PeekLeft, Left, false}, {NapTop, Top, false}} {
				b = p.FrameSized(small, work, pet, 1, size, true)
				if b.Empty() || !b.In(work) || b.In(small) != p.Inside {
					t.Fatal("dock", p, b)
				}
			}
		}
	}
	b := FreeStage(work, anchor, 580)
	if b.Max.Y != anchor.Max.Y || b.Min.X+b.Max.X != anchor.Min.X+anchor.Max.X {
		t.Fatal("resize moved the anchor", b)
	}
}

func TestSeparateAnimationSizes(t *testing.T) {
	settings := AnimationScales{DailyGroup: 75, MeetingGroup: 125, ScreenGroup: 150, SportsGroup: 200}
	data, err := json.Marshal(settings)
	var saved AnimationScales
	if err != nil || json.Unmarshal(data, &saved) != nil {
		t.Fatal("size preferences")
	}
	for _, q := range []struct {
		kind   int
		screen bool
		want   int
	}{
		{HighFive, false, 125}, {Forehead, false, 125}, {Slide + alternateCut, false, 100},
		{Bag, false, 200}, {Taiji + alternateCut, false, 200}, {Hang, true, 150}, {Hang, false, 100},
		{StarBottom, true, 150}, {Garden, false, 100},
	} {
		if saved.Percent(StageGroup(q.kind, q.screen)) != q.want {
			t.Fatal(q)
		}
	}
	if saved.Percent(DailyGroup) != 75 || saved.Percent(TapGroup) != 100 || saved.Percent(JumpGroup) != 100 {
		t.Fatal("independent daily sizes")
	}
	work, idle := image.Rect(-1920, 0, 0, 1080), image.Rect(-1100, 600, -908, 808)
	for _, size := range AnimationSizes {
		for _, tall := range []bool{false, true} {
			b := PoseFrame(work, idle, size, tall)
			if !b.In(work) || b.Max.Y != idle.Max.Y || b.Dx() != 192*size/100 || b.Min.X+b.Max.X != idle.Min.X+idle.Max.X {
				t.Fatal("scaled pose", b)
			}
		}
	}
}
