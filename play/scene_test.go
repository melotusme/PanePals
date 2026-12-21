package play

import (
	"bytes"
	"encoding/json"
	"golang.org/x/image/webp"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"testing"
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
		for j := range c[i] {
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
		for k := 0; k <= Bounce; k++ {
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
