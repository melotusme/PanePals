package main

import (
	"testing"

	"github.com/melotusme/PanePals/play"
)

func TestSceneCodes(t *testing.T) {
	for _, tt := range []struct {
		mode, code           string
		count, first, second int
		ok                   bool
	}{
		{"play", "33,36", 2, play.PaperPlane, play.MagicHat, true},
		{"play", "34,35", 2, play.SoapBubble, play.StarTrain, true},
		{"play", "33,18", 2, 0, 0, false},
		{"play", "15,17", 2, play.Fly, play.Garden, true},
		{"play", "16,16", 2, play.Scoot, play.Scoot, true},
		{"pin", "15", 2, play.Fly, 0, true},
		{"snap", "100", 1, 100, 0, true},
		{"play", "16,17", 1, 0, 0, false},
		{"play", "0,17", 2, 0, 0, false},
		{"play", "15,18", 2, 0, 0, false},
		{"pin", "15,17", 2, 0, 0, false},
		{"play", "15,16,17", 2, 0, 0, false},
	} {
		a, b, ok := sceneCodes(tt.mode, tt.code, tt.count)
		if ok != tt.ok || ok && (a != tt.first || b != tt.second) {
			t.Errorf("%+v got %d,%d %t", tt, a, b, ok)
		}
	}
}
