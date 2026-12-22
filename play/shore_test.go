package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/fogleman/gg"
)

// Synthetic ink in the standard atlas regions exercises the articulated
// path without requiring a private character pack in the test environment.
func sandTestCast(n int) Cast {
	cast := testCast()[:n]
	for i := range cast {
		sprite := image.NewRGBA(image.Rect(0, 0, 384, 416))
		draw.Draw(sprite, image.Rect(92, 62, 274, 376+i*9), image.NewUniform(color.RGBA{214, 156, 112, 255}), image.Point{}, draw.Src)
		for _, j := range []int{0, 1, 3, 6, 9} {
			cast[i][Scoop+j] = sprite
		}
	}
	return cast
}

func TestSandArmAndBladeContacts(t *testing.T) {
	for _, n := range []int{1, 2} {
		for _, kind := range []int{Dig, Castle, Treasure} {
			s := New(kind, sandTestCast(n))
			s.sandBodies = buildSandBodies(s.Cast)
			for i := range s.Cast {
				if s.sandBodies[i].legs.art == nil {
					t.Fatal("expected an articulated pose")
				}
				d := 1 - 2*float64(i)
				prev := s.scoopAt(0, 432, i)
				for frame := 0; frame <= 850; frame++ {
					now := float64(frame) / 100
					stroke := s.scoopAt(now, 432, i)
					a := stroke.digger
					near, far := a.shoulders()
					for j, arm := range [][3]point{{near, a.nearElbow, a.hand}, {far, a.farElbow, a.free}} {
						upper, lower := arm[1].sub(arm[0]), arm[2].sub(arm[1])
						if math.Abs(upper.length()-50) > .001 || math.Abs(lower.length()-50) > .001 || upper.x*lower.y-upper.y*lower.x >= 0 {
							t.Fatalf("kind %d time %.2f: overextended or reversed elbow %v", kind, now, arm)
						}
						palm := point{stroke.body.foot.x + d*arm[2].x, arm[2].y}
						if palm.sub(stroke.palms[j]).length() > .001 || palm.sub(prev.palms[j]).length() > 4 {
							t.Fatalf("kind %d time %.2f: grip slipped or jumped %v", kind, now, palm)
						}
					}
					tip := stroke.blade(121, 0)
					if tip.sub(prev.blade(121, 0)).length() > 8.5 {
						t.Fatalf("kind %d time %.2f: blade jumped", kind, now)
					}
					if stroke.scoop > prev.scoop {
						if tip.y < 475 || math.Abs(tip.x-(432-129*d)) > 36 {
							t.Fatalf("kind %d time %.2f: digging outside the hole at %v", kind, now, tip)
						}
					}
					prev = stroke
				}
			}
		}
	}
}

func TestSandDelivery(t *testing.T) {
	for k := 0; k < 6; k++ {
		start := float64(k) * scoopPeriod
		if sandSettled(start+scoopRelease+grainSpread, k) > 0 {
			t.Fatal("destination filled before the grains arrived")
		}
		for j := 0; j <= 26; j++ {
			f := float64(j) / 26
			released := scoopRelease + f*grainSpread
			landed := sandLanding(k, f)
			if landed <= start+released || math.Abs(sandTipped(released)-f) > .001 || math.Abs(sandSettled(landed, k)-f) > .001 {
				t.Fatalf("grain %d from scoop %d did not reach its course", j, k)
			}
		}
	}
	// An unfinished tower must not clip the gate or later particles.
	c := gg.NewContext(W, H)
	sandCastle(c, 432, 4.4, 3.41)
	dot(c, teal, 300, 330, 4)
	im := c.Image().(*image.RGBA)
	if im.RGBAAt(432, 456).A < 240 || im.RGBAAt(300, 330).A < 240 {
		t.Fatal("unfinished tower clipped another layer")
	}
}

func TestKiteUprightAndLoop(t *testing.T) {
	cast := sandTestCast(2)
	for frame := 0; frame <= 8*FPS; frame++ {
		now := float64(frame) / FPS
		p := kiteHelper(now)
		if p.foot.y > 515 || p.bend > .16 || p.foot.y < 515 && p.bend != 0 {
			t.Fatalf("helper lost support %v at %d", p, frame)
		}
		if frame == 132 && (p.foot.y != 515 || p.bend > .02) {
			t.Fatal("helper still squatting after landing")
		}
		actor, n, grip := kitePilot(cast[0], now, 1, false)
		if n != Scoop+9 || grip != actor.mark(278, 90) {
			t.Fatal("spool or line detached", frame)
		}
	}
	if kiteHelper(0).foot != kiteHelper(8).foot {
		t.Fatal("kite loop changed support")
	}
}
