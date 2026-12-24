package play

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"

	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

// Each optional sheet is a strip of eight complete, independently drawn
// poses, four per row. Keys are a closed set, never paths supplied by a pack.
var celKeys = [...]string{
	"swing", "push", "climb", "slide", "ridewalk", "jump", "sand", "kite", "kitehelp",
	"tai-a", "tai-b", "baji", "baji-b", "fly", "scoot", "garden", "hide", "peek", "sleep",
	"throw", "catch", "badminton", "overhead", "feather", "football", "outer", "hammock", "windup", "tai-c", "tai-d", "castle", "treasure", "greet", "forehead", "steps", "stride", "idle",
}

const firstCel = FormB + 12

var sceneSheets = [SceneCount][]string{
	PushHang: {"swing", "push"}, PushStand: {"swing", "push"},
	StarLeft: {"peek", "outer", "ridewalk"}, StarRight: {"peek", "outer", "ridewalk"},
	StarTop: {"kitehelp", "catch"}, StarBottom: {"jump", "forehead"},
	HighFive: {"greet"}, Forehead: {"forehead"},
	Swing: {"swing", "push"}, Slide: {"climb", "slide", "ridewalk"}, Bounce: {"jump"},
	Dig: {"sand"}, Castle: {"sand", "castle"}, Treasure: {"sand", "treasure"}, Kite: {"kite", "kitehelp"},
	Bag: {"throw", "catch", "windup"}, Hide: {"hide"}, Taiji: {"tai-a", "tai-b", "tai-c", "tai-d"}, Baji: {"baji", "baji-b"},
	PeekLeft: {"outer"}, PeekRight: {"outer"}, InsideLeft: {"peek"}, InsideRight: {"peek"},
	NapTop: {"sleep"}, Hammock: {"hammock"}, Hang: {"swing"}, SwingStand: {"swing"},
	Fly: {"fly"}, Scoot: {"scoot"}, Garden: {"garden"},
	PaperPlane: {"slide"}, SoapBubble: {"hide"}, StarTrain: {"fly"}, MagicHat: {"garden"},
	Badminton: {"badminton", "overhead"}, Jianzi: {"feather"}, Football: {"football"},
}

func celBase(key string) int {
	i := slices.Index(celKeys[:], key)
	if i < 0 {
		panic("unknown cel key: " + key)
	}
	return firstCel + 8*i
}

// Crop transparent margins once, never bend or resample any part of a
// figure independently. Alignments in the exposure sheets refer to this box.
func cropCel(src image.Image, area image.Rectangle) *image.RGBA {
	im := image.NewRGBA(image.Rectangle{Max: area.Size()})
	draw.Draw(im, im.Rect, src, area.Min, draw.Src)
	r := image.Rectangle{Min: area.Size()}
	for y := 0; y < im.Rect.Dy(); y++ {
		for x := 0; x < im.Rect.Dx(); x++ {
			j := y*im.Stride + x*4
			if im.Pix[j+3] < 32 {
				clear(im.Pix[j : j+4])
				continue
			}
			r.Min.X = min(r.Min.X, x)
			r.Min.Y = min(r.Min.Y, y)
			r.Max.X = max(r.Max.X, x+1)
			r.Max.Y = max(r.Max.Y, y+1)
		}
	}
	if r.Empty() {
		return nil
	}
	out := image.NewRGBA(image.Rectangle{Max: r.Size()})
	draw.Draw(out, out.Rect, im, r.Min, draw.Src)
	return out
}

func scaledCel(cell *image.RGBA, z float64) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, max(1, int(z*float64(cell.Rect.Dx())+.5)), max(1, int(z*float64(cell.Rect.Dy())+.5))))
	xd.CatmullRom.Scale(out, out.Rect, cell, cell.Rect, draw.Src, nil)
	return out
}

