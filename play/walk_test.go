package play

import (
	"image"
	"testing"
)

func TestWalkStep(t *testing.T) {
	box := image.Rect(-420, -100, -320, 10)
	right := box.Add(image.Pt(108, -50))
	left := box.Add(image.Pt(-100, 0))
	others := []image.Rectangle{left, right.Add(image.Pt(130, 0)), right}
	for _, tc := range []struct{ dx, want, peer int }{{5, 5, -1}, {300, 8, 2}, {-15, 0, 0}, {0, 0, -1}} {
		if got, peer := WalkStep(box, tc.dx, others); got != tc.want || peer != tc.peer {
			t.Errorf("step %d = (%d,%d), want (%d,%d)", tc.dx, got, peer, tc.want, tc.peer)
		}
	}
	back, peer := WalkStep(right, -12, []image.Rectangle{box})
	across, above := WalkStep(box, 12, []image.Rectangle{box.Add(image.Pt(105, 110))})
	away, behind := WalkStep(box, -12, []image.Rectangle{right.Add(image.Pt(-20, 0))})
	if back != -8 || peer != 0 || across != 12 || above != -1 || away != -12 || behind != -1 {
		t.Fatal("left step, independent row or moving apart")
	}
}

func TestFreeSpot(t *testing.T) {
	work := image.Rect(-1000, -300, 0, 500)
	box := image.Rect(-100, -300, 0, -190)
	left := box.Add(image.Pt(-100, 0))
	if FreeSpot(box, work, []image.Rectangle{left}) != box.Min ||
		FreeSpot(box, work, []image.Rectangle{box}) != left.Min ||
		FreeSpot(box, work, []image.Rectangle{box, left}) != box.Min.Add(image.Pt(0, 110)) {
		t.Fatal("avoid overlap, keep clear positions and stay on the display")
	}
}
