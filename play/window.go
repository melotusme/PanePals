package play

import (
	"image"
	"image/draw"
	"math"
)

// A placement specifies the physical rim separately from the animation.
// Top and bottom swap the kind of support required inside the host.
type Placement struct {
	Kind   int
	Side   int
	Inside bool
}

const (
	Left = iota
	Right
	Top
	Bottom
)

func (p Placement) Court() bool { return Sport(p.Kind) }
func Sport(k int) bool          { return k == Bag || k >= Badminton && k <= Football }
func (p Placement) Frame(host, work image.Rectangle, height int, f float64) image.Rectangle {
	r := host.Intersect(work)
	if r.Empty() || f < 0 || f > 1 {
		return image.Rectangle{}
	}
	if p.Court() {
		h := min(r.Dy(), r.Dx()*2/3, max(height*17/10, (r.Dx()+5)/6))
		if h < 96 || r.Dx() > 6*h {
			return image.Rectangle{}
		}
		return image.Rect(r.Min.X, r.Max.Y-h, r.Max.X, r.Max.Y)
	}
	if !p.Inside {
		k := [4]int{PeekLeft, PeekRight, NapTop, Hang}[p.Side]
		return DockFrame(k, host, work, height, f)
	}
	h := height * 155 / 100
	if p.Side <= Right {
		h = min(h, r.Dy(), r.Dx()*4/3)
		if h < 96 {
			return image.Rectangle{}
		}
		w := h * 3 / 4
		x := r.Min.X
		if p.Side == Right {
			x = r.Max.X - w
		}
		y := r.Min.Y + max(0, min(r.Dy()-h, int(f*float64(r.Dy()))-h/2))
		return image.Rect(x, y, x+w, y+h)
	}
	h = min(h, r.Dy(), r.Dx()*2/3)
	if h < 96 {
		return image.Rectangle{}
	}
	w := h * 3 / 2
	x := r.Min.X + max(0, min(r.Dx()-w, int(f*float64(r.Dx()))-w/2))
	y := r.Min.Y
	if p.Side == Bottom {
		y = r.Max.Y - h
	}
	return image.Rect(x, y, x+w, y+h)
}
func (p Placement) Drop(r, pet image.Rectangle, at image.Point) (float64, float64) {
	b := pet
	if p.Inside {
		b.Min, b.Max = b.Max, b.Min
	}
	k := [4]int{PeekLeft, PeekRight, NapTop, Hang}[p.Side]
	f, d := Distance(k, r, b, at)
	// At a shared edge let the pointer select the side of the glass.
	inside := [4]bool{at.X >= r.Min.X, at.X < r.Max.X, at.Y >= r.Min.Y, at.Y < r.Max.Y}[p.Side]
	if inside != p.Inside {
		return f, math.Inf(1)
	}
	return f, d
}

// Preserve the rider's point in the pendulum cycle across the switch
// from one to two performers. The new board joins on its own delayed beat.
func (s *Stage) JoinSwing(previous int, seconds float64) {
	period := func(k int) float64 {
		switch k {
		case Swing:
			return 2.4
		case SwingStand, Hang:
			return 2.7
		}
		return 0
	}
	from, to := period(previous), period(s.Kind)
	if from == 0 || to == 0 || len(s.Cast) != 2 || seconds < 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return
	}
	offset := math.Mod(seconds, from) * to / from
	s.swingPhase = &offset
}

// The impact is a one-shot, never replayed when a pinned scene loops.
func (s *Stage) WindowFrame(t float64, pin, impact bool, width int) *image.RGBA {
	if s.width == 0 && s.Kind == Bag && len(s.Cast) == 2 {
		s.airTime = .65 * clamp(float64(width-W)/(6*H-W))
	}
	if s.swingPhase != nil {
		return s.Frame(math.Mod(t+*s.swingPhase, s.Duration()))
	}
	elapsed := t
	if impact {
		t = max(0, t-.09)
		if s.Kind == PeekLeft || s.Kind == PeekRight || s.Kind == InsideLeft || s.Kind == InsideRight {
			t += 1.03
		}
	}
	if pin {
		t = math.Mod(t, s.Duration())
	}
	s.width = max(W, min(6*H, width))
	im := s.Playback(t, pin)
	if !impact || elapsed >= .36 {
		return im
	}
	if elapsed < .09 {
		for j := 0; j < len(im.Pix); j += 4 {
			a := im.Pix[j+3]
			for k := 0; k < 3; k++ {
				im.Pix[j+k] = uint8((int(a)*4 + int(im.Pix[j+k])) / 5)
			}
		}
	} else {
		u := (elapsed - .09) / .27
		dy := int(22 * math.Sin(pi*u) * (1 - u))
		if s.Kind == Hang || s.Kind == Hammock {
			dy = -dy
		}
		out := image.NewRGBA(im.Bounds())
		draw.Draw(out, out.Bounds(), im, image.Pt(0, dy), draw.Src)
		im = out
	}
	return im
}