func (f *Frames) loadCels(dir string, kind int) {
	keys := celKeys[:]
	if kind >= 0 {
		if kind >= len(sceneSheets) {
			return
		}
		keys = sceneSheets[kind]
		if kind == Slide {
			// Load the two optional sequences together, without synthesizing
			// them from walk cels when a pack only has the classic climb.
			keys = slices.Concat(keys, []string{"steps", "stride"})
		}
		switch kind {
		case Slide, Bounce, Swing, PushHang, PushStand:
			keys = slices.Concat(keys, []string{"idle"})
		}
	}
	for _, key := range keys {
		path := filepath.Join(dir, "cel-"+key+".png")
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
			continue
		}
		buf, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(buf))
		if err != nil || cfg.Width < 384 || cfg.Width > 2048 || cfg.Width%4 != 0 || cfg.Height*2 != cfg.Width {
			continue
		}
		sheet, err := png.Decode(bytes.NewReader(buf))
		if err != nil {
			continue
		}
		size := cfg.Width / 4
		var row [8]image.Image
		for n := range row {
			x, y := (n%4)*size, (n/4)*size
			frame := cropCel(sheet, image.Rect(x, y, x+size, y+size))
			if frame == nil || frame.Rect.Dy() < size/10 || frame.Rect.Dx() < size/10 {
				break
			}
			// Contact marks are measured on a 384px cell. Preserve the
			// original scale within that cell even for higher-density packs.
			if size != 384 {
				frame = scaledCel(frame, 384./float64(size))
			}
			row[n] = frame
		}
		if row[7] != nil {
			copy(f[celBase(key):], row[:])
		}
	}
}
func (s *Stage) cel(i int, key string, n int) *image.RGBA {
	im, _ := s.Cast[i][celBase(key)+n].(*image.RGBA)
	if s.highlight != 0 && im != nil {
		out := image.NewRGBA(im.Bounds())
		draw.Draw(out, out.Rect, im, im.Rect.Min, draw.Src)
		Highlight(out, s.highlight)
		return out
	}
	return im
}

// Highlight operates on premultiplied colour, before scenery is composited.
// Keep the original alpha, including the antialiasing around hair and clothing.
func Highlight(im *image.RGBA, amount uint8) {
	for y := im.Rect.Min.Y; y < im.Rect.Max.Y; y++ {
		start := im.PixOffset(im.Rect.Min.X, y)
		row := im.Pix[start : start+4*im.Rect.Dx()]
		for i := 0; i < len(row); i += 4 {
			a := int(row[i+3])
			for k := 0; k < 3; k++ {
				v := int(row[i+k])
				row[i+k] = uint8(v + ((a-v)*int(amount)+127)/255)
			}
		}
	}
}

func (s *Stage) hasCels() bool {
	if s.Kind < 0 || s.Kind >= SceneCount || len(s.Cast) == 0 || len(sceneSheets[s.Kind]) == 0 {
		return false
	}
	for i := range s.Cast {
		for _, key := range sceneSheets[s.actorKind(i)] {
			for n := 0; n < 8; n++ {
				if s.cel(i, key, n) == nil {
					return false
				}
			}
		}
	}
	return true
}
func drawCel(c *gg.Context, im image.Image, x, y, height, d float64) {
	if im == nil || height <= 0 {
		return
	}
	z := height / float64(im.Bounds().Dy())
	c.Push()
	defer c.Pop()
	c.Translate(x, y)
	c.Scale(d*z, z)
	c.DrawImageAnchored(im, 0, 0, .5, 1)
}

