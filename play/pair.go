package play

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/HugoSmits86/nativewebp"
	xd "golang.org/x/image/draw"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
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

func (cast Cast) Sheet() *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, 1536, 1872))
	for row, seq := range poses {
		for col, n := range seq {
			cell := image.NewRGBA(image.Rect(0, 0, 384, 416))
			if row == 4 {
				// Synchronize the contact pose with the jump in the host's five-frame slot.
				y := []float64{370, 321, 255, 321, 370}[col]
				for i, f := range cast {
					actor(cell, f[16], 192+(float64(i)*2-1)*67, y, 239, 0, 1, i == 1)
				}
			} else {
				for i, f := range cast {
					pose := n
					if row == 0 || row == 1 || row == 2 || row == 7 {
						pose = seq[(col+i*2)%len(seq)]
					}
					x := 100 + 184*float64(i)
					actor(cell, f[pose], x, 318, 247, 0, 1, row == 2 || ((row == 3 || row == 0) && i == 1))
				}
			}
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
	meta, _ := json.MarshalIndent(map[string]any{"id": id, "displayName": "双人搭档", "description": "一起散步、挥手、牵手跳跃。", "spriteVersionNumber": 1, "spritesheetPath": "spritesheet.webp", "frame": map[string]int{"width": 192, "height": 208}, "fps": 8, "defaultAnimation": "idle", "animations": animations}, "", "  ")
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
