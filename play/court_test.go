package play

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func TestRacketSwing(t *testing.T) {
	for _, width := range []int{W, H * 6} {
		s := New(Badminton, testCast())
		s.width = width
		var last point
		for i := range s.Cast {
			at := float64(i) * period(Badminton)
			wind, load := s.shot(i, at-.21)
			p, hit := s.shot(i, at)
			end, finish := s.shot(i, at+.19)
			x, d := s.origin(i)
			hand := p.world(p.free, x, d)
			if math.Abs(hit.sub(hand).length()-110) > .01 || d*(hit.x-hand.x) <= 0 || wind.bat >= p.bat || p.bat >= end.bat || load.y >= hit.y || finish.y <= hit.y {
				t.Fatal("swing", load, hit, finish)
			}
			if i == 1 && hit.x-last.x < float64(width-W)+100 {
				t.Fatal("rackets too close", width)
			}
			last = hit
		}
	}
}
func TestIndependentFootwork(t *testing.T) {
	for _, k := range []int{Jianzi, Football} {
		s := New(k, testCast())
		for i := range s.Cast {
			at := float64(i) * period(k)
			x, d := s.origin(i)
			before, _ := s.shot(i, at-.21)
			impact, hit := s.shot(i, at)
			after, _ := s.shot(i, at+.13)
			if before.back != impact.back || impact.back != after.back || impact.back.y != -19 {
				t.Fatal("lost support", k)
			}
			ankle := impact.world(impact.front, x, d)
			if k == Jianzi && (hit.y > ankle.y-10 || impact.front.y > -80 || before.front.y <= impact.front.y) {
				t.Fatal("not an instep tap", impact)
			}
			if k == Football && (d*(hit.x-ankle.x) < 60 || before.front.x >= before.back.x || after.front.y >= impact.front.y) {
				t.Fatal("missing backswing", impact)
			}
		}
	}
}

func TestCostumeFollowsPlayer(t *testing.T) {
	var cast Cast
	for _, tone := range []color.RGBA{{190, 90, 60, 255}, {25, 130, 90, 255}} {
		im := image.NewRGBA(image.Rect(0, 0, 384, 416))
		draw.Draw(im, image.Rect(112, 50, 280, 400), image.NewUniform(tone), image.Point{}, draw.Src)
		cast = append(cast, Frames{9: im, 12: im, 13: im, Climb: im})
	}
	for _, k := range []int{Bag, Badminton, Jianzi, Football} {
		cast[0], cast[1] = cast[1], cast[0]
		s := New(k, cast)
		for i, f := range s.Cast {
			w := wardrobeFor(f)
			want := cast[i][12].At(200, 220)
			if w.shirt == nil || w.shirt.At(53, 59) != want || w.head.At(145, 80) != want || w.shoe.At(30, 20) != want {
				t.Fatalf("costume mismatch in sport %d for player %d", k, i)
			}
		}
	}
}
