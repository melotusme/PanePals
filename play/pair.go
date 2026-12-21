package play

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/HugoSmits86/nativewebp"
	"github.com/fogleman/gg"
	xd "golang.org/x/image/draw"
)

func Load(dir string) (set [24]image.Image, err error) {
	for n := range set {
		path := filepath.Join(dir, strconv.Itoa(n)+".png")
		info, e := os.Lstat(path)
		if e != nil || !info.Mode().IsRegular() || info.Size() > 16<<20 {
			return set, fmt.Errorf("invalid frame %d", n)
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return set, e
		}
		cfg, e := png.DecodeConfig(bytes.NewReader(data))
		if e != nil || cfg.Width > 1024 || cfg.Height > 1024 {
			return set, fmt.Errorf("invalid dimensions")
		}
		set[n], e = png.Decode(bytes.NewReader(data))
		if e != nil {
			return set, e
		}
	}
	return set, nil
}

var rowNames = []string{"idle", "running-right", "running-left", "waving", "jumping", "failed", "waiting", "running", "review"}
var poses = [][]int{
	{0, 1, 0, 2, 0, 0}, {9, 10, 11, 12, 13, 14, 10, 12}, {9, 10, 11, 12, 13, 14, 10, 12}, {3, 4, 3, 4},
	{15, 16, 17, 16, 15}, {18, 19, 20, 19, 20, 20, 19, 18}, {0, 1, 0, 5, 5, 0}, {9, 10, 11, 12, 13, 14}, {21, 22, 21, 22, 23, 23},
}

// Each host state is a short independent loop. Keep the body centres
// stable, and let the second player answer a gesture one beat later.
func (cast Cast) cell(cell *image.RGBA, row, col, n int, seq []int) {
	if row == 4 {
		rise := [...]float64{0, .64, 1, .71, 0}[col]
		bend := [...]float64{.78, 0, 0, 0, .55}[col]
		sway := [...]float64{0, .051, 0, -.044, 0}[col]
		duet(cell, cast, point{192, 364 - 105*rise}, 229, bend, sway, .083*rise)
		return
	}
	for i, f := range cast {
		d := 1. - 2*float64(i)
		phase := float64(col-i) * 2 * pi / float64(len(seq))
		p := pose{foot: point{192 - 89*d, 326}, dir: d, height: 250, tilt: .035 * math.Sin(phase), nod: .048 * math.Sin(phase-.9)}
		poseID := n
		switch row {
		case 0:
			poseID = seq[(col+len(seq)-i)%len(seq)]
			p.tilt += .047 * beat(float64(col-i), 0, 3, 5)
		case 1, 2, 7:
			poseID = seq[(col+i*2)%len(seq)]
			p.dir = 1
			if row == 2 {
				p.dir = -1
			}
			p.foot.y -= [...]float64{10, 0, 16, 10, 0, 16}[poseID-9]
			p.tilt += .048
		case 3:
			// Both inner hands reach the same point on the high five.
			p.dir = -d
			poseID = [2][4]int{{3, 4, 4, 3}, {3, 3, 4, 4}}[i][col]
			p.tilt = [...]float64{.034, -.046, -.093, .012}[col]
			p.foot.x += d * [...]float64{0, 4, 11, 3}[col]
		case 5, 6, 8:
			poseID = seq[(col+len(seq)-i)%len(seq)]
			p.tilt += .04
			if row == 8 {
				p.nod += .07 * math.Cos(phase*2)
			}
		}
		p.paint(cell, f[poseID])
	}
	if row == 3 && col == 2 {
		star(gg.NewContextForRGBA(cell), 192, 149, 17, gold)
	}
}

func (cast Cast) Sheet() *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, 1536, 1872))
	for row, seq := range poses {
		for col, n := range seq {
			cell := image.NewRGBA(image.Rect(0, 0, 384, 416))
			cast.cell(cell, row, col, n, seq)
			dst := image.Rect(col*192, row*208, col*192+192, row*208+208)
			xd.CatmullRom.Scale(sheet, dst, cell, cell.Bounds(), draw.Src, nil)
		}
	}
	return sheet
}

// Content-addressed IDs keep the two originals and any other pair untouched.
func Export(cast Cast, root string, orca bool) (string, error) {
	if len(cast) != 2 {
		return "", fmt.Errorf("请显示两个形象")
	}
	var buf bytes.Buffer
	if err := nativewebp.Encode(&buf, cast.Sheet(), nil); err != nil {
		return "", err
	}
	hash := sha256.Sum256(buf.Bytes())
	id := fmt.Sprintf("duo-%x", hash[:6])
	animations := map[string]any{}
	for i, k := range rowNames {
		animations[k] = map[string]int{"row": i, "frames": len(poses[i])}
	}
	meta, _ := json.MarshalIndent(map[string]any{"id": id, "displayName": "双人搭档 · 默契版", "description": "一起散步、挥手、牵手跳跃。", "spriteVersionNumber": 1, "spritesheetPath": "spritesheet.webp", "frame": map[string]int{"width": 192, "height": 208}, "fps": 8, "defaultAnimation": "idle", "animations": animations}, "", "  ")
	dest := filepath.Join(root, id)
	if orca {
		dest += ".codex-pet"
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	files := map[string][]byte{"pet.json": meta, "spritesheet.webp": buf.Bytes()}
	if _, err := os.Lstat(dest); err == nil {
		for name, b := range files {
			old, e := os.ReadFile(filepath.Join(dest, name))
			if e != nil || !bytes.Equal(b, old) {
				return "", fmt.Errorf("同名组合已存在，原文件已保留")
			}
		}
		return dest, nil
	}
	tmp, err := os.MkdirTemp(root, ".pair-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(tmp, name), b, 0600); err != nil {
			return "", err
		}
	}
	return dest, os.Rename(tmp, dest)
}
