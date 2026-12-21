// The Mac helper is bundled with the app and only speaks over an anonymous pipe.
package main

import (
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
	n := -1
	if a[0] != "pair" && a[0] != "orca" {
		var err error
		n, err = strconv.Atoi(a[1])
		if (a[0] != "play" && a[0] != "pin") || err != nil || n < 0 || n >= play.SceneCount {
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
	pin := a[0] == "pin"
	for {
		for i := 0; float64(i) < stage.Duration()*play.FPS; i++ {
			frame := stage.Playback(float64(i)/play.FPS, pin)
			if _, err := os.Stdout.Write(frame.Pix); err != nil {
				return
			}
		}
		if !pin {
			return
		}
	}
}
