package play

import "github.com/fogleman/gg"

// The helper exports this repertoire into the Mac bundle at build time.
// Alternate cuts keep their own preview/note IDs while sharing the host's
// cel sheets, window geometry and court protocol.
const (
	IdleMeeting  = -1
	alternateCut = 100
)

type Duet struct {
	Code  int    `json:"code"`
	Title string `json:"title"`
}

func cuts(kind int, first, second string) []Duet {
	return []Duet{{alternateCut + kind, first}, {kind, second}}
}

var Duets = map[int][]Duet{
	StarLeft:    cuts(StarLeft, "左侧 · 一起点星", "左侧 · 轮流点星"),
	StarRight:   cuts(StarRight, "右侧 · 一起点星", "右侧 · 轮流点星"),
	StarTop:     cuts(StarTop, "上沿 · 一起摘星", "上沿 · 轮流摘星"),
	StarBottom:  cuts(StarBottom, "下沿 · 一起跃星", "下沿 · 轮流跃星"),
	IdleMeeting: {{HighFive, "碰个掌"}, {Forehead, "碰额头笑倒"}, {alternateCut + Swing, "并排荡秋千"}, {Swing, "帮忙推秋千"}, {alternateCut + Bounce, "轮流弹跳"}, {Kite, "一起放风筝"}, {Bag, "互丢沙包"}, {Hide, "轮流躲猫猫"}},
	Swing:       cuts(Swing, "并排荡秋千", "帮忙推秋千"),
	Slide:       cuts(Slide, "追着滑下来", "排队滑滑梯"),
	Bounce:      cuts(Bounce, "轮流弹跳", "同步弹跳"),
	Dig:         cuts(Dig, "合力挖沙", "轮流挖沙"),
	Castle:      cuts(Castle, "合力筑塔", "接力堆沙堡"),
	Kite:        cuts(Kite, "双飞风筝", "托起风筝"),
	Bag:         cuts(Bag, "双沙包对抛", "互丢沙包"),
	Hide:        cuts(Hide, "一起探头", "轮流躲猫猫"),
	Taiji:       cuts(Taiji, "并肩太极", "镜像太极"),
	Baji:        cuts(Baji, "并肩八极", "错拍八极"),
	PeekLeft:    cuts(PeekLeft, "窗口外侧 · 左侧 · 一起探头", "窗口外侧 · 左侧 · 轮流探头"),
	PeekRight:   cuts(PeekRight, "窗口外侧 · 右侧 · 一起探头", "窗口外侧 · 右侧 · 轮流探头"),
	InsideLeft:  cuts(InsideLeft, "窗口内侧 · 左侧 · 一起探头", "窗口内侧 · 左侧 · 轮流探头"),
	InsideRight: cuts(InsideRight, "窗口内侧 · 右侧 · 一起探头", "窗口内侧 · 右侧 · 轮流探头"),
	Treasure:    cuts(Treasure, "合力寻宝", "轮流挖宝"),
	NapTop:      cuts(NapTop, "一起打盹", "接力入睡"),
	Hammock:     cuts(Hammock, "同步摇吊床", "错拍摇吊床"),
	Hang:        {{alternateCut + Hang, "双座悬挂秋千"}, {PushHang, "推悬挂秋千"}, {Hang, "同坐悬挂秋千"}},
	SwingStand:  {{alternateCut + SwingStand, "双座支架秋千"}, {PushStand, "推支架秋千"}, {SwingStand, "同坐支架秋千"}},
	Badminton:   cuts(Badminton, "双球对打", "羽毛球回合"),
	Jianzi:      cuts(Jianzi, "双毽换边", "对踢毽子"),
	Football:    cuts(Football, "双球互传", "踢球接力"),
}

func BaseScene(code int) int {
	if code >= alternateCut {
		return code - alternateCut
	}
	return code
}

func ValidScene(code int) bool {
	if code >= 0 && code < SceneCount {
		return true
	}
	base := BaseScene(code)
	return base >= 0 && code >= alternateCut && len(Duets[base]) > 0
}

// Exposure starts in 30 Hz ticks. Each pose is a complete drawing. The
// brief hold at contact lets the eye register the two silhouettes touching.
// The gaps are measured between the two front edges, in stage pixels.
type greetingPose struct{ tick, gap int }

