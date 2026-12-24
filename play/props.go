package play

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// All local styles share the base packs' scene layers.
func propDirs() []string {
	if dir := os.Getenv("PANEPALS_PROP_DIR"); dir != "" {
		if filepath.IsAbs(dir) && realFolder(dir) {
			return []string{dir}
		}
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	root := filepath.Join(home, ".local", "share", "panepals", "Packs")
	switch runtime.GOOS {
	case "darwin":
		root = filepath.Join(home, "Library", "Application Support", "PanePals", "Packs")
	case "windows":
		root = filepath.Join(os.Getenv("LOCALAPPDATA"), "PanePals", "Packs")
	}
	if !filepath.IsAbs(root) || !realFolder(root) {
		return nil
	}
	entries, _ := os.ReadDir(root)
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	return dirs
}

func propLayer(name string, w, h int) func() *image.RGBA {
	return sync.OnceValue(func() *image.RGBA {
		dst := image.NewRGBA(image.Rect(0, 0, w/2, h/2))
		for _, dir := range propDirs() {
			file := filepath.Join(dir, "cel-prop-"+name+".png")
			info, err := os.Lstat(file)
			if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != w || cfg.Height != h {
				continue
			}
			src, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				continue
			}
			xd.CatmullRom.Scale(dst, dst.Rect, src, src.Bounds(), draw.Src, nil)
			break
		}
		return dst
	})
}

var (
	cumulus    = propLayer("cumulus", 720, 320)
	board      = propLayer("seat", 304, 96)
	cushion    = propLayer("cushion", 928, 188)
	trampoline = propLayer("trampoline", 1728, 1152)
	beach      = propLayer("beach", 1728, 352)
	pillow     = propLayer("pillow", 336, 144)
)

// Scan up to the first opaque band under the requested part of the cel.
// Coordinates are relative to bottom centre. Use the centre of the patch,
// not a single antialiased pixel at the end of a toe.
func solePatch(im *image.RGBA, left, right float64) (point, float64) {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	lo, hi := int(float64(w)*left), int(float64(w)*right)
	a, b, base := hi, lo, 0
	for y := h - 1; y >= h/2; y-- {
		if base > 0 && y < base-max(1, h/60) {
			break
		}
		for x := lo; x < hi; x++ {
			if im.Pix[y*im.Stride+4*x+3] >= 128 {
				base = max(base, y+1)
				a, b = min(a, x), max(b, x+1)
			}
		}
	}
	if b <= a {
		return point{}, 0
	}
	return point{.5 * float64(a+b-w), float64(base - h)}, float64(b - a)
}

// A low side light on the two shoes moves with their individual soles.
// A raised foot casts no hard contact shadow. Keep a broad soft penumbra
// beneath the rider where the two patches meet.
func cloudRider(c *gg.Context, im *image.RGBA, at point, z, d, load float64) {
	c.Push()
	c.Translate(at.x, at.y)
	c.Scale(1, 1-.07*load)
	c.DrawImage(cumulus(), -180, -48)
	c.Pop()
	center := celSoleOffset(im)
	// Keep the full silhouette inside the shared width of a cloud,
	// even when a custom drawing has both feet at its far edge.
	room := max(0, 180-z*float64(im.Rect.Dx())/2)
	cx := at.x - d*min(room, max(-room, z*center))
	contact(c, at.add(point{0, 2}), 81, 12, 0, .24+.12*load)
	w := float64(im.Rect.Dx())
	middle := clamp(.5 + center/w)
	for _, band := range [][2]float64{{0, middle}, {middle, 1}} {
		p, width := solePatch(im, band[0], band[1])
		if width == 0 || -p.y*z > 16 {
			continue
		}
		spot := point{cx + d*z*p.x, at.y + z*p.y}
		radius := min(39, max(12, width*z*.72))
		contact(c, spot, radius+6, 6, 0, .53)
		contact(c, spot, radius, 3, 0, .78)
	}
	drawCel(c, im, cx, at.y, z*float64(im.Rect.Dy()), d)
}

func paddedSurface(c *gg.Context, im *image.RGBA, x, y, scale, origin float64) {
	c.Push()
	c.Translate(x, y-origin)
	c.Scale(scale, 1)
	c.DrawImageAnchored(im, 0, 0, .5, 0)
	c.Pop()
}

func ggColor(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

// Shade round supports across their diameter, including sloping tubes.
func tube(c *gg.Context, x, y, a, b, width float64, dark, mid, light uint32) {
	angle := math.Atan2(b-y, a-x)
	nx, ny := -math.Sin(angle), math.Cos(angle)
	if nx+ny > 0 {
		nx, ny = -nx, -ny
	}
	nx, ny = nx*width/2, ny*width/2
	// gg samples gradients in device space, including mirrored riders.
	x0, y0 := c.TransformPoint(x-nx, y-ny)
	x1, y1 := c.TransformPoint(x+nx, y+ny)
	g := gg.NewLinearGradient(x0, y0, x1, y1)
	g.AddColorStop(0, ggColor(dark))
	g.AddColorStop(.45, ggColor(mid))
	g.AddColorStop(.78, ggColor(light))
	g.AddColorStop(1, ggColor(mid))
	c.SetStrokeStyle(g)
	c.SetLineWidth(width)
	c.DrawLine(x, y, a, b)
	c.Stroke()
}
