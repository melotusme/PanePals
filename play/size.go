package play

// The automatic preset follows screen resolution. A numeric preset stays in physical pixels.
var Heights = []int{0, 124, 156, 182, 208, 256, 320, 384, 448, 512, 576, 640, 768, 896, 1024}

func Height(preset, w, h int) int {
	n := 182
	if w >= 3400 || h >= 2000 {
		n = 448
	} else if w >= 2450 || h >= 1380 {
		n = 320
	}
	for _, v := range Heights {
		if preset == v && v != 0 {
			n = v
		}
	}
	return min(n, max(64, h-40), max(64, (w-40)*208/192))
}
