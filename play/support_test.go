package play

import (
	"math"
	"testing"
)

func TestCloudSpacing(t *testing.T) {
	for frame := 0; float64(frame) < DepartDuration*FPS; frame++ {
		at := float64(frame) / FPS
		left, right := cloudCrest(at, 1, true), cloudCrest(at-.21, -1, true)
		if left.x < 179 || right.x > W-179 || right.x-left.x < 358 {
			t.Fatalf("cloud rims overlap or clip at %v: %v %v", at, left, right)
		}
	}
}

func TestPeekLeansFromSupport(t *testing.T) {
	for _, d := range []float64{-1, 1} {
		for _, inside := range []bool{true, false} {
			first := rimStance(0, 513, 460, d, inside, .52)
			last := rimStance(0, 513, 460, d, inside, 1)
			face := -d
			if inside {
				face = d
			}
			if first.foot != last.foot || last.dir != face || d*(last.local(0, -300).x-first.local(0, -300).x) < 35 {
				t.Fatal("check stance and direction", first, last)
			}
		}
	}
}

func TestSuspensionLength(t *testing.T) {
	for frame := 0; frame < 12*FPS; frame++ {
		dx, dy, _ := hammockTravel(float64(frame) / FPS)
		if math.Abs(math.Hypot(dx, 485+dy)-485) > .001 {
			t.Fatalf("suspension stretched at frame %d", frame)
		}
	}
}
