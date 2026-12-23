package play

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/webp"
)

func testCast() Cast {
	c := make(Cast, 2)
	for i := range c {
		im := image.NewRGBA(image.Rect(0, 0, 48, 52))
		col := color.RGBA{255, 0, 255, 255}
		if i == 1 {
			col = color.RGBA{0, 255, 0, 255}
		}
		draw.Draw(im, image.Rect(8, 4, 40, 49), image.NewUniform(col), image.Point{}, draw.Src)
		for j := 0; j < 24; j++ {
			c[i][j] = im
		}
	}
	return c
}
func TestSizes(t *testing.T) {
	for _, x := range [][4]int{{0, 3840, 2160, 448}, {0, 2560, 1600, 320}, {0, 1920, 1080, 182}, {1024, 3840, 2160, 1024}, {1024, 1280, 720, 680}, {-20, 1920, 1080, 182}} {
		if Height(x[0], x[1], x[2]) != x[3] {
			t.Fatal(x)
		}
	}
}
func TestStage(t *testing.T) {
	c := testCast()
	for n := 1; n <= 2; n++ {
		for k := 0; k < Hide; k++ {
			s := New(k, c[:n])
			var prev []byte
			for _, u := range []float64{0, .78, 1.065, 2.6, 3.3, s.Duration() - .2} {
				f := s.Frame(u)
				if f.Bounds() != image.Rect(0, 0, W, H) || f.Pix[3] != 0 {
					t.Fatal(k, u)
				}
				a, b := 0, 0
				for j := 0; j < len(f.Pix); j += 4 {
					if f.Pix[j] == 255 && f.Pix[j+1] == 0 && f.Pix[j+2] == 255 {
						a++
					}
					if f.Pix[j] == 0 && f.Pix[j+1] == 255 && f.Pix[j+2] == 0 {
						b++
					}
				}
				if a < 500 || n == 2 && b < 500 || n == 1 && b > 0 {
					t.Fatal(n, k, u, a, b)
				}
				if u == .78 && bytes.Equal(prev, f.Pix) {
					t.Fatal("static", k)
				}
				prev = f.Pix
			}
		}
	}
}
func TestPair(t *testing.T) {
	c := testCast()
	root := t.TempDir()
	if _, err := Export(c[:1], root, false); err == nil {
		t.Fatal("one actor")
	}
	p, e := Export(c, root, false)
	if e != nil {
		t.Fatal(e)
	}
	other, e := Export(c, root, true)
	if e != nil || other != p+".codex-pet" {
		t.Fatal(other, e)
	}
	data, _ := os.ReadFile(filepath.Join(p, "spritesheet.webp"))
	im, e := webp.Decode(bytes.NewReader(data))
	if e != nil || im.Bounds() != image.Rect(0, 0, 1536, 1872) {
		t.Fatal(e)
	}
	meta := filepath.Join(p, "pet.json")
	m, _ := os.ReadFile(meta)
	var info struct {
		ID         string
		Animations map[string]any
	}
	if json.Unmarshal(m, &info) != nil || info.ID != filepath.Base(p) || len(info.Animations) != 9 {
		t.Fatal("invalid manifest")
	}
	if again, e := Export(c, root, false); e != nil || again != p {
		t.Fatal(e)
	}
	os.WriteFile(meta, []byte("existing"), 0600)
	if _, e := Export(c, root, false); e == nil {
		t.Fatal("overwrote manifest")
	}
}

func TestTossContacts(t *testing.T) {
	for _, solo := range []bool{false, true} {
		for j := 0; j < 4; j++ {
			from, to := j%2, 1-j%2
			if solo {
				from, to = 0, 0
			}
			start := float64(j) * tossPeriod
			for _, event := range []struct {
				at     float64
				player int
			}{{start + release, from}, {start + catchTime, to}} {
				wrist := bagPoint(event.player, event.at, solo)
				for _, offset := range []float64{-.0001, 0, .0001} {
					p, _ := flight(event.at+offset, solo)
					if math.Hypot(p.x-wrist.x, p.y-wrist.y) > .2 {
						t.Fatalf("lost wrist at %f: %v vs %v", event.at, p, wrist)
					}
				}
			}
			a, _ := flight(start+release, solo)
			b, _ := flight(start+catchTime, solo)
			top, _ := flight(start+(release+catchTime)/2, solo)
			if top.y < 30 || top.y > min(a.y, b.y)-100 || !solo && math.Abs(b.x-a.x) < 240 {
				t.Fatal("invalid arc", a, top, b)
			}
		}
	}
}

