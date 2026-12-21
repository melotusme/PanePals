package play

import (
	"math"
	"testing"
)

func TestSlideSteps(t *testing.T) {
	for j := 0; j < 8; j++ {
		support := j % 2
		swing := 1 - support
		for k := 0; k <= 100; k++ {
			a := climbStride((float64(j) + float64(k)/100) / 8)
			if !a.planted[support] || a.feet[support] != soleOn(j, support) {
				t.Fatal("slipping on step", j, k, a)
			}
			if k == 55 && a.feet[swing].y >= soleOn(j+1, swing).y {
				t.Fatal("toe did not clear step", j)
			}
			if k == 100 && (!a.planted[swing] || a.feet[swing] != soleOn(j+1, swing)) {
				t.Fatal("missed step", j)
			}
			for _, foot := range a.feet {
				if h := foot.y - a.hip.y; h < 40 || h > 101 {
					t.Fatal("leg reach", j, k, h)
				}
			}
		}
	}
	for i := 1; i <= 6; i++ {
		r := float64(i-1) / 5
		step := project(78+121*r, 38+106*r, 23.5+183*r)
		foot := climbStride(float64(i) / 8).feet[i%2]
		if math.Abs(step.x-foot.x) > 16.5 || math.Abs(step.y-foot.y) > 25 {
			t.Fatal("outside tread", i)
		}
	}
	deck := climbStride(1)
	for _, foot := range deck.feet {
		if foot.x < 188 || foot.x > 286 || math.Abs(foot.y-project(237, 144, 212).y) > 5 {
			t.Fatal("unsafe deck transfer", foot)
		}
	}
}
