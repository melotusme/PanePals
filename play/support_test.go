package play

import (
	"bytes"
	"image"
	"image/color"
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
	for _, half := range []float64{248, 163} {
		length := slingBottom - half/slingHalf*slingRise - slingPivot
		for frame := 0; frame < 12*FPS; frame++ {
			dx, dy, _ := hammockTravel(float64(frame)/FPS, length)
			if math.Abs(math.Hypot(dx, length+dy)-length) > .001 {
				t.Fatalf("suspension stretched at frame %d", frame)
			}
		}
	}
}

// An inclined band leaves both lower corners empty. Aligning its rectangle
// instead of the visible pixels would leave the entire back above the bed.
func TestHammockSupport(t *testing.T) {
	t.Setenv("PANEPALS_PROP_DIR", t.TempDir())
	art := image.NewRGBA(image.Rect(0, 0, 248, 280))
	paint := color.RGBA{255, 0, 255, 255}
	for x := 12; x < 232; x++ {
		for y := x; y < x+42; y++ {
			art.SetRGBA(x, y, paint)
		}
	}
	source := bytes.Clone(art.Pix)
	cast := make(Cast, 2)
	for i := range cast {
		for n := 0; n < 8; n++ {
			cast[i][celBase("hammock")+n] = art
		}
	}
	for _, code := range []int{Hammock, Hammock + alternateCut} {
		for count := 1; count <= 2; count++ {
			s := New(code, cast[:count])
			for _, at := range []float64{2.85, 4.1, 5.3, 9.8} {
				im := s.Frame(at)
				for i := range s.Cast {
					d := 1 - 2*float64(i)
					anchor, z := W/2., 248./slingHalf
					if count == 2 {
						anchor, z = W/2-182*d, 163./slingHalf
					}
					dx, dy, _ := hammockTravel(s.partnerClock(at, i, .47, 12), slingBottom-z*slingRise-slingPivot)
					for _, offset := range []float64{-111, -68, -36, 0} {
						x := int(anchor + dx + d*z*offset)
						seen := false
						for y := int(slingBottom + dy - z*235); y < int(slingBottom+dy-z*34); y++ {
							pixel := im.RGBAAt(x, y)
							seen = seen || pixel == paint
							if seen && pixel.A < 128 {
								t.Fatalf("gap under sleeper %d at (%d,%d), t=%v", i, x, y, at)
							}
						}
						if !seen || im.RGBAAt(x, int(slingBottom+dy-z*28)) == paint {
							t.Fatalf("missing sleeper or front fold at %d, t=%v", x, at)
						}
					}
				}
			}
			if !bytes.Equal(s.Frame(0).Pix, s.Frame(s.Duration()).Pix) {
				t.Fatal("pinned hammock jumps at the loop seam")
			}
		}
	}
	if !bytes.Equal(source, art.Pix) {
		t.Fatal("sleep exposure mutated the original drawing")
	}
}
