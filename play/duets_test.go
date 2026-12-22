package play

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

func TestMeetOnDisplay(t *testing.T) {
	host := image.Rect(-1170, 240, -1010, 412)
	guest := host.Add(image.Pt(137, 0))
	if Meets(guest, host, image.Pt(-960, 320), nil) || !Meets(guest, host, image.Pt(-1100, 310), nil) || !Meets(host, host, image.Point{}, nil) {
		t.Fatal("static drop margins")
	}
	frame := image.NewRGBA(image.Rect(0, 0, W, H))
	crop := frame.SubImage(image.Rect(W/2, 0, W, H)).(*image.RGBA)
	if Meets(host, host, image.Point{}, crop) {
		t.Fatal("transparent court")
	}
	draw.Draw(frame, image.Rect(630, 274, 669, 309), image.White, image.Point{}, draw.Src)
	if !Meets(host, host, image.Point{}, crop) {
		t.Fatal("missing cropped target")
	}
	if Meets(image.Rectangle{}, host, host.Min, nil) {
		t.Fatal("empty guest")
	}
}

func TestEncounterCatalogue(t *testing.T) {
	for k := 0; k < HighFive; k++ {
		choices := Duets[k]
		if k >= Fly && k <= Garden {
			if len(choices) != 0 {
				t.Fatal("exit is not joinable", k)
			}
			continue
		}
		if len(choices) < 2 {
			t.Fatal("no alternate", k)
		}
		seen := map[int]bool{}
		for _, cut := range choices {
			if cut.Title == "" || seen[cut.Code] || !ValidScene(cut.Code) {
				t.Fatal(k, cut)
			}
			seen[cut.Code] = true
			if Sport(k) != Sport(BaseScene(cut.Code)) {
				t.Fatal("court protocol changed", cut)
			}
		}
		base, alt := New(k, testCast()), New(k+alternateCut, testCast())
		if base.Kind != alt.Kind || !alt.alternate || !alt.hasCels() {
			t.Fatal("invalid scene", k)
		}
		changed := false
		for _, at := range []float64{.3, .92, 1.66, 2.45, 4.17} {
			a, b := base.WindowFrame(at, true, false, W), alt.WindowFrame(at, true, false, W)
			if !bytes.Equal(a.Pix, b.Pix) {
				changed = true
				break
			}
		}
		if !changed {
			t.Fatal("identical cuts", k)
		}
	}
	for _, invalid := range []int{-1, SceneCount, 99, 115, 116, 117, 125, 126, 200} {
		if ValidScene(invalid) {
			t.Fatal("unknown scene", invalid)
		}
	}
}

func TestGreetingsUseEveryDrawing(t *testing.T) {
	for _, k := range []int{HighFive, Forehead} {
		cast := testCast()
		for i := range cast {
			for n := 0; n < 8; n++ {
				im := image.NewRGBA(image.Rect(0, 0, 164, 280))
				draw.Draw(im, im.Rect, image.NewUniform(color.RGBA{byte(n + 40), byte(i + 20), 193, 255}), image.Point{}, draw.Src)
				cast[i][celBase(sceneSheets[k][0])+n] = im
			}
		}
		scene := New(k, cast)
		for n, pose := range greetingStrip[k-HighFive] {
			frame := scene.Frame(float64(pose.tick) / FPS)
			for i, x := range []int{283, 581} {
				if frame.RGBAAt(x, 300) != (color.RGBA{byte(40 + n), byte(i + 20), 193, 255}) {
					t.Fatal("wrong drawing", k, n, i)
				}
			}
			if (frame.RGBAAt(432, 300).A > 100) != (n == 4) {
				t.Fatal("incorrect contact", k, n)
			}
		}
	}
}

func TestJoinKeepsSwingPhase(t *testing.T) {
	for _, source := range []int{Swing, Hang, SwingStand} {
		for _, choice := range Duets[source] {
			s := New(choice.Code, testCast())
			s.JoinSwing(source, math.NaN())
			if s.swingPhase != nil {
				t.Fatal("invalid time accepted")
			}
			s.JoinSwing(source, New(source, testCast()[:1]).Duration()/12)
			// All three swings last three pendulum cycles.
			want := s.Duration() / 12
			if s.swingPhase == nil || math.Abs(*s.swingPhase-want) > 1e-8 {
				t.Fatal(source, choice)
			}
			if !bytes.Equal(s.WindowFrame(0, true, true, W).Pix, s.Frame(*s.swingPhase).Pix) {
				t.Fatal("replayed white snap or faded", choice)
			}
		}
	}
}

// Scene 26 is also the annotation key. Only the brow should cross
// the centre line when two drawings meet, in either cast order.
func TestForeheadContact(t *testing.T) {
	if Forehead != 26 || Duets[IdleMeeting][1].Code != Forehead || sceneSheets[Forehead][0] != "forehead" {
		t.Fatal("unexpected greeting or sheet")
	}
	cast := testCast()
	for i := range cast {
		w := 181 + 24*i
		art := image.NewRGBA(image.Rect(0, 0, w, 280))
		draw.Draw(art, image.Rect(0, 0, w-38, 280), image.White, image.Point{}, draw.Src)
		draw.Draw(art, image.Rect(w-38, 68, w, 88), image.White, image.Point{}, draw.Src)
		draw.Draw(art, image.Rect(w-38, 112, w-22, 123), image.White, image.Point{}, draw.Src)
		cast[i][celBase("forehead")+4] = art
	}
	for range 2 {
		s := New(Forehead, cast)
		f := s.Frame(36. / FPS)
		// The tight cel is 280 px high, with its soles on stage row 489.
		stageRow := func(y float64) int { return int(489 - (280-y)*1.19) }
		for x := W/2 - 10; x <= W/2+10; x++ {
			if f.RGBAAt(x, stageRow(78)).A < 128 || f.RGBAAt(x, stageRow(117)).A != 0 {
				t.Fatalf("forehead contact or nose clearance at x=%d", x)
			}
		}
		cast[0], cast[1] = cast[1], cast[0]
	}
}