var greetingStrip = [2][8]greetingPose{
	{{0, 206}, {9, 104}, {16, 79}, {24, 32}, {28, -5}, {34, 76}, {42, 113}, {58, 138}},
	{{0, 206}, {10, 119}, {18, 68}, {25, 26}, {32, -6}, {43, 96}, {50, 75}, {59, 39}},
}

func (s *Stage) greeting(c *gg.Context, t float64) {
	strip := greetingStrip[s.Kind-HighFive]
	n := 0
	for n < 7 && t*FPS >= float64(strip[n+1].tick) {
		n++
	}
	for i := range s.Cast {
		im := s.cel(i, sceneSheets[s.Kind][0], n)
		d := 1. - 2*float64(i)
		h := float64(im.Rect.Dy())
		z := min(1.19, 309./float64(im.Rect.Dx()))
		x := 432.
		if len(s.Cast) == 2 {
			x -= d * (float64(strip[n].gap) + float64(im.Rect.Dx())*z) * .5
		}
		shade(c, x+d*celSoleOffset(im)*z, 490, 74)
		drawCel(c, im, x, 489, z*h, d)
	}
	if len(s.Cast) == 2 {
		// Shoot the tiny reaction drawings on twos, starting at contact.
		age := int(t*FPS+1e-6) - strip[4].tick
		if age >= 0 && age < 16 {
			reaction(c, s.Kind, age/2)
		}
	}
}

// Eight individually inked silhouettes per reaction, all in stage
// coordinates. The spark splits into short dashes, the heart floats up.
func reaction(c *gg.Context, kind, n int) {
	if kind == HighFive {
		sparks := [8][3][4]float64{
			{{419, 184, 414, 178}, {432, 176, 432, 168}, {445, 183, 450, 177}},
			{{413, 172, 400, 159}, {432, 161, 431, 139}, {450, 172, 464, 157}},
			{{405, 161, 390, 143}, {431, 148, 430, 115}, {458, 160, 475, 139}},
			{{399, 153, 382, 134}, {431, 129, 430, 97}, {466, 151, 482, 131}},
			{{389, 142, 376, 126}, {430, 114, 429, 85}, {477, 139, 489, 123}},
			{{380, 131, 372, 120}, {429, 98, 428, 78}, {484, 130, 493, 117}},
			{{374, 121, 370, 116}, {428, 84, 427, 74}, {492, 119, 497, 112}},
			{{370, 115, 368, 113}, {427, 75, 427, 71}, {497, 111, 499, 109}},
		}
		for i, r := range sparks[n] {
			w := []float64{6, 9, 11, 10, 9, 7, 6, 3}[n]
			line(c, []string{coral, gold, teal}[i], w, r[0], r[1], r[2], r[3])
		}
		return
	}
	// centre dip, two cubic paths through the heart tip and back.
	hearts := [8][14]float64{
		{432, 169, 420, 154, 412, 175, 432, 184, 453, 174, 443, 153, 432, 169},
		{432, 144, 410, 117, 395, 152, 433, 171, 467, 151, 453, 119, 432, 144},
		{431, 118, 403, 86, 378, 128, 434, 153, 477, 124, 464, 84, 431, 118},
		{428, 99, 402, 67, 376, 104, 431, 136, 478, 105, 456, 60, 428, 99},
		{424, 81, 405, 55, 377, 80, 421, 115, 473, 98, 455, 51, 424, 81},
		{421, 65, 400, 41, 383, 63, 419, 94, 460, 81, 447, 41, 421, 65},
		{421, 53, 410, 36, 394, 51, 418, 73, 446, 65, 439, 37, 421, 53},
		{427, 44, 420, 33, 413, 46, 426, 55, 442, 48, 435, 35, 427, 44},
	}
	h := hearts[n]
	c.MoveTo(h[0], h[1])
	c.CubicTo(h[2], h[3], h[4], h[5], h[6], h[7])
	c.CubicTo(h[8], h[9], h[10], h[11], h[12], h[13])
	c.ClosePath()
	c.SetHexColor("#FF796A")
	c.FillPreserve()
	c.SetHexColor("#B74C44")
	c.SetLineWidth(3)
	c.Stroke()
}

func (s *Stage) Code() int {
	if s.alternate {
		return s.Kind + alternateCut
	}
	return s.Kind
}
