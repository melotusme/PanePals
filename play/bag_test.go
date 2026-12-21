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
		follow := thrower(i, start+release+.08, false)
		if hold != loaded || held != back || d*(grip.x-back.x) < 140 || loaded.hip.y <= thrower(i, start, false).hip.y {
			t.Fatalf("player %d missing wind-up or hold", i)
		}
		// The underarm release stays below the face. The hand must still
		// be rising at release and finish higher as the weight moves forward.
		neck := thrown.hip.add(point{0, -94}.turn(thrown.lean))
		if d*(high.x-back.x) < 220 || back.y-high.y < 75 || high.y <= ground+neck.y || follow.hip.x <= thrown.hip.x || follow.hand.y >= thrown.hand.y-20 {
			t.Fatalf("player %d missing rising release or follow-through", i)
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
		socket := func(i int, at float64, solo bool) (point, float64) {
			a, angle := bagGrip(i, at, solo)
			a.x += float64(i * (width - W))
			return a, angle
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

func TestTossMechanics(t *testing.T) {
	for _, solo := range []bool{false, true} {
		s := Stage{Cast: testCast()}
		if solo {
			s.Cast = s.Cast[:1]
		}
		for j := 0; j < 4; j++ {
			i := j % 2
			if solo {
				i = 0
			}
			start := float64(j) * tossPeriod
			x, d := s.origin(i)
			// Move the pelvis before the arm and keep the stride foot
			// planted through the throw. The rear toes never leave the floor.
			loaded := thrower(i, start+.41, solo)
			first := thrower(i, start+.60, solo)
			shoulder, _ := first.shoulders()
			backShoulder, _ := loaded.shoulders()
			if first.hip.x <= loaded.hip.x || first.nearElbow.sub(shoulder).sub(loaded.nearElbow.sub(backShoulder)).length() > 1e-6 {
				t.Fatal("pelvis did not lead arm")
			}
			tip := point{30, 17}
			for frame := 0; float64(frame) < 2*FPS*tossPeriod; frame++ {
				u := float64(frame) / (2 * FPS)
				a := thrower(i, start+u, solo)
				pivot := a.back.add(tip.turn(a.backAngle))
				if (u >= .41 && u <= 1.10 && a.front != loaded.front) || pivot.sub(loaded.back.add(tip)).length() > 1e-6 {
					t.Fatal("sliding stride or lost toe pivot", u)
				}
				for _, near := range []bool{true, false} {
					leg := a.lowerBody(near)
					if leg.ankle.sub(leg.hip).length() > 2*legLink {
						t.Fatal("overextended leg", u, near, leg)
					}
				}
				if u >= release && u < release+.14 {
					b, _ := flight(start+u, solo)
					wrist := a.world(a.hand, x, d)
					if b.sub(wrist).length() < 17 || b.y > wrist.y {
						t.Fatal("release intersects throwing hand", u)
					}
				}
			}
			for _, at := range []float64{start + release, start + catchTime, start + tossPeriod} {
				_, from := flight(at-.0001, solo)
				_, to := flight(at+.0001, solo)
				if math.Abs(math.Remainder(to-from, 2*pi)) > .01 {
					t.Fatal("bag angle jumps at handoff", at)
				}
			}
			before, after := bagPoint(i, start+release-.01, solo), bagPoint(i, start+release, solo)
			if d*(after.x-before.x) <= 0 || after.y > before.y-5 {
				t.Fatal("release lost forward and upward momentum", j)
			}
		}
	}
}
