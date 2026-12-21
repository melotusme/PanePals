package play

import (
	"math"
	"testing"
)

func TestThrowBeats(t *testing.T) {
	for i := 0; i < 2; i++ {
		start := float64(i) * tossPeriod
		d := 1. - 2*float64(i)
		grip := bagPoint(i, start, false)
		loaded := thrower(i, start+.415, false)
		back := bagPoint(i, start+.415, false)
		hold := thrower(i, start+.565, false)
		held := bagPoint(i, start+.565, false)
		thrown := thrower(i, start+release, false)
		high := bagPoint(i, start+release, false)
		follow := thrower(i, start+.84, false)
		if hold != loaded || held != back || d*(grip.x-back.x) < 140 || loaded.hip.y <= thrower(i, start, false).hip.y {
			t.Fatalf("player %d missing wind-up or hold", i)
		}
		if d*(high.x-back.x) < 220 || back.y-high.y < 120 || follow.hip.x-thrown.hip.x <= 0 {
			t.Fatalf("player %d missing high release or follow-through", i)
		}
		reach := thrower(1-i, start+catchTime, false)
		give := thrower(1-i, start+2, false)
		if reach.hip.x-give.hip.x < 20 || give.hip.y <= reach.hip.y {
			t.Fatalf("player %d did not cushion catch", 1-i)
		}
	}
}

func TestBagStaysVisible(t *testing.T) {
	// Allow room for the bag's rotating corners.
	for _, width := range []int{W, 6 * H} {
		socket := func(i int, at float64, solo bool) point {
			a := bagPoint(i, at, solo)
			a.x += float64(i * (width - W))
			return a
		}
		for frame := 0; float64(frame) < 4*FPS*tossPeriod; frame++ {
			b, _ := trajectory(float64(frame)/FPS, false, socket)
			if b.x < 35 || b.x > float64(width-35) || b.y < 35 || b.y > H-35 {
				t.Fatalf("width %d frame %d bag at %v", width, frame, b)
			}
		}
		first, _ := trajectory(0, false, socket)
		last, _ := trajectory(4*tossPeriod, false, socket)
		if math.Hypot(first.x-last.x, first.y-last.y) > .01 {
			t.Fatalf("loop seam %v vs %v", first, last)
		}
	}
}