func TestRandomAccess(t *testing.T) {
	for k := 0; k < SceneCount; k++ {
		s := New(k, testCast())
		before := s.Frame(1.15)
		s.Frame(2.4)
		if !bytes.Equal(before.Pix, s.Frame(1.15).Pix) {
			t.Fatal("frame depends on playback order", k)
		}
	}
}

func TestOcclusionAndDeparture(t *testing.T) {
	cast := testCast()
	count := func(f *image.RGBA, who int) int {
		n := 0
		for j := 0; j < len(f.Pix); j += 4 {
			if f.Pix[j+who] == 255 && f.Pix[j+1-who] == 0 && f.Pix[j+2] == f.Pix[j] {
				n++
			}
		}
		return n
	}
	for n := 1; n <= 2; n++ {
		for k := Hide; k < SceneCount; k++ {
			s := New(k, cast[:n])
			for i := 0; i < n; i++ {
				switch k {
				case Hide, PeekLeft, PeekRight, InsideLeft, InsideRight:
					shift := float64(i) * 3.57
					if k == Hide {
						shift = float64(i) * 4
					}
					a := count(s.Frame(math.Mod(10.28-shift, 8)), i)
					b := count(s.Frame(math.Mod(11.22-shift, 8)), i)
					if b < 1500 || a*2 > b {
						t.Fatal("peek", k, n, i, a, b)
					}
				case Fly, Scoot, Garden, PaperPlane, SoapBubble, StarTrain, MagicHat:
					if count(s.Frame(.3), i) < 1500 || count(s.Frame(s.Duration()-.05), i) > 0 {
						t.Fatal("departure", k, n, i)
					}
				default:
					if count(s.Frame(.41), i) < 1000 {
						t.Fatal("missing", k, n, i)
					}
				}
			}
		}
	}
}
func TestSnapAndShuffle(t *testing.T) {
	work := image.Rect(-1920, 0, 0, 1080)
	r := image.Rect(-1450, 224, -340, 834)
	for k := PeekLeft; k <= Hang; k++ {
		for _, v := range []float64{0, .5, 1} {
			x := DockFrame(k, r, work, 368, v)
			if x.Empty() || !x.In(work) || x.Overlaps(r) || !DockFrame(k, work, work, 368, v).Empty() {
				t.Fatal(k, x)
			}
			_, delta := Distance(k, r, x, x.Min)
			if delta != 0 {
				t.Fatal("not flush", x)
			}
		}
	}
	var deck Deck
	prev := -1
	for i := 0; i < 20; i++ {
		seen := map[int]bool{}
		for j := 0; j < PeekLeft; j++ {
			k := deck.Draw(0, PeekLeft)
			if seen[k] || prev == k || k < 0 || k >= PeekLeft {
				t.Fatal(k)
			}
			prev = k
			seen[k] = true
		}
	}
}

// The blue mark on the right of the source sprite represents its nose.
// It must be closer to the host than the red mark on either rim.
func TestPeekFacesWindow(t *testing.T) {
	sprite := image.NewRGBA(image.Rect(0, 0, 384, 416))
	draw.Draw(sprite, image.Rect(145, 95, 165, 115), image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	draw.Draw(sprite, image.Rect(219, 95, 239, 115), image.NewUniform(color.RGBA{0, 0, 255, 255}), image.Point{}, draw.Src)
	var f Frames
	for i := 0; i < 24; i++ {
		f[i] = sprite
	}
	for _, extended := range []bool{false, true} {
		if extended {
			f[Scoop], f[Scoop+10] = sprite, sprite
		}
		for _, kind := range []int{PeekLeft, PeekRight} {
			for _, peak := range []float64{1.03, 3.23, 6.32} {
				im := image.NewRGBA(image.Rect(0, 0, W, H))
				(&Stage{Kind: kind, Cast: Cast{f}}).peek(im, peak)
				back, nose := W, W
				for i := 0; i < len(im.Pix); i += 4 {
					x := i / 4 % W
					if kind == PeekLeft {
						x = W - 1 - x
					}
					if im.Pix[i] > 128 {
						back = min(back, x)
					}
					if im.Pix[i+2] > 128 {
						nose = min(nose, x)
					}
				}
				if nose >= back || back >= W/2 {
					t.Fatalf("extended=%v rim=%d peak=%g distances nose=%d back=%d", extended, kind, peak, nose, back)
				}
			}
		}
	}
}
