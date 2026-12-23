package play

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

const DailyJumpFrames = 64

// LoadDailyJump loads the full one-way jump, including the approach and
// recovery. The transparent margins register the soles and flight path.
// A partial or corrupt strip must never enter the playback queue.
func LoadDailyJump(dir string) []*image.RGBA {
	return loadStrips(dir, "hop", 0, DailyJumpFrames/8)
}

func loadStrips(dir, prefix string, start, pages int) []*image.RGBA {
	const w = 288
	h := 312
	frames := make([]*image.RGBA, 0, pages*8)
	for index := 0; index < pages; index++ {
		path := filepath.Join(dir, fmt.Sprintf("%s-%d.png", prefix, start+index))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		config, err := png.DecodeConfig(bytes.NewReader(data))
		if index == 0 && prefix == "hop" && config.Height == 936 {
			h = 468
		}
		if err != nil || config.Width != 4*w || config.Height != 2*h {
			return nil
		}
		sheet, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil
		}
		for cell := 0; cell < 8; cell++ {
			im := image.NewRGBA(image.Rect(0, 0, w, h))
			draw.Draw(im, im.Rect, sheet, image.Pt(cell%4*w, cell/4*h), draw.Src)
			visible := false
			for j := 3; j < len(im.Pix); j += 4 {
				if im.Pix[j] >= 32 {
					visible = true
					break
				}
			}
			if !visible {
				return nil
			}
			frames = append(frames, im)
		}
	}
	return frames
}
