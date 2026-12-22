package play

import "github.com/fogleman/gg"

// Angles are relative to the downward vertical, positive outwards from
// the chest. Keep the projected arm lengths constant across poses.
type formArm struct {
	upper, fore, hand float64
}
type formBeat struct {
	at, weight, tilt float64
	left, right      formArm
}

var (
	lowered    = formArm{16, -4, 0}
	lifted     = formArm{26, -52, -37}
	gather     = formArm{42, -84, -79}
	ward       = formArm{20, -114, -133}
	brush      = formArm{30, 4, 22}
	offer      = formArm{50, 93, 100}
	sweepCloud = formArm{20, -113, -146}
	push       = formArm{69, 104, 151}
	high       = formArm{86, 153, 179}
	block      = formArm{43, 127, 147}
	salute     = formArm{34, -98, -110}
	chamber    = formArm{42, -58, -57}
	guard      = formArm{49, -84, -102}
	punch      = formArm{90, 94, 94}
	elbow      = formArm{78, -51, -65}
)

// Raise, sink, hold the ball, part, cloud hands, high guard and close.
// The score runs on the same deliberately slow 28 second clock as the leaves.
var softScore = []formBeat{
	{0, 0, 0, lowered, lowered},
	{.38, -4, -2, lowered, lowered},
	{.81, 5, 2, lifted, lifted},
	{1.24, 0, 0, gather, gather},
	{1.55, -9, -3, brush, brush},
	{2.02, -15, -3, ward, gather},
	{2.43, 0, 1, gather, offer},
	{3.04, 15, 4, brush, push},
	{3.53, 7, 2, lifted, block},
	{3.96, 0, -1, gather, sweepCloud},
	{4.41, -14, -3, offer, gather},
	{4.84, -9, -1, block, lifted},
	{5.25, 1, 1, sweepCloud, gather},
	{5.71, 14, 3, gather, offer},
	{6, 11, 3, lifted, block},
	{6.55, 3, -1, gather, high},
	{7.05, -14, -3, offer, high},
	{7.51, -6, -1, block, offer},
	{8.22, 15, 4, gather, push},
	{8.65, 7, 2, ward, brush},
	{9.02, 0, 0, salute, salute},
	{9.49, 0, 0, gather, gather},
	{10.08, 0, 0, lowered, lowered},
	{10.8, 0, 0, lowered, lowered},
}

// Load, drive the fist, withdraw, lift the knee, stamp, strike with the
// elbow, lean in with the shoulder and finish with an open palm.
var hardScore = []formBeat{
	{0, 0, 0, salute, salute}, {.28, 0, 0, salute, salute},
	{.59, 0, 0, chamber, chamber}, {.91, -7, -2, guard, ward},
	{1.13, -12, -4, guard, chamber}, {1.28, 9, 5, chamber, punch}, {1.41, 10, 4, chamber, punch},
	{1.75, -7, -2, guard, ward}, {2.07, -52, -3, guard, ward}, {2.30, -53, -3, guard, ward},
	{2.64, 0, 0, chamber, chamber}, {2.75, -11, -4, guard, ward},
	{2.89, 12, 4, guard, elbow}, {3.08, 9, 4, guard, elbow},
	{3.25, 17, 8, chamber, guard}, {3.45, 14, 6, chamber, guard},
	{3.93, -10, -3, guard, ward}, {4.12, -12, -4, guard, chamber},
	{4.36, 13, 5, ward, push}, {4.55, 14, 5, ward, push},
	{5.04, 0, 0, chamber, chamber}, {5.47, 0, 0, chamber, chamber},
	{5.87, 0, 0, salute, salute}, {6.4, 0, 0, salute, salute},
}

func formAt(score []formBeat, t float64) formBeat {
	for i := 1; i < len(score); i++ {
		a, b := score[i-1], score[i]
		if t > b.at {
			continue
		}
		r := ease((t - a.at) / (b.at - a.at))
		blend := func(a, b formArm) formArm {
			return formArm{mix(a.upper, b.upper, r), mix(a.fore, b.fore, r), mix(a.hand, b.hand, r)}
		}
		return formBeat{t, mix(a.weight, b.weight, r), mix(a.tilt, b.tilt, r), blend(a.left, b.left), blend(a.right, b.right)}
	}
	return score[len(score)-1]
}

