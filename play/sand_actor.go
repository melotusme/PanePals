package play

import (
	"math"

	"github.com/fogleman/gg"
)

// Cut the planted squat, torso, portrait and fist from the actor's own
// drawings. Neither swapping the cast nor reversing a pose swaps clothes.
type sandBody struct {
	legs, shirt, head, fist formPart
	clothes                 wardrobe
}

func buildSandBodies(cast Cast) []sandBody {
	parts := make([]sandBody, len(cast))
	for i, f := range cast {
		if f[Scoop] == nil || f[Scoop+1] == nil || f[Scoop+3] == nil || f[Scoop+6] == nil {
			continue
		}
		crouch, grip, stance, arms := cell(f[Scoop]), cell(f[Scoop+1]), cell(f[Scoop+3]), cell(f[Scoop+6])
		// Restrict the articulated cut to packs with the two known squat
		// layouts. Other mascots keep their intact illustrations.
		if grip.RGBAAt(216, 299).A < 150 || stance.RGBAAt(181, 292).A < 150 || grip.RGBAAt(66, 47).A > 100 || arms.RGBAAt(183, 230).A < 150 {
			continue
		}
		p := &parts[i]
		if grip.RGBAAt(149, 380).A > 100 {
			p.legs = formCut(stance, point{178, 275}, point{178, 383}, 101, 307, 116, 275, 135, 272, 164, 276, 209, 267, 253, 273, 282, 300, 283, 395, 97, 395)
			p.shirt = formCut(arms, point{186, 259}, point{194, 177}, 138, 252, 154, 214, 173, 183, 191, 166, 226, 176, 237, 189, 237, 219, 225, 260, 200, 266, 172, 261)
			p.head = formCut(grip, point{210, 211}, point{210, 65}, 55, 28, 324, 28, 324, 220, 279, 210, 262, 224, 238, 224, 215, 214, 199, 204, 180, 201, 158, 207, 65, 206)
			p.fist = formCut(grip, point{219, 310}, point{235, 310}, 202, 303, 211, 294, 221, 293, 231, 300, 236, 311, 233, 322, 218, 327, 205, 325, 201, 316)
			p.clothes.thigh = clothStrip(stance, point{130, 296}, point{184, 302}, 13)
			p.clothes.sleeve = clothStrip(crouch, point{173, 242}, point{213, 329}, 15)
		} else {
			p.legs = formCut(stance, point{149, 286}, point{149, 376}, 44, 309, 65, 295, 80, 281, 104, 275, 140, 280, 183, 272, 231, 278, 251, 287, 250, 396, 39, 396)
			p.shirt = formCut(arms, point{181, 261}, point{183, 171}, 132, 255, 142, 221, 161, 170, 206, 169, 231, 177, 233, 221, 229, 258, 192, 268, 151, 265)
			p.head = formCut(grip, point{190, 199}, point{190, 60}, 88, 34, 290, 34, 292, 219, 258, 210, 248, 215, 220, 214, 195, 204, 176, 197, 143, 193, 90, 177)
			p.fist = formCut(grip, point{218, 302}, point{237, 302}, 195, 296, 200, 288, 216, 283, 228, 286, 239, 295, 242, 308, 232, 318, 213, 322, 201, 315, 195, 306)
			p.clothes.thigh = clothStrip(stance, point{95, 301}, point{132, 313}, 14)
			p.clothes.sleeve = clothStrip(crouch, point{159, 244}, point{189, 332}, 19)
		}
	}
	return parts
}

type diggingPose struct {
	stancePose
	angle float64
}

func diggingMotion(reach, lift, tip, nod, pull float64) diggingPose {
	a := diggingPose{}
	a.hip = point{0, 385}
	a.lean = .30 + .23*reach - .14*lift + nod*.27
	a.gaze = .23 + .35*reach - .15*lift + nod
	// Both fists ride a rigid shaft. Derive the angle from the blade's
	// contact height, then solve two independent elbows from the shoulders.
	grip := a.hip.add(point{65 + 15*reach + 12*lift - 28*pull, 5 + 10*reach - 19*lift})
	a.angle = math.Asin((tip - grip.y) / 121)
	a.hand = grip.add(point{-19, 0}.turn(a.angle))
	a.free = grip.add(point{19, 0}.turn(a.angle))
	near, far := a.shoulders()
	a.nearElbow = bendArm(near, a.hand)
	a.farElbow = bendArm(far, a.free)
	return a
}

func (a diggingPose) draw(c *gg.Context, body sandBody) {
	near, far := a.shoulders()
	// The waistband fills the fold revealed as the body leans over
	// the shovel. Keep both shoes on the same support.
	cloth(c, body.clothes.thigh, a.hip.add(point{-32, -4}), a.hip.add(point{1, 3}), 31, 0, 1, .90)
	body.legs.place(c, a.hip, point{a.hip.x, 468}, .94, false)
	sleeve(c, far, a.farElbow, a.free, body.clothes, false)
	neck := a.hip.add(point{0, -87}.turn(a.lean))
	body.shirt.place(c, a.hip, neck, 1.05, false)
	wrist := a.free.to(a.farElbow, 14/50.)
	garment(c, a.farElbow, wrist, 17, 15.7, body.clothes.sleeve, .46, 1, .87, true)
	body.head.place(c, neck, neck.add(point{0, -127}.turn(a.gaze)), .93, false)
	sleeve(c, near, a.nearElbow, a.hand, body.clothes, true)
}
func (a diggingPose) grip(c *gg.Context, body sandBody) {
	for _, p := range []point{a.free, a.hand} {
		body.fist.place(c, p, p.add(point{16, 0}.turn(a.angle)), .89, false)
	}
}
