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

// StageHeight is measured in backing pixels. On the 576px stage a greeting
// fills about 418px, compared to 363px in a standing 416px frame. Preserve
// that apparent height. Wider shots use smaller figures and a lower budget.
func StageHeight(kind, pet int, styled bool) int {
	ratio, limit := 155, H
	if styled {
		limit = 304
	}
	if base := BaseScene(kind); base == HighFive || base == Forehead {
		ratio = 118
		if styled {
			limit = 384
		}
	}
	return min(pet*ratio/100, limit)
}

func (p Placement) Frame(host, work image.Rectangle, height int, f float64) image.Rectangle {
	return p.FrameLimited(host, work, height, f, H)
}

func (p Placement) FrameLimited(host, work image.Rectangle, height int, f float64, limit int) image.Rectangle {
	r := host.Intersect(work)
	if r.Empty() || f < 0 || f > 1 {
		return image.Rectangle{}
	}
	if p.Court() {
		h := min(limit, r.Dy(), r.Dx()*2/3, max(height*17/10, min(320, (r.Dx()+5)/6)))
		if h < 96 {
			return image.Rectangle{}
		}
		width := min(r.Dx(), 6*h)
		x := r.Min.X + (r.Dx()-width)/2
		return image.Rect(x, r.Max.Y-h, x+width, r.Max.Y)
	}
	height = min(height, limit*100/155)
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
		case SwingStand, Hang, PushHang, PushStand:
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

// SwingTime includes any previous handoff, so repeated role changes
// retain the original pendulum instead of restarting the clock.
func (s *Stage) SwingTime(elapsed float64) float64 {
	if s.swingPhase != nil {
		return elapsed + *s.swingPhase
	}
	return elapsed
}

// LitFrame applies a drag or join cue to the actors only, including
// live solo scenes. No highlight state carries over to another frame.
func (s *Stage) LitFrame(t float64, pin, impact bool, width int, light uint8) *image.RGBA {
	s.highlight = light
	defer func() { s.highlight = 0 }()
	return s.WindowFrame(t, pin, impact, width)
}

// The impact is a one-shot, never replayed when a pinned scene loops.
func (s *Stage) WindowFrame(t float64, pin, impact bool, width int) *image.RGBA {
	if s.width == 0 && s.Kind == Bag && len(s.Cast) == 2 {
		s.airTime = .65 * clamp(float64(width-W)/(6*H-W))
	}
	if s.swingPhase != nil {
		return s.Frame(math.Mod(s.SwingTime(t), s.Duration()))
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
	if impact && elapsed < .09 {
		before := s.highlight
		s.highlight = max(before, 204)
		defer func() { s.highlight = before }()
	}
	im := s.Playback(t, pin)
	if !impact || elapsed < .09 || elapsed >= .36 || (s.Kind >= StarLeft && s.Kind <= StarBottom) {
		return im
	}
	u := (elapsed - .09) / .27
	dy := int(22 * math.Sin(pi*u) * (1 - u))
	offset := image.Pt(0, dy)
	switch s.Kind {
	case Hang, Hammock, PushHang:
		offset.Y = -dy
	case PeekRight, InsideLeft:
		offset = image.Pt(-dy, 0)
	case PeekLeft, InsideRight:
		offset = image.Pt(dy, 0)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, out.Bounds(), im, offset, draw.Src)
	return out
}

// One brief accent at the start of a duet. Never repeat it at a loop seam.
func JoinLight(tick int) uint8 {
	fade := [...]uint8{154, 182, 136, 87, 45, 17}
	if tick >= 0 && tick < len(fade) {
		return fade[tick]
	}
	return 0
}
