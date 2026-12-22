package play

import (
	"math"

	"github.com/fogleman/gg"
)

// The rider compresses just before the cloud bottoms out. The feet share
// the cloud's moving frame, even as the upper body leans into the lift.
type cloudPose struct {
	hip             point
	tilt, nod, bend float64
	balance, wave   formArm
}

func cloudAt(t float64) cloudPose {
	crouch := beat(t, .03, .36, .70)
	launch := beat(t, .34, .76, 1.48)
	rise := ease((t - .37) / .44)
	wave := math.Sin((t-.65)*14) * ease((t-.69)/.17)
	return cloudPose{
		hip:     point{6*launch - 3*crouch, -122 + 24*crouch - 3*launch},
		tilt:    .045*crouch - .08*launch,
		nod:     .09*crouch - .12*rise,
		bend:    .26 + 1.08*crouch,
		balance: formArm{22 + 19*crouch + 33*rise, 8 - 41*crouch + 40*rise, 12 - 37*crouch + 22*rise},
		wave:    formArm{26 + 11*crouch + 64*rise, 10 - 47*crouch + 124*rise + 12*wave, 19 - 55*crouch + 133*rise + 24*wave},
	}
}

const cloudScale = .77
const cloudSole = 32.

func (r formArt) rideCloud(c *gg.Context, top point, d, t float64) {
	c.Push()
	defer c.Pop()
	c.Translate(top.x, top.y+3)
	c.Scale(d*cloudScale, cloudScale)
	a := cloudAt(t)
	at := func(x, y float64) point { return a.hip.add(point{x, y}.turn(a.tilt)) }
	for _, side := range []float64{-1, 1} {
		// A soft, slightly flattened cushion where each shoe rests.
		x := side * cloudSole
		oval(c, "#FFFEF1", x, 24, 52, 24)
		c.SetRGBA(.22, .52, .60, .15)
		c.DrawEllipse(x, 0, 29, 4)
		c.Fill()
		ankle := point{x, -.98 * r.shoe.b.sub(r.shoe.a).length()}
		r.drawLeg(c, a.hip.add(point{25 * side, 8}), ankle, side, a.bend, 0)
	}
	r.pelvis.rigid(c, a.hip, pi/2, 1, false)
	r.body.place(c, a.hip, at(0, -94), .96, false)
	head := r.head
	if r.blink.art != nil && t > .30 && t < .41 {
		head = r.blink
	}
	head.rigid(c, at(0, -85), -pi/2+a.nod, .69, d < 0)
	r.drawArm(c, at(-39, -68), a.balance, -1, false)
	r.drawArm(c, at(39, -68), a.wave, 1, false)
}