// A pack with only the original 24 drawings still plays with whole poses.
// Never synthesize a body from the artwork of an unfamiliar character.
// Cache per stage, leaving the shared pack and the daily slots untouched.
var basicCels = map[string][8]int{
	"greet": {9, 10, 15, 3, 16, 4, 8, 2}, "forehead": {9, 10, 11, 12, 2, 17, 15, 8},
	"ridewalk": {9, 10, 11, 12, 13, 14, 9, 10}, "climb": {9, 10, 11, 12, 13, 14, 10, 11}, "slide": {16, 15, 0, 2, 3, 4, 2, 0},
	"swing": {0, 2, 3, 4, 2, 8, 1, 0}, "push": {9, 10, 11, 16, 16, 14, 13, 10}, "jump": {15, 16, 17, 16, 17, 16, 15, 16},
	"castle": {0, 21, 22, 0, 3, 4, 2, 0}, "treasure": {21, 22, 0, 2, 3, 4, 2, 0}, "sand": {0, 21, 22, 21, 22, 3, 4, 0}, "kite": {9, 10, 11, 12, 13, 14, 16, 9}, "kitehelp": {16, 17, 16, 4, 16, 17, 16, 16},
	"hide": {0, 3, 19, 20, 19, 20, 2, 8}, "peek": {0, 10, 18, 3, 4, 2, 3, 4}, "outer": {9, 10, 3, 20, 4, 5, 3, 4},
	"sleep": {0, 6, 1, 7, 7, 7, 6, 0}, "hammock": {0, 6, 1, 7, 7, 7, 6, 0},
	"throw": {0, 12, 13, 14, 10, 11, 16, 9}, "catch": {9, 12, 16, 17, 16, 15, 8, 0}, "windup": {10, 11, 12, 13, 14, 9, 10, 11},
	"feather": {9, 10, 11, 13, 14, 11, 13, 9}, "football": {9, 10, 11, 13, 14, 12, 9, 10}, "overhead": {10, 12, 14, 16, 17, 16, 10, 9}, "badminton": {9, 10, 12, 14, 16, 17, 16, 9},
	"tai-a": {0, 1, 3, 4, 3, 0, 4, 3}, "tai-b": {3, 4, 3, 0, 2, 3, 4, 0}, "tai-c": {0, 3, 4, 3, 4, 3, 2, 0}, "tai-d": {0, 1, 0, 3, 4, 3, 2, 0},
	"baji-b": {0, 10, 11, 10, 14, 12, 9, 0}, "baji": {9, 10, 11, 12, 13, 14, 16, 17}, "fly": {16, 15, 15, 16, 17, 16, 17, 16}, "scoot": {9, 10, 11, 12, 13, 14, 9, 10}, "garden": {3, 4, 3, 18, 19, 20, 19, 7},
}

// Previous 4x3 packs can supply intact drawings for these roles too.
// The new sheets always take priority, independently for each player.
var legacyCels = map[string]struct {
	base     int
	sequence [8]int
}{
	"scoot":   {PushOff, [8]int{0, 1, 2, 4, 6, 8, 10, 11}},
	"climb":   {Climb, [8]int{0, 1, 2, 0, 1, 2, 0, 3}},
	"slide":   {Climb, [8]int{3, 3, 4, 4, 5, 5, 6, 7}},
	"sand":    {Scoop, [8]int{0, 0, 0, 1, 1, 1, 2, 0}},
	"kite":    {Scoop, [8]int{8, 9, 9, 10, 10, 9, 8, 9}},
	"sleep":   {Scoop, [8]int{11, 11, 11, 11, 11, 11, 11, 11}},
	"hammock": {Scoop, [8]int{11, 11, 11, 11, 11, 11, 11, 11}},
	"baji":    {HorseStance, [8]int{0, 1, 2, 3, 4, 5, 7, 9}},
	"baji-b":  {HorseStance, [8]int{0, 1, 6, 8, 5, 7, 10, 11}},
	"tai-a":   {FormA, [8]int{0, 1, 2, 3, 4, 5, 6, 7}},
	"tai-b":   {FormB, [8]int{6, 7, 8, 9, 8, 9, 10, 11}},
	"tai-c":   {FormB, [8]int{0, 1, 2, 3, 4, 5, 6, 7}},
	"tai-d":   {FormA, [8]int{6, 7, 8, 9, 8, 9, 10, 11}},
}

func (s *Stage) completeCels() {
	if s.Kind < 0 || s.Kind >= SceneCount {
		return
	}
	s.Cast = slices.Clone(s.Cast)
	for i := range s.Cast {
		f := &s.Cast[i]
		cache := make(map[int]*image.RGBA)
		for _, key := range sceneSheets[s.actorKind(i)] {
			for n, slot := range basicCels[key] {
				if s.cel(i, key, n) != nil {
					continue
				}
				if old, ok := legacyCels[key]; ok {
					k := old.base + old.sequence[n]
					if (old.base == FormA || old.base == FormB) && f[k] == nil {
						k = CloudHands + old.sequence[n]
					}
					if f[k] != nil {
						slot = k
					}
				}
				if cache[slot] == nil {
					src := f[slot]
					if src == nil {
						src = f[0]
					}
					var cell *image.RGBA
					if src != nil {
						cell = cropCel(src, src.Bounds())
					}
					if cell == nil {
						cell = image.NewRGBA(image.Rect(0, 0, 1, 1))
					}
					z := 288. / float64(max(cell.Rect.Dx(), cell.Rect.Dy()))
					cache[slot] = scaledCel(cell, z)
				}
				f[celBase(key)+n] = cache[slot]
			}
		}
	}
}
