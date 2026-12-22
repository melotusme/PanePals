package play

import (
	"math"

	"github.com/fogleman/gg"
)

func sandbox(c, f *gg.Context) {
	shade(c, 432, 520, 363)
	// A scalloped patch of dry sand with a damp rim.
	oval(c, "#B77543", 432, 480, 379, 65)
	oval(c, "#F6BF78", 432, 473, 383, 66)
	oval(c, sandLight, 432, 467, 378, 60)
	for i := 0; i < 11; i++ {
		x := float64(i-5) * 70
		y := 495 - .00034*x*x
		oval(c, sandMid, 432+x, y+19, 56, 31)
		oval(c, "#FFDB93", 432+x, y+12, 56, 32)
		oval(c, sandLight, 432+x, y-1, 53, 33)
	}
	for j := 0; j < 135; j++ {
		a := float64(j) * 2.4
		r := math.Sqrt((float64(j) + 1) / 135)
		x := 432 + 379*r*math.Cos(a)
		y := 477 + 57*r*math.Sin(a)
		oval(c, []string{milk, "#EEAE60", "#F2C67E"}[j%3], x, y, 2.6, 1.8)
	}
	// Ridged shells and a pail on the near side of the beach.
	f.Push()
	f.Translate(81, 468)
	f.Rotate(-.15)
	f.SetHexColor(ink)
	f.SetLineWidth(5)
	f.DrawArc(0, 0, 28, pi, 2*pi)
	f.Stroke()
	shape(f, teal, 4, -36, 0, -24, 53, 24, 53, 36, 0)
	line(f, "#116B75", 8, 26, 9, 19, 48)
	line(f, foam, 7, -25, 9, -18, 44)
	oval(f, ink, 0, 0, 40, 11)
	oval(f, foam, 0, -1, 37, 8)
	oval(f, "#167676", 0, -3, 33, 5)
	star(f, 3, 29, 15, lemon)
	f.Pop()
	for i := 0; i < 2; i++ {
		f.Push()
		f.Translate(732+float64(i)*43, 505-float64(i)*5)
		f.Rotate(-.23 + float64(i)*.54)
		oval(f, sandDark, 0, 2, 22, 5)
		for j := -2; j <= 2; j++ {
			a := float64(j) * .47
			x, y := math.Sin(a)*23, -math.Cos(a)*23
			line(f, ink, 13, 0, 0, x, y)
			line(f, []string{"#FF9A7D", foam}[i], 10, 0, 0, x, y)
			line(f, milk, 2, 0, -6, x, y)
		}
		f.Pop()
	}
}

func sandPit(c *gg.Context, x, depth float64, front bool) {
	w, h := 30+20*depth, 8+10*depth
	if !front {
		oval(c, sandMid, x, 476, w+7, h+3)
		oval(c, "#AE5C35", x, 476, w, h)
		oval(c, "#D18241", x, 479, w-3, h-2)
		oval(c, "#EBA559", x, 481, w-7, h-3)
		return
	}
	// The blade passes behind the raised front edge, exposing the darker
	// wall on the back of the cut as the hole deepens.
	c.MoveTo(x-w-7, 477)
	c.QuadraticTo(x, 481+2*h, x+w+7, 477)
	c.LineTo(x+w+7, 501)
	c.QuadraticTo(x, 517, x-w-7, 501)
	c.ClosePath()
	c.SetHexColor(sandLight)
	c.Fill()
	for j := -5; j <= 5; j++ {
		a := float64(j) / 5
		y := 481 + h*(1-a*a)
		oval(c, sandMid, x+w*a, y, 11, 6)
		oval(c, sandLight, x+w*a, y+4, 12, 7)
		dot(c, "#E5A257", x+w*a, y+2*math.Sin(4*a), 1.8)
	}
}

