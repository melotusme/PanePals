package play

import (
	"math"
	"testing"
)

func TestThrowBeats(t *testing.T) {
	for i := 0; i < 2; i++ {
		start := float64(i) * tossPeriod
		d := 1. - 2*float64(i)
		rest, _, grip := tossPose(i, start, false)
		loaded, n, back := tossPose(i, start+.415, false)
		hold, _, held := tossPose(i, start+.565, false)
		thrown, frame, high := tossPose(i, start+release, false)
		follow, _, _ := tossPose(i, start+.84, false)
		if hold != loaded || held != back || n != Climb+8 || d*(grip.x-back.x) < 140 || loaded.bend <= rest.bend {
			t.Fatalf("player %d missing wind-up or hold", i)
		}
		if frame != Climb+11 || d*(high.x-back.x) < 220 || back.y-high.y < 120 || d*(follow.foot.x-thrown.foot.x) <= 0 {
			t.Fatalf("player %d missing high release or follow-through", i)
		}
		reach, _, _ := tossPose(1-i, start+catchTime, false)
		give, _, _ := tossPose(1-i, start+2, false)
		if (give.foot.x-reach.foot.x)*d < 20 || give.bend <= reach.bend {
			t.Fatalf("player %d did not cushion catch", 1-i)
		}
	}
}

func TestBagStaysVisible(t *testing.T) {
	// Mix basic and extended packs and allow room for the bag's rotating corners.
	for _, width := range []int{W, 6 * H} {
		for mask := 0; mask < 4; mask++ {
			socket := func(i int, at float64, solo bool) point {
				a := bagPoint(i, at, solo)
				if mask&(1<<i) != 0 {
					_, _, a = tossPose(i, at, solo)
				}
				a.x += float64(i * (width - W))
				return a
			}
			for frame := 0; float64(frame) < 4*FPS*tossPeriod; frame++ {
				b, _ := trajectory(float64(frame)/FPS, false, socket)
				if b.x < 35 || b.x > float64(width-35) || b.y < 35 || b.y > H-35 {
					t.Fatalf("mask %d frame %d bag at %v", mask, frame, b)
				}
			}
			first, _ := trajectory(0, false, socket)
			last, _ := trajectory(4*tossPeriod, false, socket)
			if math.Hypot(first.x-last.x, first.y-last.y) > .01 {
				t.Fatalf("loop seam %v vs %v", first, last)
			}
		}
	}
}