func (p formPart) rigid(c *gg.Context, a point, radians, scale float64, mirror bool) {
	length := p.b.sub(p.a).length() * scale
	p.place(c, a, a.add(point{length, 0}.turn(radians)), scale, mirror)
}

func (r formArt) drawArm(c *gg.Context, shoulder point, angles formArm, side float64, fist bool) {
	dir := func(degrees float64) float64 { return pi/2 - side*degrees*pi/180 }
	elbow := shoulder.add(point{42, 0}.turn(dir(angles.upper)))
	wrist := elbow.add(point{43, 0}.turn(dir(angles.fore)))
	r.upper.place(c, shoulder, elbow, 1, side > 0)
	r.lower.place(c, elbow, wrist, 1, side > 0)
	if fist {
		r.fist.rigid(c, wrist, dir(angles.hand), 1.04, side < 0)
	} else if r.relaxed {
		r.palm.rigid(c, wrist, dir(angles.hand), .78, side < 0)
	} else {
		r.palm.rigid(c, wrist, dir(angles.hand), .69, side > 0)
	}
}

func (r formArt) drawLeg(c *gg.Context, hip, ankle point, side, bend, lift float64) {
	knee := hip.to(ankle, .49).add(point{side * 12 * bend, -7*bend - 27*lift})
	r.thigh.place(c, hip, knee, 1, side > 0)
	r.shoe.rigid(c, ankle, pi/2+.2*lift, .98, side > 0)
	r.shin.place(c, knee, ankle, 1, side > 0)
}

func (r formArt) paint(c *gg.Context, u float64, hard, mirrored bool) {
	score, base := softScore, FormA
	if hard {
		score, base = hardScore, HorseStance
	}
	key := formAt(score, u)
	stance := stanceAt(u, base, 0)
	a, b := stance.back, stance.front
	bend := clamp((-a.x - 20) / 54)
	drop, lift := 9*bend, 0.
	if hard {
		bend = clamp((-a.x - 20) / 79)
		lift = ease((u-1.80)/.29) - ease((u-2.31)/.35)
		drop = 23*bend - 19*lift + 7*beat(u, 2.54, 2.66, 2.79) + a.y
		b = point{20 + 79*bend, a.y}.to(point{-4, -64}, lift)
	}
	hip := point{key.weight, -125 + drop}
	tilt := key.tilt * pi / 180
	spine := func(x, y float64) point { return hip.add(point{x, y}.turn(tilt)) }
	ankle := func(foot point, side float64) point {
		return point{foot.x*.84 + 12*side, foot.y - r.shoe.b.sub(r.shoe.a).length()*.98}
	}
	r.drawLeg(c, hip.add(point{-25, 8}), ankle(a, -1), -1, bend, 0)
	r.drawLeg(c, hip.add(point{25, 8}), ankle(b, 1), 1, bend, lift)
	r.pelvis.rigid(c, hip, pi/2, 1, false)
	r.body.place(c, hip, spine(0, -94), .96, false)
	// Use a single intact portrait throughout. Head tilt follows the
	// trunk, never the forearm or the original martial-arts drawing.
	head := r.head
	blink := u > .80 && u < .84 || u > 4.72 && u < 4.76 || u > 8.85 && u < 8.90
	if hard {
		blink = u > 5.90 && u < 6.01
	}
	if blink && r.blink.art != nil {
		head = r.blink
	}
	// Undo stage mirroring only for the forward-facing portrait, so
	// asymmetric features stay on their original side when actors swap.
	head.rigid(c, spine(0, -85), -pi/2+.62*tilt, .69, mirrored)
	r.drawArm(c, spine(-39, -68), key.left, -1, hard)
	r.drawArm(c, spine(39, -68), key.right, 1, hard && (u < 4.18 || u > 4.77))
}
