package play

import (
	"math"
	"testing"
)

func TestAscendingKnees(t *testing.T) {
	// Exercise the full range of offsets permitted for reaching the rail.
	for frame := 0; frame <= 800; frame++ {
		a := climbStride(float64(frame) / 800)
		for _, shift := range []float64{-12, -6, 0} {
			hip := a.supportedHip(a.hip.add(point{shift, 0}))
			p := a.legs(hip)
			for i, sole := range a.feet {
				q := stairLeg(p, i == 1)
				thigh, shin := q.knee.sub(q.hip), q.ankle.sub(q.knee)
				if thigh.length() > legLink+.01 || shin.length() > legLink+.01 ||
					thigh.x*shin.y-thigh.y*shin.x < -.001 || shin.y <= 0 || shin.x < -1.051*shin.y {
					t.Fatalf("frame %d leg %d: stretched or reversed joint, thigh %v shin %v", frame, i, thigh, shin)
				}
				v := q.foot.sub(p.hip)
				got := hip.add(point{v.x * climbProjection, (v.y + 19) * climbProjection})
				if got.sub(sole).length() > .001 {
					t.Fatalf("frame %d: shoe left step %v, got %v", frame, sole, got)
				}
			}
		}
	}
}

func TestRideContacts(t *testing.T) {
	f := testCast()[0]
	f[Scoop+3] = f[0]
	if bounceCell(f, 0) != Scoop+3 {
		t.Fatal("missing landing fallback")
	}
	f[Climb+10] = f[0]
	if !usesSheet(Bounce, Climb) || !usesSheet(Bounce, Scoop) || bounceCell(f, 0) != Climb+10 || bounceCell(f, .12) != Scoop+7 {
		t.Fatal("landing needs a two-foot stance")
	}
	for _, turn := range []float64{-.12, 0, .12} {
		target := 466 - 392*math.Sin(.418*math.Cos(2*pi*turn/2.4)) - 119
		hand := point{287, 150}
		p := pushPose(f[0], hand, 277, turn, target)
		if math.Abs(p.foot.x-122) > 1.5 || math.Abs(p.mark(hand.x, hand.y).x-target) > 3 {
			t.Fatal("pusher lost grip", p, target)
		}
	}
	for _, shoe := range []point{{130, 355}, {110, 346}, {60, 343}} {
		sole := point{216, 344}
		size := 322.
		tilt, kick := pushFoot(sole, shoe, size, .16)
		local := shoe.sub(sole)
		local.y += kick * ease((185-shoe.x)/63)
		if height := local.turn(tilt).y*size/416 - 3; math.Abs(height-roadOffset) > .01 || kick > maxKick {
			t.Fatal("push missed road", height, kick)
		}
	}
}

func TestKiteLandingAndShovelRelease(t *testing.T) {
	for _, at := range []float64{3.45, 4.27} {
		if up, bend := kiteHop(at, 3.54, 4.2); up != 0 || bend <= 0 {
			t.Fatal("missing knee flexion", at)
		}
	}
	cast := testCast()
	for i := range cast {
		cast[i][Scoop] = cast[i][0]
	}
	for _, k := range []int{Dig, Castle, Treasure} {
		s := New(k, cast)
		for i := 0; i < 6; i++ {
			t0 := 1.08 * float64(i)
			low := s.scoopAt(t0+.3, 432, i%2)
			high := s.scoopAt(t0+.67, 432, i%2)
			d := 1. - 2*float64(i%2)
			if low.cell != Scoop || high.cell != Scoop+1 || high.scoop < .95 || low.load().y-high.load().y < 85 || d*(high.load().x-high.pivot.x) < 55 {
				t.Fatalf("scene %d stroke %d: invalid blade path", k, i)
			}
		}
	}
}
