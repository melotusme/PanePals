package play

import (
	"math"
	"testing"
)

// Screen-space limits of this side-view rig, not measurements of a person.
// Signed turns must keep the elbow and knee on opposite sides throughout a
// swing, including the transfers across the vertical through the shoulder.
func TestCourtJointPaths(t *testing.T) {
	angle := func(v point) float64 { return math.Atan2(v.x, v.y) * 180 / pi }
	for _, kind := range []int{Jianzi, Football, Badminton, Bag} {
		for n := 1; n <= 2; n++ {
			s := New(kind, testCast()[:n])
			for i := range s.Cast {
				var prev stancePose
				for frame := 0; frame <= int(math.Ceil(s.Duration()*FPS*4)); frame++ {
					u := float64(frame) / (FPS * 4)
					var a stancePose
					if kind == Bag {
						a = thrower(i, u, n == 1)
					} else {
						a, _ = s.shot(i, u)
					}
					near, far := a.shoulders()
					for _, limb := range [][3]point{{near, a.nearElbow, a.hand}, {far, a.farElbow, a.free}} {
						upper, lower := limb[1].sub(limb[0]), limb[2].sub(limb[1])
						flex := angle(lower) - angle(upper)
						if flex < 6 || flex > 140 || math.Abs(upper.length()-48) > .001 || math.Abs(lower.length()-53) > .001 {
							t.Fatalf("kind %d actor %d time %.3f: arm %v flex %.2f", kind, i, u, limb, flex)
						}
					}
					for _, front := range []bool{true, false} {
						l := a.lowerBody(front)
						thigh, calf := l.knee.sub(l.hip), l.ankle.sub(l.knee)
						knee := angle(thigh) - angle(calf)
						ankle := angle(calf) + l.angle*180/pi
						if knee < 5 || knee > 135 || math.Abs(ankle) > 36 || math.Abs(thigh.length()-legLink) > .001 || math.Abs(calf.length()-legLink) > .001 {
							t.Fatalf("kind %d actor %d time %.3f: leg %v knee %.2f ankle %.2f", kind, i, u, l, knee, ankle)
						}
						// Sample the heel, sole and rounded toe on the painted shoe.
						for _, offset := range []point{{-18, 14}, {-10, 18}, {16, 18}, {28, 16}, {35, 11}} {
							if sole := l.foot.add(offset.turn(l.angle)); sole.y > 0 {
								t.Fatalf("kind %d actor %d time %.3f: below floor %v", kind, i, u, sole)
							}
						}
					}
					if frame > 0 {
						for _, v := range []point{a.hand.sub(prev.hand), a.free.sub(prev.free), a.front.sub(prev.front), a.back.sub(prev.back)} {
							if v.length() > 14 {
								t.Fatalf("kind %d actor %d time %.3f: abrupt motion %v", kind, i, u, v)
							}
						}
					}
					prev = a
				}
			}
		}
	}
}

func TestFeatherTap(t *testing.T) {
	before, hit, after := featherKick(-.13), featherKick(0), featherKick(.06)
	knee := hit.lowerBody(true)
	if knee.ankle.y-knee.knee.y < 38 || knee.knee.y > knee.hip.y-8 || before.front.y < hit.front.y+14 || after.front.y >= hit.front.y {
		t.Fatalf("expected a raised knee, trailing shin and upward tap: %v %v %v", before.front, knee, after.front)
	}
	for j := -60; j <= 60; j++ {
		a := featherKick(float64(j) / 100)
		if a.back != hit.back || a.backAngle != 0 || (j >= -15 && j <= 15 && math.Abs(a.hip.x-a.back.x) > 12) {
			t.Fatalf("support foot drift or loss of balance at %d", j)
		}
	}
}
