package play

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	xd "golang.org/x/image/draw"
)

// The first 24 slots retain the original pack format. Each 4x3 sheet
// can be installed independently. Motion anchors use a 362-unit cell.
const (
	Climb       = 24
	Scoop       = 36
	PushOff     = 48
	CloudHands  = 60
	HorseStance = 72
	FormA       = 84
	FormB       = 96
)

type Frames [firstCel + len(celKeys)*8]image.Image
type Cast []Frames

// A short-lived renderer needs only the sheets for its own scene.
func usesSheet(kind, base int) bool {
	switch kind {
	case Taiji:
		return base == CloudHands || base == FormA || base == FormB
	case Baji:
		return base == HorseStance
	case Scoot:
		return base == PushOff
	case Slide, Bag, Badminton, Jianzi, Football:
		return base == Climb
	case Fly, Swing, Bounce, Hang, SwingStand, PeekLeft, PeekRight, InsideLeft, InsideRight:
		return base == Climb || base == Scoop
	default:
		return base == Scoop
	}
}
func (f *Frames) LoadExtras(dir string) { f.loadExtras(dir, -1) }
func (f *Frames) loadExtras(dir string, kind int) {
	f.loadCels(dir, kind)
	if kind >= 0 && kind < SceneCount {
		complete := true
		for _, key := range sceneSheets[kind] {
			if f[celBase(key)] == nil {
				complete = false
				break
			}
		}
		if complete {
			return
		}
	}
	for i, name := range []string{"slide.png", "play.png", "scoot.png", "taiji.png", "baji.png", "taiji-a.png", "taiji-b.png"} {
		if kind >= 0 && !usesSheet(kind, Climb+i*12) {
			continue
		}
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 12<<20 {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width < 512 || cfg.Width > 3072 || cfg.Width%4 != 0 || cfg.Width/4*3 != cfg.Height {
			continue
		}
		src, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			continue
		}
		size := cfg.Width / 4
		var cells [12]image.Image
		for k := range cells {
			x, y := k%4*size, k/4*size
			cell := image.NewRGBA(image.Rect(0, 0, 384, 416))
			xd.BiLinear.Scale(cell, image.Rect(11, 36, 373, 398), src, image.Rect(x, y, x+size, y+size), draw.Src, nil)
			// Very low-alpha colour noise outside the painted silhouette would
			// otherwise pick up window hit tests on a transparent desktop.
			for j := 0; j < len(cell.Pix); j += 4 {
				if cell.Pix[j+3] < 37 {
					clear(cell.Pix[j : j+4])
				}
			}
			cells[k] = cell
		}
		copy(f[Climb+i*12:], cells[:])
	}
}

// Pin a point in a square pose cell to the corresponding world contact.
func pinned(x, y, h, dir, tilt, ax, ay float64) pose {
	p := pose{height: h, dir: dir, tilt: tilt}
	a := p.local(ax-181, ay-362)
	p.foot = point{x - a.x, y - a.y}
	return p
}
func (p pose) mark(x, y float64) point { return p.local(x-181, y-362) }

// Sample an opaque contact inside a known part of the atlas. This accounts
// for small differences in hand width and leg length between costumes.
func edge(im image.Image, x0, y0, x1, y1 int, right bool, fallback point) point {
	src, ok := im.(*image.RGBA)
	if !ok || src.Rect != image.Rect(0, 0, 384, 416) {
		return fallback
	}
	if right {
		for x := x1 - 1; x >= x0; x-- {
			sum, count := 0, 0
			for y := y0; y < y1; y++ {
				if src.RGBAAt(x+11, y+36).A > 135 {
					sum += y
					count++
				}
			}
			if count >= 4 {
				return point{float64(x), float64(sum / count)}
			}
		}
	} else {
		for y := y1 - 1; y >= y0; y-- {
			sum, count := 0, 0
			for x := x0; x < x1; x++ {
				if src.RGBAAt(x+11, y+36).A > 135 {
					sum += x
					count++
				}
			}
			if count >= 4 {
				return point{float64(sum / count), float64(y)}
			}
		}
	}
	return fallback
}
