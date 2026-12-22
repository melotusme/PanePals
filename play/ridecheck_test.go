package play

import (
	"math"
	"testing"
)

func checkPlayArms(t *testing.T, p stancePose) {
	t.Helper()
	near, far := p.shoulders()
	for _, arm := range [][3]point{{near, p.nearElbow, p.hand}, {far, p.farElbow, p.free}} {
		upper, forearm := arm[1].sub(arm[0]), arm[2].sub(arm[1])
		if upper.length() > 53.001 || forearm.length() > 53.001 || upper.x*forearm.y-upper.y*forearm.x > .001 {
			t.Fatalf("reversed or stretched elbow %v", arm)
		}
	}
}

func TestClimbingHands(t *testing.T) {
	for i := 0; i <= 800; i++ {
		a := climbStride(float64(i) / 800)
		hip, p := a.climbingPose()
		checkPlayArms(t, p)
		// Every fist touches its own rail throughout the transfer to the deck.
		for j, h := range []point{p.hand, p.free} {
			at := hip.add(point{climbProjection * (h.x - p.hip.x), climbProjection * (h.y - p.hip.y)})
			r := rails[j]
			distance := math.Inf(1)
			for _, segment := range [][2]point{{r.start, r.corner}, {r.corner, r.end}} {
				v := segment[1].sub(segment[0])
				w := at.sub(segment[0])
				along := clamp((v.x*w.x + v.y*w.y) / (v.x*v.x + v.y*v.y))
				distance = min(distance, at.sub(segment[0].to(segment[1], along)).length())
			}
			if distance > .01 {
				t.Fatalf("dropped rail %d on step %.2f", j, a.step)
			}
		}
	}
}

func TestDeckTransfer(t *testing.T) {
	for i := 0; i <= 120; i++ {
		at, p := sitOnDeck(float64(i) / 120)
		checkPlayArms(t, p)
		near, far := p.shoulders()
		if near.sub(p.hand).length() < 24 || far.sub(p.free).length() < 24 {
			t.Fatalf("hand folded into shoulder at %d", i)
		}
		if i <= 34 {
			v := p.hand.sub(p.hip)
			if rails[0].end.sub(at.add(point{v.x * climbProjection, v.y * climbProjection})).length() > .01 {
				t.Fatal("near hand released the rail too early")
			}
		}
		for _, q := range []legPose{stairLeg(p, false), stairLeg(p, true)} {
			a, b := q.knee.sub(q.hip), q.ankle.sub(q.knee)
			if a.length() > legLink+.001 || b.length() > legLink+.001 || a.x*b.y-a.y*b.x < -.001 {
				t.Fatalf("reversed or stretched knee in transfer at %d: %v", i, q)
			}
		}
	}
}

func TestSwingPushContact(t *testing.T) {
	for i := -120; i <= 120; i++ {
		u := float64(i) / 100
		a := -.418 * math.Cos(2*pi*u/2.4)
		back := point{422 + 392*math.Sin(a) - 73, 62 + 392*math.Cos(a) - 27}
		at, p := swingPush(u, back)
		checkPlayArms(t, p)
		for _, foot := range []point{p.front, p.back} {
			if y := at.y + pushScale*(foot.y-p.hip.y+19); math.Abs(y-525) > .001 {
				t.Fatalf("pushing foot drifted at %.2fs", u)
			}
		}
		if math.Abs(u) < .15 {
			for _, hand := range []point{p.free, p.hand} {
				v := hand.sub(p.hip)
				palm := at.add(point{pushScale * v.x, pushScale * v.y})
				if math.Abs(palm.y-back.y) > 5 || math.Abs(palm.x-back.x) > 18 {
					t.Fatalf("lost grip at %.2f: hand %v, backrest %v", u, palm, back)
				}
			}
		}
	}
}

func TestTrampolineLanding(t *testing.T) {
	for _, d := range []float64{-1, 1} {
		for i := 0; i <= 100; i++ {
			for _, phase := range [][2]float64{{float64(i) / 100, 0}, {0, float64(i) / 100}} {
				air, sag := phase[0], phase[1]
				at, p := jumpPose(true, d, 167, sag, air)
				checkPlayArms(t, p)
				if math.Abs(at.x+d*p.free.x*jumpScale-432) > 3 {
					t.Fatal("separated hands", p.free)
				}
				for _, foot := range []point{p.front, p.back} {
					y := at.y + jumpScale*(foot.y+19)
					if y > 438+18*sag+.01 || (air == 0 || air == 1) && math.Abs(y-438-18*sag) > .01 {
						t.Fatalf("trampoline contact at %.2f/%.2f: %v", air, sag, y)
					}
				}
			}
		}
	}
}
