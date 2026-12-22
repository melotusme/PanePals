// The Mac helper is bundled with the app and only speaks over an anonymous pipe.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/melotusme/PanePals/play"
	"os"
	"strconv"
)

func main() {
	a := os.Args[1:]
	if len(a) == 1 && a[0] == "duets" {
		if json.NewEncoder(os.Stdout).Encode(play.Duets) != nil {
			os.Exit(1)
		}
		return
	}
	if len(a) < 3 || len(a) > 4 {
		os.Exit(2)
	}
	n := -1
	if a[0] != "pair" && a[0] != "orca" {
		var err error
		n, err = strconv.Atoi(a[1])
		if (a[0] != "play" && a[0] != "pin" && a[0] != "snap") || err != nil || !play.ValidScene(n) {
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
	var source int
	var seconds float64
	if _, err := fmt.Sscanf(os.Getenv("PANEPALS_JOIN_SWING"), "%d %f", &source, &seconds); err == nil {
		stage.JoinSwing(source, seconds)
	}
	pin := a[0] != "play"
	width := uint32(play.W)
	start := 0
	if a[0] == "pin" {
		if frame, err := strconv.ParseUint(os.Getenv("PANEPALS_REVIEW_START"), 10, 31); err == nil {
			start = int(frame)
		}
	}
	interactive := os.Getenv("PANEPALS_INTERACTIVE") == "1" || (play.Sport(stage.Kind) && os.Getenv("PANEPALS_COURT") == "1")
	joining := os.Getenv("PANEPALS_JOIN_LIGHT") == "1"
	for i := start; ; i++ {
		var light uint8
		if interactive {
			// The low word is the viewport width. The next byte is the
			// current drag highlight, sampled on the same clock as the pose.
			var request uint32
			if binary.Read(os.Stdin, binary.LittleEndian, &request) != nil {
				return
			}
			width, light = request&0xffff, uint8(request>>16)
			if width < play.W || width > 6*play.H || (!play.Sport(stage.Kind) && width != play.W) {
				return
			}
		}
		if joining {
			light = play.JoinLight(i)
		}
		if !pin && float64(i) >= stage.Duration()*play.FPS {
			return
		}
		frame := stage.LitFrame(float64(i)/play.FPS, pin, a[0] == "snap", int(width), light)
		if _, err := os.Stdout.Write(frame.Pix); err != nil {
			return
		}
	}
}
