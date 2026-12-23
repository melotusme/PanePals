package play

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"
)

func TestDuoExitPreferences(t *testing.T) {
	var d DuoExit
	var deck Deck
	cast := testCast()
	seen := map[int]bool{}
	for range ExitActions {
		stage := d.Next(cast, "a", "b", &deck)
		if !IsExit(stage.Kind) || seen[stage.Kind] || stage.actorKind(1) != stage.Kind {
			t.Fatal("default must rotate through all shared exits")
		}
		seen[stage.Kind] = true
	}
	d.Set("a", Scoot)
	d.Set("b", Garden)
	d.Mode = ExitOff
	data, err := json.Marshal(d)
	var saved DuoExit
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.Next(cast, "a", "b", &deck) != nil {
		t.Fatal("off must survive reload")
	}
	saved.Mode = ExitFixed
	s := saved.Next(cast, "b", "a", &deck)
	if s.Kind != Garden || s.actorKind(1) != Scoot || len(deck.remaining) != 0 {
		t.Fatal("fixed exits must follow identities and leave the shuffle intact")
	}
	saved.Actions["a"] = Slide
	if saved.Action("a") != Fly || saved.Action("new") != Fly {
		t.Fatal("invalid or absent action")
	}
	saved.Mode = ExitOff
	if solo := saved.Next(cast[:1], "a", "", &deck); solo == nil || !IsExit(solo.Kind) {
		t.Fatal("solo exit must stay enabled")
	}
}

func TestDuoExitPairs(t *testing.T) {
	for _, a := range ExitActions {
		for _, b := range ExitActions {
			// Supply only each pet's own dedicated sheet, as the Mac helper does.
			cast := make(Cast, 2)
			colors := [2]color.RGBA{{R: 211, B: 233, A: 255}, {G: 217, B: 231, A: 255}}
			for i, kind := range []int{a, b} {
				im := image.NewRGBA(image.Rect(0, 0, 60, 100))
				draw.Draw(im, im.Rect, image.NewUniform(colors[i]), image.Point{}, draw.Src)
				for n := range 8 {
					cast[i][celBase(sceneSheets[kind][0])+n] = im
				}
			}
			s := NewDuoExit(a, b, cast)
			if !s.hasCels() || s.actorKind(0) != a || s.actorKind(1) != b {
				t.Fatalf("%d,%d: missing artwork", a, b)
			}
			if a == b {
				old := New(a, cast)
				if old.Duration() != s.Duration() || !bytes.Equal(old.Frame(.7).Pix, s.Frame(.7).Pix) {
					t.Fatalf("%d: changed original choreography", a)
				}
			}
			for _, at := range []float64{.25, 1.05} {
				im := s.Frame(at)
				for i, col := range colors {
					count := 0
					for y := 0; y < H; y += 6 {
						for x := 0; x < W; x += 6 {
							if im.RGBAAt(x, y) == col {
								count++
								if a != b && x/(W/2) != i {
									t.Fatalf("%d,%d: actor %d crossed into partner at %.2f", a, b, i, at)
								}
							}
						}
					}
					if count < 50 {
						t.Fatalf("%d,%d: actor %d missing at %.2f", a, b, i, at)
					}
				}
			}
			last := s.Frame(s.Duration())
			for j := 3; j < len(last.Pix); j += 4 {
				if last.Pix[j] != 0 {
					t.Fatalf("%d,%d: visible at end", a, b)
				}
			}
			if legacy := NewDuoExit(a, b, testCast()); !legacy.hasCels() {
				t.Fatalf("%d,%d: incomplete basic pack fallback", a, b)
			}
		}
	}
}

func TestExitFrequencyAndRotation(t *testing.T) {
	var schedule ExitSchedule
	now := time.Unix(1000, 0)
	for i := 0; i < 4; i++ {
		if schedule.Allow(ExitOccasional, false, now) || schedule.Allow(ExitOccasional, true, now) != (i == 3) {
			t.Fatal("frequency", i)
		}
	}
	for range 8 {
		if schedule.Allow(ExitOccasional, true, now.Add(89*time.Second)) {
			t.Fatal("cooldown")
		}
	}
	if !schedule.Allow(ExitOccasional, true, now.Add(90*time.Second)) || schedule.Allow(ExitNever, true, now) || !schedule.Allow(ExitAlways, false, now) {
		t.Fatal("frequency modes")
	}
	var d Deck
	last := -1
	for range 20 {
		seen := map[int]bool{}
		for range ExitActions {
			k := ExitActions[d.Draw(0, len(ExitActions))]
			if k == last || seen[k] {
				t.Fatal("repeat", k)
			}
			seen[k] = true
			last = k
		}
	}
}