func sandHeap(c *gg.Context, x, y, w, h float64) {
	oval(c, "#CF8D48", x+3, y+2, w+7, 9)
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	c.MoveTo(-w, 0)
	c.CubicTo(-.65*w, -.16*h, -.59*w, -h, -.05*w, -h)
	c.CubicTo(.48*w, -h, .56*w, -.31*h, w, 0)
	c.QuadraticTo(0, 17, -w, 0)
	c.SetHexColor("#EBA954")
	c.FillPreserve()
	c.SetLineWidth(2.4)
	c.SetHexColor("#AF643A")
	c.Stroke()
	c.MoveTo(-w+3, 0)
	c.CubicTo(-.65*w, -.14*h, -.58*w, -h+1, -.05*w, -h+1)
	c.CubicTo(.29*w, -h+1, .36*w, -.28*h, .74*w, 0)
	c.QuadraticTo(0, 10, -w+3, 0)
	c.SetHexColor("#FFDA85")
	c.Fill()
	for j := 0; j < 33; j++ {
		v := float64(j) / 33
		x := (1 - v) * w * .75 * math.Sin(14*float64(j))
		oval(c, []string{milk, "#E49543", "#F1B05C"}[j%3], x, -v*h, 1.9, 1.4)
	}
}

func sandCrab(c *gg.Context, x, t, filled float64) {
	peek := ease((t-6.66)/.46) * ease((7.95-t)/.32)
	if peek == 0 {
		return
	}
	y := 512 - 13*filled - 37*peek
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	for _, d := range []float64{-1, 1} {
		wave := math.Sin(9*t + d)
		for i := 0.; i < 3; i++ {
			line(c, ink, 5, d*18, 3+i*3, d*(34-4*i), 4+i*7)
		}
		bar(c, coral, 4, d*20, -3, d*37, -8+wave*4)
		oval(c, ink, d*37, -13+wave*4, 12, 10)
		oval(c, coral, d*37, -13+wave*4, 10, 8)
		dot(c, milk, d*36, -16+wave*4, 2)
	}
	oval(c, ink, 0, 0, 29, 19)
	oval(c, coral, 0, 0, 26, 16)
	oval(c, "#FF9B77", -3, -4, 18, 9)
	for _, d := range []float64{-1, 1} {
		dot(c, ink, d*10, -12, 8)
		dot(c, milk, d*10, -12, 6)
		dot(c, ink, d*10, -11, 3)
	}
	c.SetHexColor(ink)
	c.SetLineWidth(3)
	c.DrawArc(0, 0, 5, .1, pi-.1)
	c.Stroke()
}

// Each pair of scoops packs one storey. The gate precedes the two
// flanking towers, then the higher keep. Render the already built part
// at constant size, uncovering the courses as the grains settle.
func castleLanding(center float64, k int, f float64) point {
	switch k {
	case 2, 3:
		return point{center + float64(2*k-5)*61, 493 - 107*f}
	case 4, 5:
		return point{center, 426 - 49*(float64(k-4)+f)}
	}
	return point{center, 502 - 38*(float64(k)+f)}
}

func sandCastle(c *gg.Context, x, t, filled float64) {
	if filled <= 0 {
		return
	}
	oval(c, "#D28A48", x, 500, 24+75*clamp(filled/2), 11)
	sandTower(c, x, 432, 36, 104, (filled-4)*.5, false)
	sandTower(c, x-61, 493, 27, 107, filled-2, false)
	sandTower(c, x+61, 493, 27, 107, filled-3, false)
	sandTower(c, x, 502, 46, 76, filled*.5, true)
	rise := ease((t-6.68)/.46) * ease((7.97-t)/.27)
	if rise > 0 {
		y := 328 - 58*rise
		bar(c, lemon, 3, x, 328, x, y)
		wave := math.Sin(7 * t)
		shape(c, coral, 3, x, y, x+28*rise, y-4*wave*rise, x+52*rise, y+13*rise+5*wave*rise, x+28*rise, y+23*rise, x, y+25*rise)
		star(c, x+14*rise, y+11*rise, 8*rise, lemon)
		dot(c, ink, x, y, 6)
		dot(c, gold, x, y, 4)
	}
}

