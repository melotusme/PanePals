package play

import (
	"image"
	"slices"
)

// The automatic preset follows screen resolution. A numeric preset stays in physical pixels.
var Heights = []int{0, 124, 156, 182, 208, 256, 320, 384, 448, 512, 576, 640, 768, 896, 1024}

func Height(preset, w, h int) int {
	n := 182
	if w >= 3400 || h >= 2000 {
		n = 448
	} else if w >= 2450 || h >= 1380 {
		n = 320
	}
	for _, v := range Heights {
		if preset == v && v != 0 {
			n = v
		}
	}
	return min(n, max(64, h-40), max(64, (w-40)*208/192))
}

// Size the whole stage, including contact points and scenery. A standing
// pet fills roughly 90% of its panel. On the 576-unit stage the figure
// occupies about 200 units on the slide, but about 390 in a greeting.
// Use one ratio per shot, never per frame: crouching must not zoom in.
// The Mac build reads these same percentages from the stage helper.
type StageRatio struct {
	Solo int `json:"solo"`
	Duo  int `json:"duo"`
}

var StageRatios = [SceneCount]StageRatio{
	Swing: {215, 215}, Hang: {215, 215}, SwingStand: {215, 215},
	PushHang: {215, 215}, PushStand: {215, 215},
	Slide: {255, 255}, Bounce: {235, 235},
	Dig: {190, 190}, Castle: {190, 190}, Treasure: {190, 190},
	Kite: {165, 165}, Hide: {180, 180},
	Bag: {150, 150}, Badminton: {150, 150}, Jianzi: {150, 150}, Football: {150, 150},
	Taiji: {120, 150}, Baji: {120, 150},
	PeekLeft: {125, 220}, PeekRight: {125, 220}, InsideLeft: {125, 220}, InsideRight: {125, 220},
	NapTop: {155, 190}, Hammock: {155, 190},
	HighFive: {135, 135}, Forehead: {135, 135},
	StarLeft: {170, 200}, StarRight: {170, 200}, StarTop: {190, 190}, StarBottom: {190, 190},
	Fly: {195, 195}, Scoot: {195, 195}, Garden: {195, 195},
	PaperPlane: {195, 195}, SoapBubble: {195, 195}, StarTrain: {195, 195}, MagicHat: {195, 195},
}

var AnimationSizes = [...]int{75, 100, 125, 150, 200}

type AnimationGroup string

const (
	DailyGroup      AnimationGroup = "daily"
	JumpGroup       AnimationGroup = "jump"
	TapGroup        AnimationGroup = "tap"
	MeetingGroup    AnimationGroup = "meeting"
	PlaygroundGroup AnimationGroup = "playground"
	SportsGroup     AnimationGroup = "sports"
	ScreenGroup     AnimationGroup = "screen"
	WindowGroup     AnimationGroup = "window"
	ExitGroup       AnimationGroup = "exit"
)

func StageGroup(kind int, screen bool) AnimationGroup {
	k := BaseScene(kind)
	switch {
	case IsExit(k):
		return ExitGroup
	case k == HighFive || k == Forehead:
		return MeetingGroup
	case Sport(k) || k == Taiji || k == Baji:
		return SportsGroup
	case k < PeekLeft:
		return PlaygroundGroup
	case screen || k >= StarLeft && k <= StarBottom:
		return ScreenGroup
	default:
		return WindowGroup
	}
}

type AnimationScales map[AnimationGroup]int

func (s AnimationScales) Percent(group AnimationGroup) int {
	return AnimationPercent(s[group])
}

func AnimationPercent(value int) int {
	if slices.Contains(AnimationSizes[:], value) {
		return value
	}
	return 100
}

func StageHeight(kind, pet, percent int, duo bool) int {
	r := StageRatios[BaseScene(kind)]
	ratio := r.Solo
	if duo {
		ratio = r.Duo
	}
	return pet * ratio * AnimationPercent(percent) / 10000
}

// Keep the bottom centre fixed when resizing a free performance, including
// on monitors whose desktop origin is negative.
func FreeStage(work, anchor image.Rectangle, height int) image.Rectangle {
	h := max(2, min(height, work.Dy()-12, (work.Dx()-12)*2/3)/2*2)
	w := h * 3 / 2
	x := max(work.Min.X, min(work.Max.X-w, anchor.Min.X+(anchor.Dx()-w)/2))
	y := max(work.Min.Y, min(work.Max.Y-h, anchor.Max.Y-h))
	return image.Rect(x, y, x+w, y+h)
}

// Only the displayed frame changes. Keep the desktop position and the
// original idle size for drag, monitor changes and the end of a pose.
func PoseFrame(work, idle image.Rectangle, percent int, tall bool) image.Rectangle {
	percent = AnimationPercent(percent)
	if percent == 100 && !tall {
		return idle
	}
	w, h := idle.Dx(), idle.Dy()
	if tall {
		h = h * 3 / 2
	}
	height := min(h*percent/100, work.Dy(), work.Dx()*h/w)
	if tall {
		height = min(height, max(idle.Dy(), idle.Max.Y-work.Min.Y))
	}
	width := w * height / h
	x := max(work.Min.X, min(work.Max.X-width, idle.Min.X+(idle.Dx()-width)/2))
	y := max(work.Min.Y, min(work.Max.Y-height, idle.Max.Y-height))
	return image.Rect(x, y, x+width, y+height)
}
