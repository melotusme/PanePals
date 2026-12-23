package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/fogleman/gg"
)

func TestCelShovelContact(t *testing.T) {
	// Synthetic bounding boxes match the trimmed shovel poses. Only the
	// silhouette width changes when the toy reaches out in front.
	cast := make(Cast, 2)
	for i := range cast {
		for n, w := range [...]int{221, 204, 229, 271, 236, 238, 236, 242} {
			cast[i][celBase("sand")+n] = image.NewRGBA(image.Rect(0, 0, w, 288))
		}
	}
	s := &Stage{Cast: cast}
	seen := [8]bool{}
	for tick := 0; tick < 108; tick++ {
		u := float64(tick) / 100
		n := sandExposure(u)
		seen[n] = true
		left, a := s.scoopDrawing(0, n, 432)
		right, b := s.scoopDrawing(1, n, 432)
		if a.y != b.y || math.Abs(a.x+b.x-W) > .001 || left.zoom != right.zoom || left.dir != -right.dir {
			t.Fatalf("mirrored scoop diverged in pose %d", n)
		}
		if u >= .29 && u < .43 && (math.Abs(a.x-303) > 16 || math.Abs(a.y-462) > 8) {
			t.Fatalf("blade missed the divot %v", a)
		}
		if u >= scoopRelease && u < scoopRelease+grainSpread && (n != sandExposure(scoopRelease) || a.y > 330) {
			t.Fatalf("pour left the high hold %v", a)
		}
	}
	for n, ok := range seen {
		if !ok {
			t.Fatalf("unused shovel drawing %d", n)
		}
	}
}

func TestCelKiteTurn(t *testing.T) {
	// Shifting a sleeve must not move the heels. Use the two small
	// rectangles at the bottom as soles on asymmetric silhouettes.
	for _, w := range []int{140, 190} {
		art := image.NewRGBA(image.Rect(0, 0, w, 280))
		for _, x := range []int{32, 80} {
			draw.Draw(art, image.Rect(x, 261, x+17, 280), image.White, image.Point{}, draw.Src)
		}
		b := standOnMeadow(art, 536)
		if b.base.x-float64(w)/2+64 != 536 || b.base.y != 515 {
			t.Fatal("feet moved", b.base)
		}
	}
	var poses [2][8]bool
	for tick := 0; tick < 8*FPS; tick++ {
		pilot, helper := kiteExposures(float64(tick) / FPS)
		poses[0][pilot], poses[1][helper] = true, true
		if tick == 132 && helper != 7 {
			t.Fatal("standing hand-off lost")
		}
	}
	for i, frames := range poses {
		for n, ok := range frames {
			if !ok {
				t.Fatalf("actor %d missing frame %d", i, n)
			}
		}
	}
}

func TestCelBeachWithNoLegacySprites(t *testing.T) {
	// Guard against a new scene accidentally calling the old pose renderer.
	for _, kind := range []int{Dig, Castle, Treasure, Kite} {
		cast := make(Cast, 2)
		art := image.NewRGBA(image.Rect(0, 0, 206, 296))
		draw.Draw(art, art.Rect, image.NewUniform(color.RGBA{0, 255, 197, 255}), image.Point{}, draw.Src)
		for _, key := range sceneSheets[kind] {
			for i := range cast {
				for n := 0; n < 8; n++ {
					cast[i][celBase(key)+n] = art
				}
			}
		}
		for _, n := range []int{1, 2} {
			s := &Stage{Cast: cast[:n], Kind: kind}
			if !s.hasCels() {
				t.Fatal("missing sheet", kind)
			}
			for _, at := range []float64{.3, .76, 4.4, 7.28} {
				c := gg.NewContext(W, H)
				im := c.Image().(*image.RGBA)
				s.celSand(im, c, at)
				// Probe the actual actor ink at each stance. A foreground
				// object or an opaque beach cannot satisfy this check.
				xs := []int{171, 693}
				if n == 1 {
					xs = []int{302}
				}
				if kind == Kite {
					xs = []int{277}
					if n == 2 {
						xs = []int{205, 536}
					}
				}
				for _, x := range xs {
					if pix := im.RGBAAt(x, 333); pix.G < 180 || pix.B < 150 || pix.R > 50 {
						t.Fatal("missing player", kind, n, at, x, pix)
					}
				}
			}
		}
	}
}

