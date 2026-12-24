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
	"slices"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// The original packs provide fallback scenery for pre-style installations.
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

// These sizes are in stage coordinates. Decode only the current scene at
// twice this resolution, once per stage, never from the frame loop.
var propSizes = map[string]image.Point{
	"mat": {560, 90}, "cord": {12, 424}, "brim": {332, 90},
	"track": {W, H}, "rail": {W, H}, "swing": {W, H}, "twins": {W, H}, "stand": {W, H},
	"trampoline": {W, H}, "meadow": {W, H}, "seat": {152, 48}, "cumulus": {360, 160},
	"beach": {W, 176}, "shore": {W, 176}, "cushion": {464, 94}, "pillow": {168, 72},
	"sling": {480, 132}, "kite": {180, 188}, "hedge": {384, 186}, "bag": {60, 60},
	"football": {72, 72}, "feather": {64, 88}, "shuttle": {64, 88},
	"train": {336, 152}, "wheel": {48, 48}, "deck": {236, 88}, "hat": {332, 164},
	"plane": {360, 144}, "wing": {360, 144},
}

var sceneProps = [SceneCount][]string{
	Slide: {"track"}, Swing: {"seat", "swing", "cord"}, Hang: {"seat", "cord"}, PushHang: {"seat", "cord"},
	SwingStand: {"seat", "stand", "cord"}, PushStand: {"seat", "stand", "cord"}, Bounce: {"trampoline", "mat"},
	Dig: {"beach", "shore"}, Castle: {"beach", "shore"}, Treasure: {"beach", "shore"},
	Kite: {"meadow", "kite"}, Hide: {"hedge"}, Garden: {"hedge"},
	NapTop: {"cushion", "pillow"}, Hammock: {"cushion", "pillow", "sling", "cord"},
	Fly: {"cumulus"}, StarTop: {"cumulus", "cord"}, Bag: {"bag"}, Football: {"football"},
	Badminton: {"shuttle"}, Jianzi: {"feather"}, StarTrain: {"train", "wheel"},
	Scoot: {"deck", "wheel"}, PaperPlane: {"plane"}, MagicHat: {"hat", "brim"},
}

func readProp(dir, name string, size image.Point) *image.RGBA {
	file := filepath.Join(dir, "cel-prop-"+name+".png")
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 2*size.X || cfg.Height != 2*size.Y {
		return nil
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	dst := image.NewRGBA(image.Rectangle{Max: size})
	xd.CatmullRom.Scale(dst, dst.Rect, src, src.Bounds(), draw.Src, nil)
	for i := 3; i < len(dst.Pix); i += 4 {
		if dst.Pix[i] >= 32 {
			return dst
		}
	}
	return nil
}

func sceneryDirs(active []string) []string {
	if os.Getenv("PANEPALS_PROP_DIR") != "" {
		return propDirs()
	}
	// A mixed pair may have just one replacement pack. Prefer it even
	// when the original character was the first to start playing.
	var dirs []string
	for _, dir := range active {
		if realFolder(dir) && filepath.Base(filepath.Dir(filepath.Dir(dir))) == "Styles" {
			dirs = append(dirs, dir)
		}
	}
	for _, dir := range append(slices.Clone(active), propDirs()...) {
		if !slices.Contains(dirs, dir) && realFolder(dir) {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

func (s *Stage) loadProps(active []string) {
	if s.Kind < 0 || s.Kind >= SceneCount {
		return
	}
	names := sceneProps[s.Kind]
	if s.Kind == Swing && s.alternate {
		names = []string{"seat", "twins", "cord"}
	}
	if s.secondExit != 0 {
		names = slices.Concat(names, sceneProps[s.secondExit])
	}
	if len(names) == 0 {
		return
	}
	s.props = make(map[string]*image.RGBA)
	dirs := sceneryDirs(active)
	// Front and back must come from the same drawing, even if a layer
	// is missing or corrupt. Never mix two sets of occlusion geometry.
	for _, name := range names {
		if s.props[name] != nil {
			continue
		}
		pair := ""
		if name == "track" {
			pair = "rail"
		} else if name == "plane" {
			pair = "wing"
		}
		for _, dir := range dirs {
			layer := readProp(dir, name, propSizes[name])
			if layer == nil {
				continue
			}
			if pair != "" {
				front := readProp(dir, pair, propSizes[pair])
				if front == nil {
					continue
				}
				s.props[pair] = front
			}
			s.props[name] = layer
			break
		}
	}
}

func (s *Stage) prop(c *gg.Context, name string, x, y int) bool {
	if im := s.props[name]; im != nil {
		c.DrawImage(im, x, y)
		return true
	}
	return false
}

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
func (s *Stage) cloudRider(c *gg.Context, im *image.RGBA, at point, z, d, load float64) {
	c.Push()
	c.Translate(at.x, at.y)
	c.Scale(1, 1-.07*load)
	s.prop(c, "cumulus", -180, -48)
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
	if im == nil {
		return
	}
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

// Attach each section to its own two moving contacts (pivot, hand, seat).
func (s *Stage) drawCord(c *gg.Context, a, b point) bool {
	cord := s.props["cord"]
	if cord == nil {
		return false
	}
	dx, dy := b.x-a.x, b.y-a.y
	length := math.Hypot(dx, dy)
	if length > 0 {
		c.Push()
		c.Translate(a.x, a.y)
		c.Rotate(math.Atan2(-dx, dy))
		c.Scale(1, length/float64(cord.Rect.Dy()))
		c.DrawImage(cord, -cord.Rect.Dx()/2, 0)
		c.Pop()
	}
	return true
}
