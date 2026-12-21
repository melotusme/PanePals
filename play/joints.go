package play

import "math"

// Work in one right-facing coordinate system. Positive angles are measured
// from down towards the opponent. Mirror only when painting the whole actor.
const legLink = 52.

func link(length, degrees float64) point {
	return point{0, length}.turn(-degrees * pi / 180)
}

func (a stancePose) shoulders() (point, point) {
	center := a.hip.add(point{0, -69}.turn(a.lean))
	return center.add(point{-17, -1}), center.add(point{18, 1})
}

// Drive elbows from the shoulders, then carry the wrists along forearm arcs.
// Absolute forearm angles stay ahead of their upper arms even behind the body.
func (a *stancePose) arms(nearUpper, nearForearm, farUpper, farForearm float64) {
	near, far := a.shoulders()
	a.nearElbow = near.add(link(48, nearUpper))
	a.hand = a.nearElbow.add(link(53, nearForearm))
	a.farElbow = far.add(link(48, farUpper))
	a.free = a.farElbow.add(link(53, farForearm))
}

type legPose struct {
	hip, knee, ankle, foot point
	angle                  float64
}

// Solve to the ankle (never the sole), with the knee on the forward
// side of the hip-to-ankle line for both legs.
func (a stancePose) lowerBody(near bool) legPose {
	hip, foot, angle := a.hip.add(point{-15, 0}), a.back, a.backAngle
	if near {
		hip, foot, angle = a.hip.add(point{14, 0}), a.front, a.frontAngle
	}
	ankle := foot.add(point{0, -8}.turn(angle))
	v := ankle.sub(hip)
	l := v.length()
	h := math.Sqrt(max(0, legLink*legLink-l*l/4)) / max(l, .01)
	knee := hip.to(ankle, .5).add(point{v.y * h, -v.x * h})
	return legPose{hip, knee, ankle, foot, angle}
}

// Blend from a planted stance into a free swing in joint space. This
// preserves the segment lengths while the knee leads the shoe.
func (a *stancePose) swingLeg(lift, thigh, shin, shoe float64) {
	if lift == 0 {
		return
	}
	p := a.lowerBody(true)
	rotate := func(v point, deg float64) point {
		angle := math.Atan2(v.x, v.y) * 180 / pi
		return link(legLink, mix(angle, deg, lift))
	}
	knee := p.hip.add(rotate(p.knee.sub(p.hip), thigh))
	ankle := knee.add(rotate(p.ankle.sub(p.knee), shin))
	a.frontAngle = lift * shoe * pi / 180
	a.front = ankle.add(point{0, 8}.turn(a.frontAngle))
}