func TestCelBucketAndTreasureContacts(t *testing.T) {
	for _, k := range []int{Castle, Treasure} {
		cast := make(Cast, 2)
		for i := range cast {
			for _, key := range sceneSheets[k] {
				for n := 0; n < 8; n++ {
					cast[i][celBase(key)+n] = image.NewRGBA(image.Rect(0, 0, 173+4*n, 266+20*i))
				}
			}
		}
		s := &Stage{Cast: cast, Kind: k}
		for i := range cast {
			d := 1. - 2*float64(i)
			foot := 432 - 261*d
			seen := [8]bool{}
			last, pats := -1, 0
			for frame := 0; frame < int(s.Duration()*FPS); frame++ {
				now := float64(frame) / FPS
				n, _ := beachFinish(k, i, now)
				if n < 0 {
					continue
				}
				if now < 5*scoopPeriod+scoopRelease+grainSpread {
					t.Fatal("prop swap during last pour")
				}
				seen[n] = true
				b := s.finishDrawing(i, n, foot, d)
				if k == Castle && n >= 3 && n <= 6 {
					if n == 5 && last == 4 {
						pats++
					}
					if math.Abs(b.fromRight(39, 0).x-(foot+82*d)) > .01 {
						t.Fatal("bucket slid while pressing or releasing")
					}
				}
				if k == Treasure && n < 3 && math.Abs(b.fromRight(22, 0).x-(foot+79*d)) > .01 {
					t.Fatal("stone moved before it was picked up")
				}
				last = n
			}
			for n, ok := range seen {
				if !ok {
					t.Fatalf("missing drawing %d for scene %d", n, k)
				}
			}
			if k == Castle && pats != 2 {
				t.Fatal("expected two pats before taking off the bucket")
			}
		}
	}
}

func TestSandFootingAndPit(t *testing.T) {
	// Trimmed widths, heights and rear sole marks for both layouts.
	for layout, widths := range [2][8]int{{221, 204, 229, 271, 236, 238, 236, 242}, {223, 213, 230, 282, 243, 261, 261, 260}} {
		heel := [2][8]int{{28, 36, 44, 39, 30, 27, 26, 29}, {32, 33, 42, 45, 32, 46, 52, 43}}[layout]
		bottom := [2][8]int{{2, 6, 8, 7, 2, 1, 1, 2}, {1, 5, 9, 7, 2, 1, 2, 2}}[layout]
		s := Stage{Cast: make(Cast, 2)}
		for n, w := range widths {
			for i := range s.Cast {
				s.Cast[i][celBase("sand")+n] = image.NewRGBA(image.Rect(0, 0, w, 289+9*layout))
				actor, blade := s.scoopDrawing(i, n, 432)
				p := actor.fromRight(float64(w-heel[n]), float64(bottom[n]))
				if math.Abs(p.x-(432-305.5*actor.dir)) > 1 || math.Abs(p.y-475) > 1 {
					t.Fatalf("heel moved in pose %d: %v", n, p)
				}
				if n == 3 && (math.Abs(blade.x-(432-135*actor.dir)) > 17 || math.Abs(blade.y-463) > 3) {
					t.Fatalf("scoop missed cut: %v", blade)
				}
			}
		}
	}
	c := gg.NewContext(W, H)
	sandPit(c, 300, 1, true)
	im := c.Image().(*image.RGBA)
	if im.RGBAAt(300, 476).A < 200 || im.RGBAAt(300, 460).A != 0 || im.RGBAAt(300, 491).A != 0 {
		t.Error("near edge must hide the submerged blade and leave the surrounding sand visible")
	}
}

func TestSharedSandPour(t *testing.T) {
	s := Stage{Cast: make(Cast, 2), alternate: true}
	for j := 0; j <= 26; j++ {
		f := float64(j) / 26
		for _, kind := range []int{Dig, Castle, Treasure} {
			s.Kind = kind
			for k := 0; k < 6; k += 2 {
				a, b := s.sandTarget(432, k, f), s.sandTarget(432, k+1, f)
				if math.Abs(a.x+b.x-W) > .001 || math.Abs(a.y-b.y) > .001 {
					t.Fatal("unequal pours", kind, k, a, b)
				}
				want := 495 - 14.5*(float64(k)+2*f)
				switch kind {
				case Castle:
					want = []float64{502 - 76*f, 493 - 107*f, 432 - 104*f}[k/2]
					if k == 2 && (a.x != 371 || b.x != 493) {
						t.Fatal("missed side towers", a, b)
					}
				case Treasure:
					want = 515 - 5*(float64(k)+2*f)
					if a.x != 297 || b.x != 567 {
						t.Fatal("missed spoil heaps", a, b)
					}
				}
				if math.Abs(a.y-want) > .001 {
					t.Fatal(kind, k, f, a, want)
				}
			}
		}
	}
}
