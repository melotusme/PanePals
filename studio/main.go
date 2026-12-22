// The Mac helper is bundled with the app and only speaks over an anonymous pipe.
package main

import (
	"encoding/binary"
	"fmt"
	"github.com/melotusme/PanePals/play"
	"os"
	"strconv"
)

func main() {
	a := os.Args[1:]
	if len(a) < 3 || len(a) > 4 {
		os.Exit(2)
	}
	if a[0] == "poses" && a[1] == "jump" && len(a) == 3 {
		f, err := play.LoadScene(a[2], play.Fly)
		if err != nil || play.WriteJump(os.Stdout, f) != nil {
			os.Exit(3)
		}
		return
	}
	n := -1
	if a[0] != "pair" && a[0] != "orca" {
		var err error
		n, err = strconv.Atoi(a[1])
		if (a[0] != "play" && a[0] != "pin" && a[0] != "snap") || err != nil || n < 0 || n >= play.SceneCount {
			os.Exit(2)
		}
	}
	var cast play.Cast
	for _, dir := range a[2:] {
		f, err := play.LoadScene(dir, n)
		if err != nil {
			os.Exit(3)
		}
		cast = append(cast, f)
	}
	if a[0] == "pair" || a[0] == "orca" {
		path, err := play.Export(cast, a[1], a[0] == "orca")
		if err != nil {
			os.Exit(4)
		}
		fmt.Println(path)
		return
	}
	stage := play.New(n, cast)
	pin := a[0] != "play"
	width := uint32(play.W)
	start := 0
	if a[0] == "pin" {
		if frame, err := strconv.ParseUint(os.Getenv("PANEPALS_REVIEW_START"), 10, 31); err == nil {
			start = int(frame)
		}
	}
	for i := start; ; i++ {
		// Only window sports need a variable-width surface. Read the current
		// width from the parent before each frame, including live resizes.
		if play.Sport(n) && os.Getenv("PANEPALS_COURT") == "1" {
			if binary.Read(os.Stdin, binary.LittleEndian, &width) != nil || width < play.W || width > 6*play.H {
				return
			}
		}
		if !pin && float64(i) >= stage.Duration()*play.FPS {
			return
		}
		frame := stage.WindowFrame(float64(i)/play.FPS, pin, a[0] == "snap", int(width))
		if _, err := os.Stdout.Write(frame.Pix); err != nil {
			return
		}
	}
}
