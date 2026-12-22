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

func Load(dir string) (Frames, error) { return LoadScene(dir, -1) }
func LoadScene(dir string, kind int) (set Frames, err error) {
	for n := 0; n < 24; n++ {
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
	set.loadExtras(dir, BaseScene(kind))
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
	if len(cast) == 1 {
		// Keep all 9 host states and cell counts. Playback can start on any row.
		a := 2 * pi * float64(col) / float64(len(seq))
		p := pose{foot: point{192, 385}, height: 382, dir: 1, nod: .038 * math.Sin(a)}
		switch row {
		case 0:
			p.tilt = .025 * math.Sin(a)
			p.bend = .09 * (1 - math.Cos(a))
		case 1, 2, 7:
			if row == 2 {
				p.dir = -1
			}
			p.tilt = .045 + .02*math.Cos(2*a)
			p.foot.y -= [...]float64{10, 0, 16, 10, 0, 16}[n-9]
		case 3:
			p.tilt = -.036 * math.Sin(a)
		case 4:
			p.height = 324
			p.foot.y -= [...]float64{0, 29, 62, 24, 0}[col]
			p.bend = [...]float64{.4, .12, 0, .14, .52}[col]
		case 5:
			p.tilt = .055 * math.Sin(a)
		case 6:
			p.nod = .085 * math.Sin(a)
		case 8:
			p.nod = .066 * math.Sin(2*a)
			p.tilt = .03 * math.Sin(a)
		}
		if row == 4 && cast[0][Climb] != nil && cast[0][Scoop] != nil {
			n = [...]int{Climb + 8, Scoop + 6, Scoop + 7, Scoop + 6, Climb + 8}[col]
			p.height = 384
			p.bend *= .48
		}
		p.paint(cell, cast[0][n])
		return
	}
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
		p := pose{foot: point{192 - 88*d, 343}, dir: d, height: 260, tilt: .035 * math.Sin(phase), nod: .048 * math.Sin(phase-.9)}
		poseID := n
		switch row {
		case 0:
			poseID = seq[(col+len(seq)-i)%len(seq)]
			p.tilt += .09 * beat(float64(col-i), 0, 3, 5)
			p.bend = .12 * (1 - math.Cos(phase))
			p.foot.x += d * 6 * beat(float64(col-i), 0, 3, 5)
		case 1, 2, 7:
			poseID = seq[(col+i*2)%len(seq)]
			p.dir = 1
			if row == 2 {
				p.dir = -1
			}
			p.foot.y -= [...]float64{10, 0, 16, 10, 0, 16}[poseID-9]
			p.tilt += .052
			p.foot.y -= 6 * math.Sin(phase*2)
		case 3:
			// Both inner hands reach the same point on the high five.
			p.dir = -d
			poseID = [2][4]int{{3, 4, 4, 3}, {3, 3, 4, 4}}[i][col]
			p.tilt = [...]float64{.034, -.046, -.093, .012}[col]
			p.foot.x += d * [...]float64{0, 4, 11, 3}[col]
		case 5, 6, 8:
			poseID = seq[(col+len(seq)-i)%len(seq)]
			p.tilt += .04
			if row == 5 {
				// Peek-a-boo: the second player counts while the first emerges.
				poseID = [2][8]int{{18, 19, 19, 20, 2, 0, 18, 18}, {19, 20, 2, 0, 18, 19, 19, 20}}[i][col]
				p.bend = .25 * beat(float64((col+2*i)%8), 0, 2, 4)
			}
			if row == 6 {
				p.tilt += .108 * math.Sin(phase)
				poseID = [2][6]int{{0, 3, 4, 3, 0, 2}, {0, 0, 0, 3, 4, 3}}[i][col]
				p.dir = -d
			}
			if row == 8 {
				p.nod += .07 * math.Cos(phase*2)
			}
		}
		p.paint(cell, f[poseID])
	}
	if row == 8 && col >= 4 {
		star(gg.NewContextForRGBA(cell), 192, 115, 16, gold)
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
		slot := map[string]any{"row": i, "frames": len(poses[i])}
		switch i {
		case 0:
			slot["frameDurationsMs"] = []int{1800, 130, 150, 740, 530, 1290}
		case 3:
			slot["frameDurationsMs"] = []int{210, 135, 250, 170}
		case 4:
			slot["frameDurationsMs"] = []int{210, 115, 220, 105, 245}
		case 5:
			slot["frameDurationsMs"] = []int{250, 320, 370, 240, 420, 300, 280, 240}
		}
		animations[k] = slot
	}
	meta, _ := json.MarshalIndent(map[string]any{"id": id, "displayName": "双人搭档", "description": "轮流招手、击掌、牵手跳跃和躲猫猫。", "spriteVersionNumber": 1, "spritesheetPath": "spritesheet.webp", "frame": map[string]int{"width": 192, "height": 208}, "fps": 8, "defaultAnimation": "idle", "animations": animations}, "", "  ")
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
