package play

import (
	"math"
	"testing"
)

func TestRacketSwing(t *testing.T) {
	cast := testCast()
	for i := range cast {
		cast[i][Climb] = cast[i][0]
		cast[i][Climb+10] = cast[i][0]
	}
	for _, width := range []int{W, H * 6} {
		s := New(Badminton, cast)
		s.width = width
		var last point
		for i := range cast {
			at := float64(i) * period(Badminton)
			_, _, _, load := s.strike(i, at-.21)
			p, _, grip, hit := s.strike(i, at)
			_, _, _, finish := s.strike(i, at+.19)
			if math.Abs(math.Hypot(hit.x-grip.x, hit.y-grip.y)-110) > .01 || p.dir*(hit.x-grip.x) <= 0 || load.y >= hit.y || finish.y <= hit.y {
				t.Fatal("inconsistent swing", i, width)
			}
			if i == 1 && hit.x-last.x < float64(width-W)+100 {
				t.Fatal("rackets too close", width)
			}
			last = hit
		}
	}
}
