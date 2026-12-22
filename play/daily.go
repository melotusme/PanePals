package play

import (
	"image"
	"io"

	"github.com/fogleman/gg"
)

// A small in-memory strip, sampled symmetrically before and after the
// apex. Frame 0 is compressed, 8 is full extension and 16 is a tuck.
// The desktop adds the ballistic lift separately, including reduced motion.
func WriteJump(w io.Writer, f Frames) error {
	r := buildFormArt(Cast{f})[0]
	if r.head.art == nil {
		return nil
	} // unstructured packs keep their own poses
	for i := -8; i <= 8; i++ {
		c := gg.NewContext(288, 312)
		c.Translate(144, 296)
		c.Scale(.75, .75)
		squat, tuck := max(0., -float64(i)/8), max(0., float64(i)/8)
		hip := point{0, -124 + 37*squat}
		arms := formArm{94 - 64*squat + 23*tuck, 108 - 133*squat + 31*tuck, 117 - 151*squat + 34*tuck}
		for _, side := range []float64{-1, 1} {
			ankle := point{side * (44 - 17*tuck), -.98*r.shoe.b.sub(r.shoe.a).length() - 39*tuck}
			r.drawLeg(c, hip.add(point{side * 25, 8}), ankle, side, 2.3*squat+2*tuck+.45, tuck*.35)
		}
		r.pelvis.rigid(c, hip, pi/2, 1, false)
		r.body.place(c, hip, hip.add(point{0, -94}), .96, false)
		r.head.rigid(c, hip.add(point{0, -85}), -pi/2, .69, false)
		for _, side := range []float64{-1, 1} {
			r.drawArm(c, hip.add(point{39 * side, -68}), arms, side, false)
		}
		if _, err := w.Write(c.Image().(*image.RGBA).Pix); err != nil {
			return err
		}
	}
	return nil
}
