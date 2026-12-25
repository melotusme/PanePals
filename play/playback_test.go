package play

import (
	"encoding/json"
	"image"
	"testing"
	"time"
)

func TestCourtSpacing(t *testing.T) {
	work := image.Rect(-1600, 20, 0, 920)
	anchor := image.Rect(-950, 40, -650, 240)
	for _, p := range []int{0, 40, 100} {
		box := CourtFrame(anchor, work, p)
		if box.Dx() != 300+p*9 || box.Dy() != 200 || box.Min.X+box.Dx()/2 != -800 || !box.In(work) {
			t.Fatal(p, box)
		}
		for _, edge := range []int{-650, 650} {
			if !CourtFrame(anchor.Add(image.Pt(edge, 0)), work, p).In(work) {
				t.Fatal("clipping", p, edge)
			}
		}
	}
	if DragSpacing(anchor, work, 40, 90) != 60 || DragSpacing(anchor, work, 40, -900) != 0 || DragSpacing(anchor, work, 40, 900) != 100 || DragSpacing(anchor, anchor, 40, 100) != 40 {
		t.Fatal("drag range")
	}
	for _, kind := range []int{Bag, Badminton, Jianzi, Football} {
		for _, code := range []int{kind, kind + 100} {
			s := New(code, testCast())
			contact := func(i int) point {
				if kind == Bag {
					return s.bagCel(i, release).mark
				}
				return s.strikeCel(i, period(kind)*float64(i)).mark
			}
			s.LitFrame(.1, true, false, W, 0)
			a, b, periodBefore := contact(0), contact(1), s.Duration()
			wide := s.LitFrame(.15, true, false, W+900, 0)
			c, d := contact(0), contact(1)
			if wide.Rect.Dx() != W+900 || a != c || b.y != d.y || d.x-b.x < 899 || periodBefore != s.Duration() {
				t.Fatal("lost contact or phase", code, a, b, c, d)
			}
		}
	}
}

func TestDuoRun(t *testing.T) {
	now := time.Unix(100, 0)
	var p Interaction
	if p.Spacing() != 40 || p.Start(Bag, false, now).Loop || !p.Start(Bag, true, now).Loop {
		t.Fatal("defaults")
	}
	p.Mode = PlaybackOnce
	if p.Start(Bag, true, now).Loop {
		t.Fatal("pin overrides once")
	}
	p.Mode = PlaybackRepeat
	p.Seconds = 60
	r := p.Start(Bag, false, now)
	if !r.Loop || r.Done(now.Add(59*time.Second)) || !r.Done(now.Add(time.Minute)) {
		t.Fatal("deadline")
	}
	p.Mode = PlaybackVariety
	p.Hidden.Toggle(Bag)
	r = p.Start(Badminton+100, true, now)
	if r.Loop || len(r.remaining) != len(Games) {
		t.Fatal("variety pool", r)
	}
	p.Hidden.Toggle(Slide)
	seen := Marks{}
	for {
		k, ok := r.Next(now, p.Hidden)
		if !ok {
			break
		}
		if p.Hidden[k] || k == Badminton || seen[k] {
			t.Fatal("hidden or repeated", k)
		}
		seen[k] = true
	}
	if len(seen) != len(Games)-1 {
		t.Fatal("short round", seen)
	}
	r = p.Start(Bag, false, now)
	if _, ok := r.Next(now.Add(time.Minute), nil); ok {
		t.Fatal("played past deadline")
	}
	p.Mode, p.Seconds = 77, -6
	if p.ModeIndex() != PlaybackDefault || p.Limit() != 0 {
		t.Fatal("invalid preferences")
	}
}

func TestActivityFilters(t *testing.T) {
	if Family(Badminton+100) != Badminton || Family(DailyID+6) != DailyID+6 {
		t.Fatal("activity IDs")
	}
	zero := 0
	p := Interaction{Distance: &zero}
	p.Hidden.Toggle(Bag)
	p.Improve.Toggle(Bag)
	p.Hidden.Toggle(DailyID)
	data, err := json.Marshal(p)
	var saved Interaction
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.Spacing() != 0 || !saved.Improve[Bag] || !saved.Hidden[Bag] {
		t.Fatal("settings reload")
	}
	saved.Hidden.Toggle(Bag)
	if saved.Hidden[Bag] || !saved.Improve[Bag] {
		t.Fatal("independent flags")
	}
	if _, ok := saved.Hidden.Daily([]int{0}); ok {
		t.Fatal("all daily hidden")
	}
	if k, ok := saved.Hidden.Daily([]int{0, 1}); !ok || k != 1 {
		t.Fatal("daily filter")
	}
	var deck Deck
	_ = deck.Draw(0, 5)
	if i, ok := deck.Pick(5, func(i int) bool { return i == 3 }); !ok || i != 3 {
		t.Fatal("stale hand")
	}
	if _, ok := deck.Pick(5, func(int) bool { return false }); ok {
		t.Fatal("empty deck")
	}
	var exits Deck
	var d DuoExit
	for _, k := range ExitActions {
		p.Hidden.Toggle(k)
	}
	if d.NextVisible(testCast(), "a", "b", &exits, p.Hidden) != nil {
		t.Fatal("all exits hidden")
	}
	p.Hidden.Toggle(Fly)
	if s := d.NextVisible(testCast(), "a", "b", &exits, p.Hidden); s == nil || s.Kind != Fly {
		t.Fatal("restored exit")
	}
}