func sandTower(c *gg.Context, x, y, w, h, fill float64, gate bool) {
	if fill <= 0 {
		return
	}
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	level := -h * clamp(fill)
	if fill < 1 {
		c.DrawRectangle(-w-4, level, 2*w+8, -level+6)
		c.Clip()
		defer c.ResetClip()
	}
	outline := "#A85E33"
	shape(c, "#F6BD61", 3, -w, 0, -w+5, -h+12, w-5, -h+12, w, 0)
	line(c, "#D98A42", 8, w-10, -5, w-14, -h+16)
	line(c, sandLight, 4, -w+7, -5, -w+11, -h+16)
	for i := 1.; i*15 < h-20; i++ {
		u := w - 5 - i*.7
		line(c, "#EBA657", 2, -u, -i*15, u, -i*15)
		for _, d := range []float64{-1, 1} {
			a := d * (u - 6 - 5*math.Mod(i, 2))
			line(c, "#EBA657", 2, a, -i*15, a, -i*15+14)
		}
	}
	if gate {
		line(c, sandLight, 40, 0, -17, 0, -31)
		line(c, outline, 34, 0, -17, 0, -31)
		line(c, "#82412C", 28, 0, -15, 0, -31)
		for _, a := range []float64{-9, 0, 9} {
			line(c, "#E6A15D", 3, a, -35, a, -4)
		}
	} else {
		line(c, sandLight, 16, 0, -33, 0, -56)
		line(c, outline, 12, 0, -33, 0, -56)
		line(c, "#7F493A", 6, 1, -37, 1, -55)
	}
	a := w / 5
	line(c, outline, 5, -w+4, -h+21, w-4, -h+21)
	shape(c, sandLight, 3, -w, -h+19, -w, -h, -3*a, -h, -3*a, -h+8, -a, -h+8, -a, -h, a, -h, a, -h+8, 3*a, -h+8, 3*a, -h, w, -h, w, -h+19)
	line(c, sandMid, 4, -w+4, -h+15, w-4, -h+15)
	if fill < 1 {
		oval(c, sandLight, 0, level+3, w-3, 5)
	}
	for j := 0; j < 13; j++ {
		dot(c, []string{milk, "#DE9446"}[j%2], (w-4)*math.Sin(17*float64(j)), -h+25+float64(j)*2.7, 1.2)
	}
}

func buriedChest(c *gg.Context, x, t, removed float64) {
	open := ease((t-6.43)/.53) * ease((7.99-t)/.24)
	c.Push()
	c.Translate(x, 490)
	oval(c, "#AB6742", 0, 0, 70, 10)
	// The wooden lid swings up around the hinge along the back edge.
	top := -69 - 31*math.Sin(open*pi/2)
	shape(c, "#A35737", 4, -58, -39, -58, top+7, -46, top, 46, top, 58, top+7, 58, -39)
	shape(c, "#733931", 3, -49, -43, -49, top+10, 49, top+10, 49, -43)
	for _, d := range []float64{-1, 1} {
		line(c, "#EFB04C", 7, d*44, -41, d*44, top+5)
		dot(c, milk, d*44, top+9, 2)
	}
	if open > 0 {
		for j := -3; j <= 3; j++ {
			y := -32 - 21*open + 3*math.Cos(float64(j)*3)
			dot(c, ink, float64(j)*14, y, 10)
			dot(c, gold, float64(j)*14, y, 8)
			dot(c, lemon, float64(j)*14, y-2, 5)
		}
		y := -31 - 32*open
		shape(c, teal, 3, -29, y, -15, y-15, 15, y-15, 29, y, 0, y+24)
		shape(c, foam, 2, -12, y, 0, y-15, 13, y, 0, y+24)
		line(c, milk, 3, -26, y, 26, y)
	}
	shape(c, "#B9653B", 4, -61, -45, 61, -45, 56, 0, -56, 0)
	line(c, "#8E4730", 3, -54, -15, 54, -15)
	line(c, "#DF8648", 4, -55, -31, 55, -31)
	for _, d := range []float64{-1, 1} {
		line(c, ink, 15, d*45, -39, d*42, -6)
		line(c, gold, 10, d*45, -39, d*42, -6)
		dot(c, ink, d*43, -11, 2)
	}
	bar(c, gold, 5, -58, -43, 58, -43)
	shape(c, lemon, 3, -12, -47, 12, -47, 12, -24, 0, -18, -12, -24)
	dot(c, ink, 0, -36, 4)
	line(c, ink, 4, 0, -36, 0, -29)
	star(c, 17, -79, open*(9+6*math.Sin(t*13)), milk)
	for _, d := range []float64{-1, 1} {
		star(c, 72*d, -71+8*math.Sin(6*t+d), open*(13+6*math.Sin(9*t+d)), gold)
	}
	c.Pop()
	sandHeap(c, x, 499, 150-9*removed, 113-17*removed)
}
