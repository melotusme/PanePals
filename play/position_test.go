package play

import (
	"encoding/json"
	"image"
	"testing"
)

func TestCourtDragAcrossResize(t *testing.T) {
	var p Position
	for _, host := range []image.Rectangle{image.Rect(-1920, 0, 0, 1080), image.Rect(80, -60, 960, 650)} {
		court := Placement{Kind: Bag, Inside: true, Side: Bottom}.Frame(host, host, 192, .5)
		if p.Height == nil {
			if p.Place(court, host, false) != court {
				t.Fatal("legacy placement")
			}
			p.Drag(image.Pt(987, host.Min.Y+(host.Dy()-court.Dy())/2), court.Size(), host, false)
		}
		actual := p.Place(court, host, false)
		if actual.Size() != court.Size() || actual.Min.X != host.Min.X || !actual.In(host) || absDistance(actual.Min.Y-host.Min.Y, host.Max.Y-actual.Max.Y) > 2 {
			t.Fatal(host, court, actual)
		}
	}
}
func absDistance(a, b int) int { return max(a-b, b-a) }
func TestFreeGroupPosition(t *testing.T) {
	host := image.Rect(-1200, -400, 0, 400)
	stage := image.Rect(-800, -100, -200, 300)
	var p Position
	p.Drag(image.Pt(-9999, 8888), stage.Size(), host, true)
	if got := p.Place(stage, host, true); got.Min.X != host.Min.X || got.Max.Y != host.Max.Y {
		t.Fatal(got)
	}
	p.Drag(host.Min, host.Size(), host, false)
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var saved Position
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if got := saved.Place(stage, host, false); got.Min.X != stage.Min.X || got.Max.Y != host.Max.Y {
		t.Fatal(got)
	}
	for _, h := range []float64{0, .5, 1} {
		saved.Height = &h
		if got := saved.Place(stage, host, true); got.Min.Y != host.Min.Y+int(400*h) {
			t.Fatal(h, got)
		}
	}
}
