//go:build windows

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"fmt"
	"github.com/fogleman/gg"
	"github.com/melotusme/PanePals/play"
	xd "golang.org/x/image/draw"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed THIRD_PARTY.md
var assets embed.FS
var names, titles, packDirs []string
var packsRoot string
var version string
var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")

func call(d *syscall.LazyDLL, n string, args ...uintptr) uintptr {
	v, _, _ := d.NewProc(n).Call(args...)
	return v
}
func u(n string, a ...uintptr) uintptr { return call(user, n, a...) }
func g(n string, a ...uintptr) uintptr { return call(gdi, n, a...) }
func ptr[T any](x *T) uintptr          { return uintptr(unsafe.Pointer(x)) }

var strings = map[string]*uint16{}

func str(s string) uintptr {
	if strings[s] == nil {
		strings[s], _ = syscall.UTF16PtrFromString(s)
	}
	return ptr(strings[s])
}
func notice(s string) { u("MessageBoxW", 0, str(s), str("PanePals"), 64) }

type pt struct{ x, y int32 }
type rect struct{ l, t, r, b int32 }
type wc struct {
	style                              uint32
	proc                               uintptr
	cls, win                           int32
	inst, icon, cursor, bg, menu, name uintptr
}
type msg struct {
	hwnd    uintptr
	message uint32
	w, l    uintptr
	time    uint32
	point   pt
	private uint32
}
type pet struct {
	hwnd            uintptr
	w, h            int32
	idx             int
	pos             pt
	shown, nap      bool
	mouseNear       bool
	greetAfter      time.Time
	seq             []int
	wait, step, dir int
	last            int
	tap             []image.Image
	tapLeft         bool
	mirrorWave      bool
	jump            []*image.RGBA
	jumpFrame       int // 1-based while playing, zero for the normal pose sequence
	poseGroup       play.AnimationGroup
	dailyID         int
}

var pets []*pet
var frames play.Cast
var area rect
var preset int

type monitorInfo struct {
	Size         uint32
	Screen, Work rect
	Flags        uint32
}

func monitor(hwnd uintptr) monitorInfo {
	return displayInfo(u("MonitorFromWindow", hwnd, 2))
}
func displayInfo(handle uintptr) monitorInfo {
	var m monitorInfo
	m.Size = uint32(unsafe.Sizeof(m))
	if u("GetMonitorInfoW", handle, ptr(&m)) == 0 {
		m.Screen = area
		m.Work = area
	}
	return m
}
func (p *pet) size(m monitorInfo) {
	p.h = int32(play.Height(preset, int(m.Screen.r-m.Screen.l), int(m.Screen.b-m.Screen.t)))
	p.h = min(p.h, m.Work.b-m.Work.t-20)
	p.w = p.h * 192 / 208
}
func (p *pet) draw(n int, mirror bool) {
	p.paintPose(frames[p.idx][n], mirror, false)
	p.last = n
}
func (p *pet) poseBox(tall bool) image.Rectangle {
	idle := petBox(p.pos, pt{p.w, p.h})
	percent := options.AnimationSizes.Percent(p.poseGroup)
	if !tall && percent == 100 {
		return idle
	}
	return play.PoseFrame(monitor(p.hwnd).Work.box(), idle, percent, tall)
}
func (p *pet) paintPose(im image.Image, mirror, tall bool) {
	b := p.poseBox(tall)
	p.paint(im, pt{int32(b.Min.X), int32(b.Min.Y)}, pt{int32(b.Dx()), int32(b.Dy())}, mirror)
}
func (p *pet) redraw() {
	if len(p.tap) > 0 {
		p.paintPose(p.tap[0], p.tapLeft, false)
		return
	}
	if p.jumpFrame > 0 {
		im := p.jump[p.jumpFrame-1]
		p.paintPose(im, false, im.Rect.Dy() == 468)
		return
	}
	p.draw(p.last, false)
}
func (p *pet) paint(im image.Image, pos, size pt, mirror bool) {
	width, height := size.x, size.y
	if width <= 0 || height <= 0 {
		return
	}
	src := pt{}
	dc := g("CreateCompatibleDC", 0)
	defer g("DeleteDC", dc)
	info := [11]uint32{40, uint32(width), uint32(-height), 0x200001}
	var bits unsafe.Pointer
	bm := g("CreateDIBSection", dc, ptr(&info), 0, ptr(&bits), 0, 0)
	if bm == 0 {
		return
	}
	prev := g("SelectObject", dc, bm)
	dest := &image.RGBA{Pix: unsafe.Slice((*byte)(bits), int(width*height*4)), Stride: int(width) * 4, Rect: image.Rect(0, 0, int(width), int(height))}
	if dest.Rect.Size() == im.Bounds().Size() {
		xd.Copy(dest, dest.Rect.Min, im, im.Bounds(), xd.Src, nil)
	} else {
		xd.CatmullRom.Scale(dest, dest.Rect, im, im.Bounds(), xd.Src, nil)
	}
	if invitation != nil && (p == active || p == invitation.host) && (current == nil || current.actors[0] != p) {
		play.Highlight(dest, pulseLight())
	}
	pixels := unsafe.Slice((*uint32)(bits), int(width*height))
	for y := 0; y < int(height); y++ {
		row := pixels[y*int(width) : (y+1)*int(width)]
		if mirror {
			for a, b := 0, len(row)-1; a < b; a, b = a+1, b-1 {
				row[a], row[b] = row[b], row[a]
			}
		}
		for i, v := range row {
			row[i] = v&0xff00ff00 | (v&255)<<16 | (v>>16)&255
		}
	}
	if p == &ghost {
		drawHintText(dc, pixels, width, height)
	}
	blend := [4]byte{0, 0, 255, 1}
	u("UpdateLayeredWindow", p.hwnd, 0, ptr(&pos), ptr(&size), dc, ptr(&src), 0, ptr(&blend), 2)
	g("SelectObject", dc, prev)
	g("DeleteObject", bm)
}
func (p *pet) moveHome() {
	m := monitor(p.hwnd)
	p.size(m)
	a := m.Work
	cols := max(1, int((a.r-a.l-24)/p.w))
	rows := max(1, int((a.b-a.t-15)/p.h))
	p.pos = pt{a.r - p.w*int32(1+p.idx%cols) - 24, a.b - p.h*int32(1+(p.idx/cols)%rows) - 15}
}
func scaleFile() string { return filepath.Join(packsRoot, "..", "height.txt") }
func resizeAll(n int) {
	preset = n
	if err := os.WriteFile(scaleFile(), []byte(strconv.Itoa(n)), 0600); err != nil {
		notice("无法保存大小，本次运行生效。")
	}
	for _, p := range pets {
		p.moveHome()
		p.redraw()
	}
}

var dwm = syscall.NewLazyDLL("dwmapi.dll")
var modeNames = []string{"仅手动", "安静陪伴", "均衡随机", "活泼互动", "优先玩窗口"}

type activity struct {
	play.Placement
	label string
}

func rims(inside bool) []activity {
	left, right, topBed, bottomBed, topSwing, bottomSwing := play.PeekLeft, play.PeekRight, play.NapTop, play.Hammock, play.SwingStand, play.Hang
	if inside {
		left, right, topBed, bottomBed, topSwing, bottomSwing = play.InsideLeft, play.InsideRight, bottomBed, topBed, bottomSwing, topSwing
	}
	return []activity{
		{play.Placement{Kind: left, Side: play.Left, Inside: inside}, "左侧 · 探头"},
		{play.Placement{Kind: right, Side: play.Right, Inside: inside}, "右侧 · 探头"},
		{play.Placement{Kind: play.Treasure, Side: play.Bottom, Inside: inside}, "下沿 · 挖宝"},
		{play.Placement{Kind: topBed, Side: play.Top, Inside: inside}, "上沿 · 睡觉"},
		{play.Placement{Kind: bottomBed, Side: play.Bottom, Inside: inside}, "下沿 · 睡觉"},
		{play.Placement{Kind: topSwing, Side: play.Top, Inside: inside}, "上沿 · 荡秋千"},
		{play.Placement{Kind: bottomSwing, Side: play.Bottom, Inside: inside}, "下沿 · 荡秋千"},
	}
}

var starEdges = []activity{
	{play.Placement{Kind: play.StarLeft, Side: play.Left, Inside: true}, "左侧 · 点星"},
	{play.Placement{Kind: play.StarRight, Side: play.Right, Inside: true}, "右侧 · 点星"},
	{play.Placement{Kind: play.StarTop, Side: play.Top, Inside: true}, "上沿 · 吊云摘星"},
	{play.Placement{Kind: play.StarBottom, Side: play.Bottom, Inside: true}, "下沿 · 跃过滚星"},
}

func pushes(inside bool) []activity {
	top, bottom := play.PushHang, play.PushStand
	if !inside {
		top, bottom = bottom, top
	}
	return []activity{
		{play.Placement{Kind: top, Side: play.Top, Inside: inside}, "上沿 · 帮忙推秋千"},
		{play.Placement{Kind: bottom, Side: play.Bottom, Inside: inside}, "下沿 · 帮忙推秋千"},
	}
}

var screenEdges = append(rims(true), starEdges...)
var edges = append(append([]activity{}, screenEdges...), rims(false)...)
var sports = []activity{
	{play.Placement{Kind: play.Bag, Side: play.Bottom, Inside: true}, "丢沙包"},
	{play.Placement{Kind: play.Badminton, Side: play.Bottom, Inside: true}, "打羽毛球"},
	{play.Placement{Kind: play.Jianzi, Side: play.Bottom, Inside: true}, "踢毽子"},
	{play.Placement{Kind: play.Football, Side: play.Bottom, Inside: true}, "踢足球"},
}

type preferences struct {
	ArtStyle       string               `json:",omitempty"`
	AnimationSizes play.AnimationScales `json:",omitempty"`
	Mode           int
	SnapOff        bool
	Position       play.Position
	DuoExit        play.DuoExit
	Interaction    play.Interaction
}

var options = preferences{Mode: 2}
var sceneDeck, exitDeck, edgeDeck play.Deck
var exitSchedule play.ExitSchedule
var nextScene time.Time
var menuOpen bool

func settingsPath() string { return filepath.Join(packsRoot, "..", "play.json") }
func savePlay() {
	data, _ := json.Marshal(options)
	if os.WriteFile(settingsPath(), data, 0600) != nil {
		notice("设置未能保存，当前运行仍然生效。")
	}
	schedule()
}
func schedule() {
	minSeconds := [...]int{0, 300, 90, 35, 60}
	spread := [...]int{1, 241, 91, 36, 61}
	nextScene = time.Now().Add(time.Duration(minSeconds[options.Mode]+rand.IntN(spread[options.Mode])) * time.Second)
}
func startGame(actors []*pet, k int, auto bool) {
	var a *target
	for _, sport := range sports {
		if sport.Kind == play.BaseScene(k) {
			a = findEdge(actors[0], []activity{sport}, nil, false)
			break
		}
	}
	begin(actors, k, a, auto)
}

func visibleEdges(items []activity) []activity {
	var out []activity
	for _, a := range items {
		if !options.Interaction.Hidden[a.Kind] {
			out = append(out, a)
		}
	}
	return out
}
func choose(actors []*pet, auto bool) {
	hidden := options.Interaction.Hidden
	if options.Mode == 4 || rand.IntN(3) == 0 {
		if pool := visibleEdges(screenEdges); len(pool) > 0 && rand.IntN(2) == 0 {
			if a := findDisplay(actors[0], []activity{pool[rand.IntN(len(pool))]}, nil, false); a != nil {
				begin(actors, a.Kind, a, auto)
				return
			}
		}
		pool := append(append([]activity{}, edges...), sports...)
		if first, ok := edgeDeck.Pick(len(pool), func(i int) bool { return !hidden[pool[i].Kind] }); ok {
			pool[0], pool[first] = pool[first], pool[0]
			pool = visibleEdges(pool)
			rand.Shuffle(len(pool)-1, func(i, j int) { pool[i+1], pool[j+1] = pool[j+1], pool[i+1] })
			if link := findEdge(actors[0], pool, nil, false); link != nil {
				begin(actors, link.Kind, link, auto)
				return
			}
		}
	}
	if i, ok := sceneDeck.Pick(len(play.Games), func(i int) bool { return !hidden[play.Games[i]] }); ok {
		startGame(actors, play.Games[i], auto)
	} else if !auto {
		notice("没有可随机播放的动作。可在「已隐藏」中恢复游乐场或运动场动作。")
	}
}
func automatic() {
	if options.Mode == 0 || current != nil || menuOpen || active != nil || time.Now().Before(nextScene) {
		return
	}
	schedule()
	var actors []*pet
	for _, p := range pets {
		if p == nil || !p.shown {
			continue
		}
		if p.nap || p.step > 0 || p.jumpFrame > 0 || len(p.tap) > 0 || len(p.seq) > 0 {
			return
		}
		actors = append(actors, p)
	}
	if len(actors) == 0 {
		return
	}
	rand.Shuffle(len(actors), func(i, j int) { actors[i], actors[j] = actors[j], actors[i] })
	if options.Mode == 1 {
		if n, ok := options.Interaction.Hidden.Daily([]int{0, 1, 2, 5, 7}); ok {
			actors[0].play(n)
		}
		return
	}
	choose(actors[:min(len(actors), 2)], true)
}

type target struct {
	display uintptr
	hwnd    uintptr
	owner   uint32
	activity
	impact   bool
	fraction float64
	pinned   bool
}

func (r rect) box() image.Rectangle { return image.Rect(int(r.l), int(r.t), int(r.r), int(r.b)) }
func hostBox(hwnd uintptr) (image.Rectangle, uint32) {
	var pid, hidden uint32
	var r rect
	if hwnd == 0 || hwnd == u("GetShellWindow") || u("IsWindowVisible", hwnd) == 0 || u("IsIconic", hwnd) != 0 || u("GetWindowLongW", hwnd, ^uintptr(19))&0x80 != 0 {
		return image.Rectangle{}, 0
	}
	u("GetWindowThreadProcessId", hwnd, ptr(&pid))
	if pid == 0 || pid == uint32(os.Getpid()) {
		return image.Rectangle{}, 0
	}
	call(dwm, "DwmGetWindowAttribute", hwnd, 14, ptr(&hidden), 4)
	if hidden != 0 {
		return image.Rectangle{}, 0
	}
	if call(dwm, "DwmGetWindowAttribute", hwnd, 9, ptr(&r), 16) != 0 {
		u("GetWindowRect", hwnd, ptr(&r))
	}
	if r.r-r.l < 220 || r.b-r.t < 145 {
		return image.Rectangle{}, 0
	}
	return r.box(), pid
}
func (a *target) geometry() (image.Rectangle, image.Rectangle, bool) {
	if a.display != 0 {
		var m monitorInfo
		m.Size = uint32(unsafe.Sizeof(m))
		ok := u("GetMonitorInfoW", a.display, ptr(&m)) != 0
		return m.Work.box(), m.Work.box(), ok
	}
	r, pid := hostBox(a.hwnd)
	return r, monitor(a.hwnd).Work.box(), pid != 0 && pid == a.owner
}
func findDisplay(p *pet, kinds []activity, drop *pt, pinned bool) *target {
	id := u("MonitorFromWindow", p.hwnd, 2)
	if drop != nil {
		xy := uintptr(uint32(drop.x)) | uintptr(uint32(drop.y))<<32
		id = u("MonitorFromPoint", xy, 2)
	}
	work := displayInfo(id).Work.box()
	var best *target
	nearest := math.Inf(1)
	for _, k := range kinds {
		if !k.Inside || k.Court() {
			continue
		}
		f := float64(p.pos.x+p.w/2-int32(work.Min.X)) / float64(work.Dx())
		if k.Side <= play.Right {
			f = float64(p.pos.y+p.h/2-int32(work.Min.Y)) / float64(work.Dy())
		}
		f = max(0, min(1, f))
		score := 0.
		if drop != nil {
			f, score = k.ScreenDrop(work, petBox(p.pos, pt{p.w, p.h}), image.Pt(int(drop.x), int(drop.y)), int(max(18, min(96, p.h*16/100))))
		}
		if score >= nearest || k.FrameSized(work, work, int(p.h), f, options.AnimationSizes.Percent(play.ScreenGroup), false).Empty() {
			continue
		}
		best = &target{display: id, activity: k, fraction: f, pinned: pinned, impact: drop != nil}
		nearest = score
	}
	return best
}
func findEdge(p *pet, kinds []activity, drop *pt, pinned bool) *target {
	work := monitor(p.hwnd).Work.box()
	petBox := image.Rect(int(p.pos.x), int(p.pos.y), int(p.pos.x+p.w), int(p.pos.y+p.h))
	limit := float64(max(18, min(96, p.h*16/100)))
	var best *target
	var covered []image.Rectangle
	hwnd := u("GetTopWindow", 0)
	for attempts := 0; hwnd != 0 && attempts < 512; attempts++ {
		id := hwnd
		hwnd = u("GetWindow", hwnd, 2)
		r, pid := hostBox(id)
		if pid == 0 || !r.Overlaps(work) {
			continue
		}
		for _, k := range kinds {
			f, delta := .5, 0.
			if drop != nil {
				rim := r
				if k.Inside {
					rim = r.Intersect(work)
				}
				f, delta = k.Drop(rim, petBox, image.Pt(int(drop.x), int(drop.y)))
			}
			size := options.AnimationSizes.Percent(play.StageGroup(k.Kind, false))
			duo := drop == nil && len(p.participants()) == 2
			box := k.FrameSized(r, work, int(p.h), f, size, duo)
			if duo && k.Court() && !box.Empty() {
				box = play.CourtFrame(box, r.Intersect(work), options.Interaction.Spacing())
			}
			if k.Court() && !box.Empty() {
				box = options.Position.Place(box, r.Intersect(work), false)
			}
			if box.Empty() || delta > limit || best != nil && delta == limit {
				continue
			}
			center := box.Min.Add(box.Size().Div(2))
			blocked := false
			for _, top := range covered {
				if center.In(top) || (k.Court() && (image.Pt(box.Min.X+box.Dy()/4, center.Y).In(top) || image.Pt(box.Max.X-box.Dy()/4, center.Y).In(top))) {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			best = &target{hwnd: id, owner: pid, activity: k, fraction: f, pinned: pinned, impact: drop != nil}
			if drop == nil {
				return best
			}
			limit = delta
		}
		covered = append(covered, r)
	}
	return best
}

// Shuffle once per drag so hover and release agree, even at corners.
var dragChoices []activity
var candidate *target
var ghost pet

type meeting struct {
	host    *pet
	source  int
	box     image.Rectangle
	duet    play.Duet
	swapped bool
}

var invitation *meeting
var turns = map[int]int{}

func petBox(at, size pt) image.Rectangle {
	return image.Rect(int(at.x), int(at.y), int(at.x+size.x), int(at.y+size.y))
}

func (p *pet) neighbours() (boxes []image.Rectangle, peers []*pet) {
	for _, other := range pets {
		if other != nil && other != p && other.shown {
			boxes = append(boxes, petBox(other.pos, pt{other.w, other.h}).Union(other.poseBox(false)))
			peers = append(peers, other)
		}
	}
	return boxes, peers
}

func (p *pet) makeRoom(work rect) {
	boxes, _ := p.neighbours()
	at := play.FreeSpot(petBox(p.pos, pt{p.w, p.h}), work.box(), boxes)
	p.pos = pt{int32(at.X), int32(at.Y)}
}

func (p *pet) meet(cur pt) *meeting {
	var host *pet
	for _, other := range pets {
		if other == nil || other == p || !other.shown {
			continue
		}
		if host != nil {
			return nil
		}
		host = other
	}
	if host == nil || !p.shown {
		return nil
	}
	source := play.IdleMeeting
	box := host.poseBox(false)
	var frame *image.RGBA
	if current != nil && current.actors[0] == host {
		if len(current.actors) != 1 || current.solo == nil {
			return nil
		}
		source = current.scene.Kind
		frame = current.solo
		box = petBox(current.pos, current.size)
	} else if host.nap {
		source = play.NapTop
	} else if host.jumpFrame > 0 {
		source = play.Bounce
	} else if host.last >= 18 && host.last <= 20 {
		source = play.Hide
	}
	choices := play.Duets[source]
	if len(choices) == 0 || !play.Meets(petBox(p.pos, pt{p.w, p.h}), box, image.Pt(int(cur.x), int(cur.y)), frame) {
		return nil
	}
	return &meeting{host, source, box, choices[turns[source]%len(choices)], turns[source] >= len(choices)}
}

func (p *pet) join(m *meeting) {
	var edge *target
	if current != nil && current.actors[0] == m.host && current.edge != nil {
		copy := *current.edge
		copy.impact = false
		edge = &copy
	}
	turns[m.source] = (turns[m.source] + 1) % (2 * len(play.Duets[m.source]))
	p.pos = original
	p.step = 0
	p.seq = nil
	p.nap = false
	p.last = 0
	actors := []*pet{m.host, p}
	if m.swapped {
		actors[0], actors[1] = actors[1], actors[0]
	}
	startShow(actors, m.duet.Code, edge, false, true)
}

func pulseLight() uint8 {
	return uint8(84 + 53*math.Sin(float64(time.Now().UnixMilli()%750)*2*math.Pi/750))
}
func clearInvitation() {
	if invitation == nil {
		return
	}
	host := invitation.host
	invitation = nil
	if active != nil {
		active.redraw()
	}
	if current == nil || current.actors[0] != host {
		host.redraw()
	}
}
func hideHint() {
	clearInvitation()
	candidate = nil
	if ghost.hwnd != 0 {
		u("ShowWindow", ghost.hwnd, 0)
	}
}

func (p *pet) hint(cur pt) {
	match := p.meet(cur)
	if match == nil {
		clearInvitation()
	}
	invitation = match
	if invitation != nil {
		candidate = nil
		p.pulse()
		return
	}
	if options.SnapOff {
		hideHint()
		return
	}
	candidate = findDisplay(p, dragChoices, &cur, true)
	if candidate == nil {
		candidate = findEdge(p, dragChoices, &cur, true)
	}
	if candidate == nil {
		hideHint()
		return
	}
	p.pulse()
}

func (p *pet) pulse() {
	a := candidate
	var b image.Rectangle
	if invitation != nil {
		p.redraw()
		if current == nil || current.actors[0] != invitation.host {
			invitation.host.redraw()
		}
		b = invitation.box
		work := monitor(p.hwnd).Work.box()
		w := min(225, work.Dx())
		x := max(work.Min.X, min(work.Max.X-w, b.Min.X+(b.Dx()-w)/2))
		y := b.Min.Y - 58
		if y < work.Min.Y {
			y = min(work.Max.Y-58, b.Max.Y)
		}
		b = image.Rect(x, y, x+w, y+58)
	} else if a != nil {
		host, work, ok := a.geometry()
		size := options.AnimationSizes.Percent(play.StageGroup(a.Kind, a.display != 0))
		b = a.FrameSized(host, work, int(p.h), a.fraction, size, false)
		if !ok || b.Empty() {
			hideHint()
			return
		}
	} else {
		return
	}
	if ghost.hwnd == 0 {
		// A layered, mouse-transparent tool window never steals capture.
		ghost.hwnd = u("CreateWindowExW", 0x80800a8, str("PanePals1"), str(""), 0x80000000, 0, 0, 1, 1, 0, 0, call(syscall.NewLazyDLL("kernel32.dll"), "GetModuleHandleW", 0), 0)
		if ghost.hwnd == 0 {
			return
		}
	}
	w, h := b.Dx(), b.Dy()
	c := gg.NewContext(w, h)
	pulse := .5 + .5*math.Sin(float64(time.Now().UnixMilli()%850)*2*math.Pi/850)
	if a != nil {
		c.SetRGBA(.08, .28, .42, .09+.08*pulse)
		c.DrawRoundedRectangle(2, 2, float64(w-4), float64(h-4), 14)
		c.FillPreserve()
		c.SetRGBA(.55, 1, .93, .55+.4*pulse)
		c.SetLineWidth(3)
		c.Stroke()
		side := a.Side
		if !a.Inside {
			side ^= 1
		}
		x, y := float64(w), float64(h)
		switch side {
		case play.Left:
			c.DrawLine(5, 10, 5, y-10)
		case play.Right:
			c.DrawLine(x-5, 10, x-5, y-10)
		case play.Top:
			c.DrawLine(10, 5, x-10, 5)
		case play.Bottom:
			c.DrawLine(10, y-5, x-10, y-5)
		}
		c.SetLineWidth(5 + 4*pulse)
		c.SetRGBA(1, .85, .37, 1)
		c.Stroke()
	}
	ghost.paint(c.Image(), pt{int32(b.Min.X), int32(b.Min.Y)}, pt{int32(w), int32(h)}, false)
	u("ShowWindow", ghost.hwnd, 4)
}

func drawHintText(dc uintptr, pixels []uint32, w, h int32) {
	if candidate == nil && invitation == nil {
		return
	}
	label := "外侧"
	top := int32(12)
	if invitation != nil {
		label = "松手一起玩\n" + invitation.duet.Title
	} else {
		if candidate.display != 0 {
			label = "屏幕"
		} else if candidate.Inside {
			label = "内侧"
		}
		label += " · 松手吸附\n" + candidate.label
		if candidate.Side == play.Top && candidate.Inside || candidate.Side == play.Bottom && !candidate.Inside {
			top = h - 54
		}
	}
	r := rect{6, top, w - 6, top + 42}
	u("FillRect", dc, ptr(&r), g("GetStockObject", 4))
	g("SetBkMode", dc, 1)
	g("SetTextColor", dc, 0xefffff)
	font := g("CreateFontW", uintptr(min(17, (w-12)/7)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, str("Microsoft YaHei UI"))
	old := g("SelectObject", dc, font)
	u("DrawTextW", dc, str(label), ^uintptr(0), ptr(&r), 1)
	g("SelectObject", dc, old)
	g("DeleteObject", font)
	for y := r.t; y < r.b; y++ {
		for x := r.l; x < r.r; x++ {
			pixels[y*w+x] |= 0xff000000
		}
	}
}
func (s *show) group() play.AnimationGroup {
	return play.StageGroup(s.scene.Kind, s.edge != nil && s.edge.display != 0)
}
func (s *show) follow() bool {
	a := s.edge
	box, work, ok := a.geometry()
	if !ok {
		return false
	}
	frame := a.FrameSized(box, work, int(s.actors[0].h), a.fraction, options.AnimationSizes.Percent(s.group()), len(s.actors) == 2)
	if frame.Empty() {
		return false
	}
	s.bounds = box.Intersect(work)
	if a.Court() {
		frame = options.Position.Place(frame, s.bounds, false)
	}
	if s.duoCourt() {
		frame = play.CourtFrame(frame, s.bounds, options.Interaction.Spacing())
	}
	s.setFrame(frame)
	return true
}
func (s *show) setFrame(frame image.Rectangle) {
	s.pos = pt{int32(frame.Min.X), int32(frame.Min.Y)}
	s.size = pt{int32(frame.Dx()), int32(frame.Dy())}
}
func (s *show) sizeFree(anchor image.Rectangle) {
	h := play.StageHeight(s.scene.Kind, int(s.actors[0].h), options.AnimationSizes.Percent(s.group()), len(s.actors) == 2)
	frame := play.FreeStage(s.bounds, anchor, h)
	if s.duoCourt() {
		frame = play.CourtFrame(frame, s.bounds, options.Interaction.Spacing())
	}
	s.setFrame(frame)
}
func (s *show) releaseDrag() {
	// A single docked pet detaches into the ordinary drag handler, which still owns capture.
	if !s.movable() || active != s.actors[0] {
		return
	}
	active = nil
	u("ReleaseCapture")
	if moved {
		savePlay()
	}
}
func (s *show) leave(completed bool) {
	s.releaseDrag()
	if play.IsExit(s.scene.Kind) || (len(s.actors) == 2 && options.DuoExit.Mode == play.ExitOff) ||
		!exitSchedule.Allow(options.DuoExit.Frequency, completed, time.Now()) {
		stopShow()
		return
	}
	second := ""
	if len(s.actors) == 2 {
		second = names[s.actors[1].idx]
	}
	next := options.DuoExit.NextVisible(s.scene.Cast, names[s.actors[0].idx], second, &exitDeck, options.Interaction.Hidden)
	if next == nil {
		stopShow()
		return
	}
	s.waitForPartner = false
	s.solo = nil
	s.scene = next
	s.run = play.Run{}
	s.edge = nil
	s.bounds = monitor(s.actors[0].hwnd).Work.box()
	s.sizeFree(petBox(s.pos, s.size))
	s.start = time.Now()
}
func transparent(p *pet, on bool) {
	style := u("GetWindowLongW", p.hwnd, ^uintptr(19)) &^ 0x20
	if on {
		style |= 0x20
	}
	u("SetWindowLongW", p.hwnd, ^uintptr(19), style)
}

type show struct {
	solo           *image.RGBA
	waitForPartner bool
	edge           *target
	automated      bool
	actors         []*pet
	scene          *play.Stage
	start          time.Time
	pos, size      pt
	bounds         image.Rectangle
	joining        bool
	run            play.Run
	captured       bool
	spacingSign    int
	spacingStart   int
	dragFrame      image.Rectangle
}

func (s *show) duoCourt() bool { return len(s.actors) == 2 && play.Sport(s.scene.Kind) }
func (s *show) setSpacing(n int, frame image.Rectangle) {
	options.Interaction.Distance = &n
	if s.edge == nil {
		s.setFrame(play.CourtFrame(frame, s.bounds, n))
	}
	s.render()
}

func (s *show) restartPlayback() {
	if len(s.actors) != 2 || play.IsExit(s.scene.Kind) {
		return
	}
	s.start = time.Now()
	s.run = options.Interaction.Start(s.scene.Code(), s.edge != nil && s.edge.pinned, s.start)
}
func (s *show) advance(now time.Time) bool {
	k, ok := s.run.Next(now, options.Interaction.Hidden)
	if !ok {
		return false
	}
	s.releaseDrag()
	s.scene = play.New(k, s.scene.Cast, packDirs[s.actors[0].idx], packDirs[s.actors[1].idx])
	s.edge = nil
	s.joining = false
	s.bounds = monitor(s.actors[0].hwnd).Work.box()
	s.sizeFree(petBox(s.pos, s.size))
	s.start = now
	return true
}

func (s *show) movable() bool {
	return (!s.automated || s.captured) && (len(s.actors) == 2 || play.Sport(s.scene.Kind)) &&
		!play.IsExit(s.scene.Kind)
}
func (s *show) positionFree() {
	frame := image.Rectangle{Min: image.Pt(int(s.pos.x), int(s.pos.y))}
	frame.Max = frame.Min.Add(image.Pt(int(s.size.x), int(s.size.y)))
	at := options.Position.Place(frame, s.bounds, true).Min
	s.pos = pt{int32(at.X), int32(at.Y)}
}
func (s *show) reposition() {
	if s.edge == nil {
		s.positionFree()
	} else if !s.follow() {
		stopShow()
		return
	}
	// Both performers are pixels on one layered HWND. Move the entire
	// surface between timer ticks without recreating the scene or its clock.
	u("SetWindowPos", s.actors[0].hwnd, 0, uintptr(s.pos.x), uintptr(s.pos.y), 0, 0, 21)
}
func (s *show) dragTo(at pt) {
	if a := s.edge; a != nil && !a.Court() {
		f := float64(at.x+s.size.x/2-int32(s.bounds.Min.X)) / float64(s.bounds.Dx())
		if a.Side <= play.Right {
			f = float64(at.y+s.size.y/2-int32(s.bounds.Min.Y)) / float64(s.bounds.Dy())
		}
		a.fraction = max(0, min(1, f))
		s.reposition()
		return
	}
	options.Position.Drag(image.Pt(int(at.x), int(at.y)), image.Pt(int(s.size.x), int(s.size.y)), s.bounds, s.edge == nil)
	s.reposition()
}

var current *show

func (p *pet) participants() []*pet {
	a := []*pet{p}
	for _, v := range pets {
		if v != p && v.shown {
			return append(a, v)
		}
	}
	return a
}
func begin(actors []*pet, kind int, edge *target, automated bool) {
	startShow(actors, kind, edge, automated, false)
}

func startShow(actors []*pet, kind int, edge *target, automated, joining bool, secondExit ...int) {
	previous := current
	stopShow()
	for _, actor := range actors {
		actor.stopTap()
		actor.stopJump()
	}
	p := actors[0]
	a := monitor(p.hwnd).Work
	cast := play.Cast{frames[p.idx]}
	dirs := []string{packDirs[p.idx]}
	if len(actors) == 2 {
		other := actors[1]
		cast = append(cast, frames[other.idx])
		dirs = append(dirs, packDirs[other.idx])
		u("ShowWindow", other.hwnd, 0)
	}
	var scene *play.Stage
	if play.IsExit(kind) && len(actors) == 2 && len(secondExit) == 1 {
		scene = play.NewDuoExit(kind, secondExit[0], cast, dirs...)
	} else {
		scene = play.New(kind, cast, dirs...)
	}
	current = &show{joining: joining, edge: edge, automated: automated, actors: actors, scene: scene, start: time.Now(), bounds: a.box()}
	current.restartPlayback()
	current.sizeFree(petBox(p.pos, pt{p.w, p.h}))
	if joining && previous != nil && (previous.actors[0] == p || len(actors) > 1 && actors[1] == previous.actors[0]) {
		current.pos, current.size, current.bounds = previous.pos, previous.size, previous.bounds
		if current.duoCourt() && edge == nil {
			current.setFrame(play.CourtFrame(petBox(current.pos, current.size), current.bounds, options.Interaction.Spacing()))
		}
		if len(previous.actors) == 2 && previous.scene.Code() == kind {
			current.run = previous.run
		}
		age := time.Since(previous.start).Seconds()
		if previous.edge != nil && previous.edge.impact {
			age = max(0, age-.09)
		}
		current.scene.JoinSwing(previous.scene.Kind, previous.scene.SwingTime(age))
	} else if !joining && edge == nil && (len(actors) == 2 || play.Sport(current.scene.Kind)) {
		current.positionFree()
	}
	if len(actors) == 1 {
		for _, other := range pets {
			if other != p && other.shown {
				u("SetWindowPos", other.hwnd, ^uintptr(0), 0, 0, 0, 0, 19)
			}
		}
	}
	if automated {
		transparent(p, true)
	}
	u("SetTimer", p.hwnd, 1, 1000/play.FPS, 0)
	current.render()
}
func (s *show) render() {
	now := time.Now()
	t := now.Sub(s.start).Seconds()
	if s.automated {
		capture := active == s.actors[0] || u("GetAsyncKeyState", 0x10)&0x8000 != 0
		if capture != s.captured {
			transparent(s.actors[0], !capture)
			s.captured = capture
		}
	}
	if s.edge != nil && !s.follow() {
		stopShow()
		return
	}
	pin := s.waitForPartner || s.edge != nil && s.edge.pinned
	if len(s.actors) == 2 {
		pin = s.run.Loop
	}
	if s.run.Done(now) || !pin && t >= s.scene.Duration() {
		if !s.advance(now) {
			s.leave(true)
			return
		}
		t = 0
	}
	var light uint8
	if s.joining {
		light = play.JoinLight(int(t * play.FPS))
	}
	if invitation != nil && invitation.host == s.actors[0] {
		light = pulseLight()
	}
	frame := s.scene.LitFrame(t, pin, s.edge != nil && s.edge.impact, play.H*int(s.size.x)/int(s.size.y), light)
	if s.edge != nil && s.edge.Side <= play.Right {
		left := play.CropX(s.scene.Kind)
		frame = frame.SubImage(image.Rect(left, 0, left+play.W/2, play.H)).(*image.RGBA)
	}
	if len(s.actors) == 1 {
		s.solo = frame
	}
	s.actors[0].paint(frame, s.pos, s.size, false)
}
func stopShow() {
	if current == nil {
		return
	}
	current.releaseDrag()
	actors := current.actors
	if current.automated {
		transparent(actors[0], false)
	}
	schedule()
	current = nil
	u("SetTimer", actors[0].hwnd, 1, 140, 0)
	for _, p := range actors {
		p.draw(p.last, false)
		if p.shown {
			u("ShowWindow", p.hwnd, 4)
		}
	}
}

var actions = [][]int{{3, 4, 3, 4, 3}, {1, 2, 3, 5, 5, 5, 5, 5, 5, 5, 2}, {8, 8, 8, 8, 8, 8, 8, 8, 8, 8}, {6, 6, 6, 6, 6, 7}, {}, {21, 21, 21, 22, 22, 21, 22, 23, 23, 23, 23, 23, 23}, {15, 16, 17, 17, 16, 15}, {18, 19, 19, 19, 20, 20, 19, 20, 20}}

func (p *pet) stopJump() {
	if p.jumpFrame == 0 {
		return
	}
	p.jumpFrame = 0
	p.poseGroup = ""
	u("SetTimer", p.hwnd, 1, 140, 0)
	p.draw(0, false)
}

func (p *pet) stopTap() {
	if len(p.tap) > 0 {
		p.tap = nil
		p.poseGroup = ""
		u("SetTimer", p.hwnd, 1, 140, 0)
		p.draw(0, false)
	}
}
func (p *pet) react(at pt) {
	p.stopJump()
	p.step, p.wait = 0, 0
	p.seq = nil
	dx := float64(at.x-p.pos.x)/float64(p.w) - .5
	dy := .5 - float64(at.y-p.pos.y)/float64(p.h)
	p.tapLeft = dx < 0
	p.poseGroup = play.TapGroup
	p.tap = frames[p.idx].Tap(packDirs[p.idx], play.TapChoice(dx, dy, rand.IntN(2)))
	p.redraw()
	u("SetTimer", p.hwnd, 1, 40, 0)
}
func (p *pet) play(i int) {
	p.stopTap()
	p.stopJump()
	p.poseGroup = play.DailyGroup
	p.dailyID = play.DailyID + i
	p.mirrorWave = false
	p.step = 0
	p.wait = 0
	p.nap = i == 3
	p.seq = actions[i]
	if i == 6 {
		p.poseGroup = play.JumpGroup
		// Only allocate the extra drawings for a character that actually
		// jumps. A pack without the full strip keeps its original sequence.
		if p.jump == nil {
			p.jump = play.LoadDailyJump(packDirs[p.idx])
		}
		if len(p.jump) == play.DailyJumpFrames {
			p.seq = nil
			p.jumpFrame = 1
			p.redraw()
			u("SetTimer", p.hwnd, 1, 40, 0)
			return
		}
	}
	if i == 4 {
		p.step = 18
		p.dir = 1
		work := monitor(p.hwnd).Work
		if p.pos.x+p.w/2 > (work.l+work.r)/2 {
			p.dir = -1
		}
	}
}
func (p *pet) waveBack(facing int) {
	if p.nap || p.step != 0 || p.jumpFrame != 0 || len(p.tap) != 0 || len(p.seq) != 0 || p.last > 2 ||
		(current != nil && slices.Contains(current.actors, p)) {
		return
	}
	p.play(0)
	p.mirrorWave = (facing > 0) != (names[p.idx] == "sprout")
	p.seq = []int{0, 3, 4, 3, 4, 3, 2, 2}
}

func (p *pet) tick() {
	if !p.shown {
		return
	}
	if len(p.tap) > 0 {
		if len(p.tap) == 1 {
			p.stopTap()
		} else {
			p.tap = p.tap[1:]
			p.redraw()
		}
		return
	}
	if p.jumpFrame > 0 {
		if p.jumpFrame == len(p.jump) {
			p.stopJump()
		} else {
			p.jumpFrame++
			p.redraw()
		}
		return
	}
	if p.step > 0 {
		if active != nil {
			return
		}
		area := monitor(p.hwnd).Work
		width := p.w
		dx := width / 10
		if p.pos.x+width+dx >= area.r {
			p.dir = -1
		}
		if p.pos.x-dx < area.l {
			p.dir = 1
		}
		want := max(area.l-p.pos.x, min(area.r-p.pos.x-width, int32(p.dir)*dx))
		boxes, peers := p.neighbours()
		feet := petBox(p.pos, pt{p.w, p.h}).Union(p.poseBox(false))
		step, blocker := play.WalkStep(feet, int(want), boxes)
		p.pos.x += int32(step)
		if blocker >= 0 {
			peers[blocker].waveBack(-p.dir)
			p.play(0)
			p.mirrorWave = (p.dir > 0) != (names[p.idx] == "sprout")
			p.draw(0, false)
			return
		}
		p.draw(9+(18-p.step)%6, p.dir < 0)
		p.step--
		return
	}
	if len(p.seq) > 0 {
		slot := p.seq[0]
		p.draw(slot, p.mirrorWave && (slot == 3 || slot == 4))
		p.seq = p.seq[1:]
		return
	}
	if p.nap {
		return
	}
	if p.wait == 0 {
		p.poseGroup = ""
		p.draw(0, false)
	}
	p.wait++
	if options.Mode >= 2 && !menuOpen && current == nil {
		var cur pt
		u("GetCursorPos", ptr(&cur))
		near := cur.x >= p.pos.x && cur.y >= p.pos.y && cur.x <= p.pos.x+p.w && cur.y <= p.pos.y+p.h
		entered := near && !p.mouseNear
		p.mouseNear = near
		if entered && time.Now().After(p.greetAfter) && !options.Interaction.Hidden[play.DailyID] {
			p.greetAfter = time.Now().Add(14 * time.Second)
			p.play(0)
			return
		}
	}
	// The seated timer ticks every 140 ms. Stagger the actors' expressions.
	switch (p.wait + 7*p.idx) % 53 {
	case 14, 49:
		p.draw(1, false)
	case 30:
		p.draw(2, false)
	case 15, 34, 50:
		p.draw(0, false)
	}
	if p.wait == 220 && options.Mode > 1 {
		if n, ok := options.Interaction.Hidden.Daily([]int{0, 1, 2}); ok {
			p.play(n)
		}
	}
}
func export(orca bool, pair []*pet) error {
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		root = filepath.Join(home, ".codex")
	}
	root = filepath.Join(root, "pets")
	if orca {
		root = filepath.Join(home, "Downloads", "PanePals-Orca")
	}
	if len(pair) == 2 {
		if pair[0].idx > pair[1].idx {
			pair[0], pair[1] = pair[1], pair[0]
		}
		path, err := play.Export(play.Cast{frames[pair[0].idx], frames[pair[1].idx]}, root, orca)
		if err == nil && orca {
			return exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), path).Start()
		}
		return err
	}
	count := 0
	for i, id := range names {
		if _, err := readDirFile(packDirs[i], "spritesheet.webp"); err != nil {
			continue
		}
		count++
		dir := filepath.Join(root, id)
		if orca {
			dir += ".codex-pet"
		}
		if e = os.MkdirAll(dir, 0755); e != nil {
			return e
		}
		for _, file := range []string{"spritesheet.webp", "pet.json"} {
			data, e := readDirFile(packDirs[i], file)
			if e != nil {
				return e
			}
			target := filepath.Join(dir, file)
			if b, err := os.ReadFile(target); err == nil {
				if bytes.Equal(data, b) {
					continue
				}
				return fmt.Errorf("已有不同版本，已保留原文件 %s", target)
			}
			f, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if e != nil {
				return e
			}
			_, e = f.Write(data)
			err := f.Close()
			if e != nil {
				return e
			}
			if err != nil {
				return err
			}
		}
	}
	if count == 0 {
		return fmt.Errorf("请先添加带有配套动画表的本地形象")
	}
	if orca {
		return exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), root).Start()
	}
	return nil
}

const regPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func login(change bool) (bool, error) {
	var key syscall.Handle
	access := uint32(1)
	if change {
		access = 3
	}
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, syscall.StringToUTF16Ptr(regPath), 0, access, &key); e != nil {
		return false, e
	}
	defer syscall.RegCloseKey(key)
	var size uint32
	name := syscall.StringToUTF16Ptr("PanePals")
	on := syscall.RegQueryValueEx(key, name, nil, nil, nil, &size) == nil
	if !change {
		return on, nil
	}
	dll := syscall.NewLazyDLL("advapi32.dll")
	var ret uintptr
	if on {
		ret = call(dll, "RegDeleteValueW", uintptr(key), ptr(name))
	} else {
		path, e := os.Executable()
		if e != nil {
			return false, e
		}
		val := syscall.StringToUTF16(`"` + path + `"`)
		ret = call(dll, "RegSetValueExW", uintptr(key), ptr(name), 0, 1, ptr(&val[0]), uintptr(len(val)*2))
		runtime.KeepAlive(val)
	}
	runtime.KeepAlive(name)
	if ret != 0 {
		return on, syscall.Errno(ret)
	}
	return !on, nil
}
func (p *pet) menu() {
	menuOpen = true
	defer func() { menuOpen = false; schedule() }()
	var pt pt
	u("GetCursorPos", ptr(&pt))
	m := u("CreatePopupMenu")
	defer u("DestroyMenu", m)
	group := func(parent uintptr, title string) uintptr {
		sub := u("CreatePopupMenu")
		u("AppendMenuW", parent, 16, sub, str(title))
		return sub
	}
	add := func(parent, id uintptr, label string, checked bool) {
		var flag uintptr
		if checked {
			flag = 8
		}
		u("AppendMenuW", parent, flag, id, str(label))
	}
	actors := p.participants()
	exitTeam := actors
	if current != nil && len(current.actors) == 2 {
		exitTeam = current.actors
	}
	separator := func(parent uintptr) { u("AppendMenuW", parent, 2048, 0, 0) }
	const commandBase = 6000
	var commands []func()
	action := func(parent uintptr, name string, checked bool, fn func()) {
		add(parent, commandBase+uintptr(len(commands)), name, checked)
		commands = append(commands, fn)
	}
	daily := []string{"挥挥手", "打招呼", "送颗心", "睡一会儿", "走几步", "画给你看", "跳一跳", "捉迷藏"}
	labels := map[int]string{
		play.Swing: "荡秋千", play.Slide: "滑滑梯", play.Bounce: "跳蹦床", play.Dig: "挖沙", play.Castle: "堆沙堡", play.Kite: "放风筝", play.Hide: "花园躲猫猫", play.Taiji: "太极拳", play.Baji: "八极拳",
		play.PeekLeft: "外侧 · 左侧探头", play.PeekRight: "外侧 · 右侧探头", play.Treasure: "下沿 · 挖宝", play.NapTop: "靠窗睡觉", play.Hang: "悬挂秋千",
		play.InsideLeft: "内侧 · 左侧探头", play.InsideRight: "内侧 · 右侧探头", play.Hammock: "吊床睡觉", play.SwingStand: "支架秋千",
		play.HighFive: "碰个掌", play.Forehead: "碰额头笑倒", play.PushHang: "推悬挂秋千", play.PushStand: "推支架秋千",
	}
	for _, v := range sports {
		labels[v.Kind] = v.label
	}
	for _, v := range starEdges {
		labels[v.Kind] = "屏幕 · " + v.label
	}
	exitActions := [len(play.ExitActions)]string{"踩云", "骑滑板车", "钻花丛", "乘纸飞机", "坐泡泡", "乘星星列车", "钻魔术帽"}
	for i, k := range play.ExitActions {
		labels[k] = "退场 · " + exitActions[i]
	}
	for i, label := range daily {
		labels[play.DailyID+i] = "日常 · " + label
	}
	for _, cuts := range play.Duets {
		for _, cut := range cuts {
			if cut.Code >= 100 {
				labels[cut.Code] = cut.Title
			}
		}
	}
	prefs := &options.Interaction
	playing := -1
	if current != nil {
		playing = current.scene.Code()
	} else if p.poseGroup == play.DailyGroup || p.poseGroup == play.JumpGroup {
		playing = p.dailyID
	}
	mark := func(parent uintptr, id int, suffix string) {
		name := "加入待改进"
		if prefs.Improve[id] {
			name = "移出待改进"
		}
		action(parent, name+suffix, false, func() {
			prefs.Improve.Toggle(id)
			savePlay()
		})
		base := play.Family(id)
		name = "隐藏并跳过随机"
		if prefs.Hidden[base] {
			name = "恢复随机"
		}
		action(parent, name+" · "+labels[base], false, func() {
			prefs.Hidden.Toggle(base)
			if prefs.Hidden[base] && base == play.Family(playing) {
				if current != nil {
					stopShow()
				} else {
					p.stopJump()
					p.step, p.wait = 0, 0
					p.seq = nil
					p.nap = false
					p.poseGroup = ""
					p.draw(0, false)
				}
			}
			savePlay()
		})
	}
	if name, ok := labels[playing]; ok {
		mark(m, playing, " · "+name)
		separator(m)
	}
	for _, section := range []struct {
		title string
		ids   play.Marks
	}{{"待改进", prefs.Improve}, {"已隐藏", prefs.Hidden}} {
		var ids []int
		for id := range labels {
			if section.ids[id] {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		sub := group(m, fmt.Sprintf("%s（%d）", section.title, len(ids)))
		if len(ids) == 0 {
			u("AppendMenuW", sub, 1, 0, str("播放时右键即可添加"))
		}
		for _, id := range ids {
			item := group(sub, labels[id])
			action(item, "预览一次", false, func() {
				stopShow()
				if id >= play.DailyID {
					p.play(id - play.DailyID)
					return
				}
				startGame(actors, id, false)
				if current != nil {
					current.run = play.Run{}
				}
			})
			mark(item, id, "")
		}
	}
	separator(m)
	actionsMenu := group(m, "日常动作")
	for _, i := range []int{4, 6, 7, 0, 1, 2, 5, 3} {
		if i == 0 || i == 3 {
			separator(actionsMenu)
		}
		add(actionsMenu, uintptr(i+1), daily[i], false)
	}
	duo := len(actors) == 2
	suffix := " · 单人"
	if duo {
		suffix = " · 双人"
	}
	games, sportMenu := group(m, "游乐场"+suffix), group(m, "运动场"+suffix)
	if duo {
		for _, cut := range play.Duets[play.IdleMeeting][:2] {
			add(games, uintptr(2000+cut.Code), "相遇 · "+cut.Title, false)
		}
		separator(games)
	}
	kinds := play.Games
	for _, k := range kinds {
		parent := games
		if play.Sport(k) || k == play.Taiji || k == play.Baji {
			parent = sportMenu
		}
		if k == play.Dig || k == play.Taiji {
			separator(parent)
		}
		if duo {
			sub := group(parent, labels[k])
			cuts := play.Duets[k]
			for i := len(cuts) - 1; i >= 0; i-- {
				add(sub, uintptr(2000+cuts[i].Code), cuts[i].Title, false)
			}
		} else {
			add(parent, uintptr(2000+k), labels[k], false)
		}
	}
	visible := 0
	for _, other := range pets {
		if other.shown {
			visible++
		}
	}
	if duo && visible == 2 {
		solo := group(games, "单人开场 · 等搭档加入")
		for _, k := range kinds {
			if k == play.Bag || k == play.Taiji {
				separator(solo)
			}
			add(solo, uintptr(1000+k), labels[k], false)
		}
	}
	screens, windows := group(m, "屏幕边缘"), group(m, "窗口边缘")
	// Retain IDs into the drag tables. Only presentation order changes.
	for j, sub := range []uintptr{screens, group(windows, "窗口内侧"), group(windows, "窗口外侧")} {
		pool, base := edges, 3000
		if j == 0 {
			pool, base = screenEdges, 3100
		}
		for _, side := range []int{play.Left, play.Right, play.Top, play.Bottom} {
			if side != play.Left {
				separator(sub)
			}
			for i, a := range pool {
				if a.Inside == (j < 2) && a.Side == side {
					add(sub, uintptr(base+i), a.label, false)
				}
			}
			if duo {
				for i, a := range pushes(j < 2) {
					if a.Side == side {
						add(sub, uintptr(3200+j*2+i), a.label, false)
					}
				}
			}
		}
	}
	separator(m)
	controls := group(m, "互动设置")
	u("AppendMenuW", controls, 1, 0, str("自动互动 · 按住 Shift 再右键标记或隐藏"))
	playback := func(parent uintptr) {
		restart := func() {
			savePlay()
			if current != nil {
				current.restartPlayback()
			}
		}
		modes := group(parent, "双人播放 · "+play.PlaybackNames[prefs.ModeIndex()])
		for i, label := range play.PlaybackNames {
			action(modes, label, prefs.ModeIndex() == i, func() { prefs.Mode = i; restart() })
		}
		duration := func(n int) string {
			if n == 0 {
				return "不限时"
			}
			if n < 60 {
				return fmt.Sprintf("%d 秒", n)
			}
			return fmt.Sprintf("%d 分钟", n/60)
		}
		limits := group(parent, "互动时长上限 · "+duration(prefs.Limit()))
		for _, seconds := range play.TimeLimits {
			action(limits, duration(seconds), prefs.Limit() == seconds, func() {
				prefs.Seconds = seconds
				if seconds > 0 && prefs.ModeIndex() == play.PlaybackDefault {
					prefs.Mode = play.PlaybackRepeat
				}
				restart()
			})
		}
		distance := group(parent, fmt.Sprintf("双人运动间距 · %d%%", prefs.Spacing()))
		u("AppendMenuW", distance, 1, 0, str("按住 Shift 左右拖动任一角色"))
		separator(distance)
		for i, name := range []string{"最近", "较近", "适中", "较远", "远", "最远"} {
			n := i * 20
			action(distance, fmt.Sprintf("%s · %d%%", name, n), prefs.Spacing() == n, func() {
				prefs.Distance = &n
				if current != nil && current.duoCourt() {
					current.setSpacing(n, petBox(current.pos, current.size))
				}
				savePlay()
			})
		}
	}
	playback(controls)
	if current != nil && len(current.actors) == 2 && !play.IsExit(current.scene.Kind) {
		playback(m)
	}
	add(controls, 60, "拖到窗口或屏幕边缘吸附", !options.SnapOff)
	positions := group(controls, "互动位置")
	for i, name := range []string{"顶部", "中部", "底部"} {
		height := options.Position.Height
		add(positions, uintptr(94+i), name, height != nil && *height == float64(i)/2 || height == nil && i == 2)
	}
	strategies := group(controls, "随机编排 · "+modeNames[options.Mode])
	add(strategies, 70, "随机演一场", false)
	separator(strategies)
	for i, name := range modeNames {
		add(strategies, uintptr(71+i), name, i == options.Mode)
	}
	const frequencyID = 4000
	frequencies := []string{"偶尔", "每次", "关闭"}
	rate := options.DuoExit.Frequency
	if rate < 0 || rate >= len(frequencies) {
		rate = play.ExitOccasional
	}
	rates := group(controls, "退场频率 · "+frequencies[rate])
	for i, label := range frequencies {
		if i == play.ExitOccasional {
			label += " · 每 4 场，至少间隔 90 秒"
		}
		add(rates, uintptr(frequencyID+i), label, i == rate)
	}
	exitModes := [...]string{"随机", "关闭", "指定组合"}
	const exitModeID = 4100
	const exitActionID = exitModeID + len(exitModes)
	const previewExitID = exitActionID + 2*len(exitActions)
	if len(exitTeam) == 2 {
		mode := options.DuoExit.Mode
		if mode < 0 || mode >= len(exitModes) {
			mode = play.ExitRandom
		}
		exits := group(controls, "双人退场 · "+exitModes[mode])
		for i, label := range exitModes {
			add(exits, uintptr(exitModeID+i), label, i == mode)
		}
		u("AppendMenuW", exits, 2048, 0, 0)
		for i, actor := range exitTeam {
			selected := slices.Index(play.ExitActions[:], options.DuoExit.Action(names[actor.idx]))
			sub := group(exits, titles[actor.idx]+" · "+exitActions[selected])
			for j, label := range exitActions {
				add(sub, uintptr(exitActionID+i*len(exitActions)+j), label, selected == j)
			}
		}
		if current == nil {
			add(exits, uintptr(previewExitID), "预览指定组合", false)
		}
	}
	const sampleID = 4200
	if current == nil {
		samples := group(controls, "预览退场")
		for i, label := range exitActions {
			add(samples, uintptr(sampleID+i), label, false)
		}
	}
	if current != nil {
		if current.movable() && len(current.actors) == 2 {
			add(m, 98, "交换分工", false)
		}
		add(m, 97, "结束互动", false)
	}
	u("AppendMenuW", m, 2048, 0, 0)
	styles := group(m, "切换画风 · "+play.Styles[max(0, play.StyleIndex(options.ArtStyle))].Label)
	for i, style := range play.Styles {
		if _, ok := play.StyleDirs(packsRoot, style.Key, names); ok {
			add(styles, uintptr(artStyleID+i), style.Label, options.ArtStyle == style.Key)
		}
	}
	add(styles, uintptr(artStyleID+len(play.Styles)), "打开画风目录", false)
	packs := group(m, "角色与形象")
	for i, o := range pets {
		if o != p {
			add(packs, uintptr(100+i), "显示 · "+titles[i], o.shown)
		}
	}
	add(packs, 16, "打开形象目录（重启载入）", false)
	if len(actors) == 2 {
		add(packs, 30, "安装双人组合到 Codex", false)
		add(packs, 31, "导出双人组合给 Orca", false)
	}
	add(packs, 13, "安装单人形象到 ChatGPT / Codex", false)
	add(packs, 14, "打开 Orca 导入目录", false)
	settings := group(m, "外观与配置")
	sizes := group(settings, "大小设置")
	sub := group(sizes, fmt.Sprintf("待机大小 · %d px", p.h))
	for i, v := range play.Heights {
		label := fmt.Sprintf("%d px", v)
		if i == 0 {
			label = "自动（按屏幕分辨率）"
		}
		add(sub, uintptr(i+40), label, preset == v)
	}
	const resetSizeID, animationSizeID = 4299, 4300
	groups := []struct {
		key   play.AnimationGroup
		label string
	}{
		{play.DailyGroup, "日常动作"}, {play.JumpGroup, "跳一跳"}, {play.TapGroup, "点击回应"},
		{play.MeetingGroup, "双人相遇"}, {play.PlaygroundGroup, "游乐场"}, {play.SportsGroup, "运动场"},
		{play.ScreenGroup, "屏幕边缘"}, {play.WindowGroup, "窗口边缘"}, {play.ExitGroup, "退场"},
	}
	const count = len(play.AnimationSizes)
	for i, category := range groups {
		if i == 0 || category.key == play.MeetingGroup {
			separator(sizes)
		}
		selected := options.AnimationSizes.Percent(category.key)
		addChoices := func(parent uintptr) {
			sub := group(parent, fmt.Sprintf("%s · %d%%", category.label, selected))
			for j, percent := range play.AnimationSizes {
				label := fmt.Sprintf("%d%%", percent)
				if percent == 100 {
					label += " · 跟随待机（默认）"
				}
				add(sub, uintptr(animationSizeID+i*count+j), label, percent == selected)
			}
		}
		addChoices(sizes)
		if current != nil && category.key == current.group() {
			addChoices(m)
		}
	}
	separator(sizes)
	add(sizes, resetSizeID, "所有动画恢复 100%", false)
	add(settings, 11, "回到右下角", false)
	on, _ := login(false)
	add(settings, 12, "登录时启动", on)
	add(settings, 17, "后台自动更新 · "+version, auto())
	add(m, 15, "退出 PanePals", false)
	u("SetForegroundWindow", p.hwnd)
	pause := time.Now()
	cmd := u("TrackPopupMenu", m, 0x102, uintptr(pt.x), uintptr(pt.y), 0, p.hwnd, 0)
	if current != nil {
		elapsed := time.Since(pause)
		current.start = current.start.Add(elapsed)
		if !current.run.Deadline.IsZero() {
			current.run.Deadline = current.run.Deadline.Add(elapsed)
		}
	}
	if cmd >= commandBase && cmd < commandBase+uintptr(len(commands)) {
		commands[cmd-commandBase]()
		return
	}
	if cmd == resetSizeID || cmd >= animationSizeID && cmd < animationSizeID+uintptr(len(groups)*count) {
		var changed play.AnimationGroup
		if cmd == resetSizeID {
			options.AnimationSizes = nil
		} else {
			n := int(cmd) - animationSizeID
			changed = groups[n/count].key
			if options.AnimationSizes == nil {
				options.AnimationSizes = make(play.AnimationScales)
			}
			options.AnimationSizes[changed] = play.AnimationSizes[n%count]
		}
		savePlay()
		for _, actor := range pets {
			if actor.shown && actor.poseGroup != "" && (changed == "" || actor.poseGroup == changed) &&
				(current == nil || !slices.Contains(current.actors, actor)) {
				actor.redraw()
			}
		}
		if current != nil && (changed == "" || current.group() == changed) {
			if current.edge == nil {
				current.sizeFree(petBox(current.pos, current.size))
				if !play.IsExit(current.scene.Kind) && (len(current.actors) == 2 || play.Sport(current.scene.Kind)) {
					current.positionFree()
				}
			}
			current.render()
		}
		return
	}
	if cmd >= sampleID && cmd < sampleID+uintptr(len(exitActions)) {
		begin(actors, play.ExitActions[cmd-sampleID], nil, false)
		return
	}
	if cmd >= frequencyID && cmd < frequencyID+uintptr(len(frequencies)) {
		options.DuoExit.Frequency = int(cmd) - frequencyID
		savePlay()
		return
	}
	if exitCmd := int(cmd); len(exitTeam) == 2 && exitCmd >= exitModeID && exitCmd <= previewExitID {
		switch {
		case exitCmd == previewExitID:
			startShow(exitTeam, options.DuoExit.Action(names[exitTeam[0].idx]), nil, false, false,
				options.DuoExit.Action(names[exitTeam[1].idx]))
			return
		case exitCmd < exitActionID:
			options.DuoExit.Mode = exitCmd - exitModeID
		default:
			n := exitCmd - exitActionID
			actor := exitTeam[n/len(exitActions)]
			options.DuoExit.Set(names[actor.idx], play.ExitActions[n%len(exitActions)])
		}
		savePlay()
		return
	}
	if cmd == 98 && current != nil && len(current.actors) == 2 {
		s := current
		if s.edge != nil {
			s.edge.impact = false
		}
		startShow([]*pet{s.actors[1], s.actors[0]}, s.scene.Code(), s.edge, false, true)
		return
	}
	if cmd >= 94 && cmd <= 96 {
		ratio := float64(cmd-94) / 2
		options.Position.Height = &ratio
		if current != nil && current.movable() {
			current.reposition()
		}
		savePlay()
		return
	}
	if cmd != 0 {
		stopShow()
	}
	if cmd != 97 {
		p.handleMenu(cmd, actors)
	}
}

const artStyleID = 5000

func switchStyle(key string) bool {
	next, dirs, err := play.StyledCast(packsRoot, key, names)
	if err != nil {
		return false
	}
	frames, packDirs, options.ArtStyle = next, dirs, key
	for _, p := range pets {
		p.stopTap()
		p.stopJump()
		p.jump = nil
		p.play(0)
		p.draw(0, false)
	}
	return true
}

func (p *pet) handleMenu(cmd uintptr, actors []*pet) {
	if cmd == uintptr(artStyleID+len(play.Styles)) {
		dir := filepath.Join(packsRoot, "..", "Styles")
		if os.MkdirAll(dir, 0700) != nil || exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), dir).Start() != nil {
			notice("无法打开画风目录。")
		}
		return
	}
	if cmd >= artStyleID && cmd < uintptr(artStyleID+len(play.Styles)) {
		key := play.Styles[cmd-artStyleID].Key
		if key == options.ArtStyle {
			return
		}
		if !switchStyle(key) {
			notice("无法载入这套画风，请检查本地形象文件。已保留当前画风。")
			return
		}
		savePlay()
		return
	}
	if cmd >= 1000 && cmd < 1000+play.SceneCount {
		k := int(cmd) - 1000
		startGame(actors[:1], k, false)
		if current != nil {
			current.waitForPartner = true
			if current.edge != nil {
				current.edge.pinned = true
			}
		}
		return
	}
	if cmd >= 2000 && play.ValidScene(int(cmd)-2000) {
		startGame(actors, int(cmd)-2000, false)
		return
	}
	if cmd >= 3200 && cmd < 3206 && len(actors) == 2 {
		i := int(cmd) - 3200
		k := pushes(i < 4)[i%2]
		var edge *target
		if i < 2 {
			edge = findDisplay(p, []activity{k}, nil, true)
		} else {
			edge = findEdge(p, []activity{k}, nil, true)
		}
		if edge == nil {
			notice("此边缘没有足够的可见空间。")
			return
		}
		begin(actors, k.Kind, edge, false)
		return
	}
	if cmd >= 3100 && cmd < 3100+uintptr(len(screenEdges)) {
		if a := findDisplay(p, screenEdges[cmd-3100:cmd-3099], nil, true); a != nil {
			begin(actors, a.Kind, a, false)
		}
		return
	}
	if cmd >= 3000 && cmd < 3000+uintptr(len(edges)) {
		if a := findEdge(p, edges[cmd-3000:cmd-2999], nil, true); a != nil {
			begin(actors, a.Kind, a, false)
		} else {
			notice("此边缘没有足够的可见空间。全屏时请选择窗口内侧。")
		}
		return
	}
	switch cmd {
	case 0:
		return
	case 60:
		options.SnapOff = !options.SnapOff
		savePlay()
	case 70:
		choose(actors, false)
	case 71, 72, 73, 74, 75:
		options.Mode = int(cmd) - 71
		savePlay()
	case 30, 31:
		if err := export(cmd == 31, actors); err != nil {
			notice(err.Error())
		} else if cmd == 30 {
			notice("已安装「双人搭档」，请在 Codex 的伙伴设置中选择。")
		} else {
			notice("请在 Orca 中导入此文件夹的 pet.json。")
		}
	case 16:
		exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), packsRoot).Start()
	case 17:
		if auto() {
			os.WriteFile(disabled(), nil, 0600)
		} else {
			os.Remove(disabled())
		}
	default:
		if cmd >= 40 && cmd < 40+uintptr(len(play.Heights)) {
			resizeAll(play.Heights[cmd-40])
			return
		}
		if cmd <= 8 {
			p.play(int(cmd) - 1)
			return
		}
		if cmd < 100 || cmd-100 >= uintptr(len(pets)) {
			return
		}
		o := pets[cmd-100]
		o.shown = !o.shown
		if o.shown {
			o.makeRoom(monitor(o.hwnd).Work)
			o.redraw()
			u("ShowWindow", o.hwnd, 4)
		} else {
			u("ShowWindow", o.hwnd, 0)
			o.stopJump()
		}
	case 11:
		for _, q := range pets {
			q.moveHome()
			q.draw(0, false)
			q.play(0)
		}
	case 12:
		if _, e := login(true); e != nil {
			notice(e.Error())
		}
	case 13, 14:
		if e := export(cmd == 14, nil); e != nil {
			notice(e.Error())
		} else if cmd == 14 {
			notice("在 Orca 桌宠菜单中选择导入，选中 .codex-pet 文件夹内的 pet.json。")
		} else {
			notice("已安装。重新打开支持本地桌宠的 ChatGPT / Codex，在个性化设置里选择桌宠。")
		}
	case 15:
		u("PostQuitMessage", 0)

	}
}

var active *pet
var anchor, base, original pt
var moved bool

func proc(hwnd uintptr, message uint32, w, l uintptr) uintptr {
	for _, p := range pets {
		if p == nil || hwnd != p.hwnd {
			continue
		}
		switch message {
		case 0x113:
			if menuOpen {
				return 0
			}
			if p.idx == 0 {
				automatic()
			}
			if current != nil {
				if current.actors[0] == p {
					current.render()
					return 0
				}
				if len(current.actors) == 2 && current.actors[1] == p {
					return 0
				}
			}
			if p == active && moved {
				p.pulse()
			} else if p != active {
				p.tick()
			}
			return 0
		case 0x201:
			p.stopTap()
			schedule()
			if current != nil && current.actors[0] == p && current.edge == nil && !current.movable() {
				current.leave(false)
				return 0
			}
			active = p
			original = p.pos
			dragChoices = visibleEdges(edges)
			rand.Shuffle(len(dragChoices), func(i, j int) { dragChoices[i], dragChoices[j] = dragChoices[j], dragChoices[i] })
			base = p.pos
			if current != nil && current.actors[0] == p && current.movable() {
				base = current.pos
			}
			moved = false
			u("GetCursorPos", ptr(&anchor))
			if s := current; s != nil && s.actors[0] == p {
				s.spacingSign = 0
				if s.duoCourt() && u("GetKeyState", 0x10)&0x8000 != 0 {
					s.spacingSign = 1
					if anchor.x < s.pos.x+s.size.x/2 {
						s.spacingSign = -1
					}
					s.spacingStart = options.Interaction.Spacing()
					s.dragFrame = petBox(s.pos, s.size)
				}
			}
			u("SetCapture", hwnd)
			return 0
		case 0x200:
			if active == p {
				var cur pt
				u("GetCursorPos", ptr(&cur))
				dx, dy := cur.x-anchor.x, cur.y-anchor.y
				if moved || dx*dx+dy*dy > 12 {
					if current != nil && current.actors[0] == p && current.movable() {
						moved = true
						if s := current; s.spacingSign != 0 {
							n := play.DragSpacing(s.dragFrame, s.bounds, s.spacingStart, int(dx)*s.spacingSign)
							s.setSpacing(n, s.dragFrame)
						} else {
							current.dragTo(pt{base.x + dx, base.y + dy})
						}
						return 0
					}
					if current != nil && current.actors[0] == p {
						stopShow()
						base = pt{anchor.x - p.w/2, anchor.y - p.h/2}
					}
					if !moved {
						p.stopJump()
						if p.poseGroup != "" {
							p.poseGroup = ""
							p.draw(p.last, false)
						}
						if !options.SnapOff {
							u("SetTimer", p.hwnd, 1, 45, 0)
						}
					}
					moved = true
					p.step = 0
					p.pos = pt{base.x + dx, base.y + dy}
					u("SetWindowPos", hwnd, 0, uintptr(p.pos.x), uintptr(p.pos.y), 0, 0, 21)
					p.hint(cur)
				}
			}
			return 0
		case 0x202:
			if active == p {
				if current != nil && current.actors[0] == p && current.movable() && (moved || current.spacingSign != 0) {
					current.releaseDrag()
					return 0
				}
				var match *meeting
				if moved {
					var cur pt
					u("GetCursorPos", ptr(&cur))
					p.hint(cur)
					match = invitation
				}
				link := candidate
				hideHint()
				active = nil
				if moved {
					u("SetTimer", p.hwnd, 1, 140, 0)
				}
				u("ReleaseCapture")
				if match != nil {
					p.join(match)
					return 0
				}
				if current != nil && current.actors[0] == p {
					current.leave(false)
					return 0
				}
				if moved {
					m := monitor(hwnd)
					p.size(m)
					p.pos.x = max(m.Work.l, min(p.pos.x, m.Work.r-p.w))
					p.pos.y = max(m.Work.t, min(p.pos.y, m.Work.b-p.h))
					p.makeRoom(m.Work)
					p.draw(p.last, false)
					if link != nil {
						begin([]*pet{p}, link.Kind, link, false)
					}
				} else {
					if p.nap {
						p.nap = false
						p.seq = []int{1, 0}
					} else if rand.IntN(2) == 0 {
						p.react(anchor)
					} else {
						p.play(1)
						p.poseGroup = play.TapGroup
					}
				}
			}
			return 0
		case 0x215:
			if active == p && current != nil && current.actors[0] == p && current.movable() {
				active = nil
				if moved {
					savePlay()
				}
				return 0
			}
			if active == p {
				hideHint()
				active = nil
				if moved {
					u("SetTimer", p.hwnd, 1, 140, 0)
				}
			}
			return 0
		case 0x205:
			p.menu()
			return 0
		case 0x10:
			u("PostQuitMessage", 0)
			return 0
		case 0x7e:
			stopShow()
			u("SystemParametersInfoW", 48, 0, ptr(&area), 0)
			p.moveHome()
			if p.jumpFrame > 0 {
				p.redraw()
			} else {
				p.draw(0, false)
			}
			return 0
		}
	}
	return u("DefWindowProcW", hwnd, uintptr(message), w, l)
}
func main() {
	runtime.LockOSThread()
	if len(os.Args) == 3 && os.Args[1] == "--verify-feed" {
		manifest, _ := os.ReadFile(os.Args[2])
		path, _ := os.Executable()
		data, _ := os.ReadFile(path)
		if !verified(manifest, data) || verified(manifest, append(data, 0)) {
			os.Exit(1)
		}
		fmt.Println("Release verified and tamper check passed")
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--install-pair" {
		loadPacks()
		if len(frames) != 2 {
			os.Exit(2)
		}
		a := []*pet{{idx: 0}, {idx: 1}}
		if export(false, a) != nil {
			os.Exit(3)
		}
		home, e := os.UserHomeDir()
		if e != nil {
			os.Exit(4)
		}
		if _, e = play.Export(play.Cast(frames), filepath.Join(home, "Downloads", "PanePals-Orca"), true); e != nil {
			os.Exit(5)
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--verify-scenes" {
		loadPacks()
		if len(frames) == 0 {
			os.Exit(2)
		}
		cast := play.Cast(frames[:min(len(frames), 2)])
		for i := 0; i < play.SceneCount; i++ {
			st := play.New(i, cast, packDirs[:len(cast)]...)
			for _, t := range []float64{0, 1.07, 2.5, st.Duration() - .1} {
				if st.Frame(t).Bounds().Dx() != play.W {
					os.Exit(1)
				}
			}
		}
		if len(cast) == 2 {
			if cast.Sheet().Bounds().Dy() != 1872 {
				os.Exit(2)
			}
		}
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--verify" {
		loadPacks()
		fmt.Println(len(frames), "packs", version)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--updated" {
		time.Sleep(2 * time.Second)
		if path, err := os.Executable(); err == nil {
			os.Remove(path + ".previous")
		}
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	if user.NewProc("SetProcessDpiAwarenessContext").Find() != nil || u("SetProcessDpiAwarenessContext", ^uintptr(3)) == 0 {
		u("SetProcessDPIAware")
	}
	if u("FindWindowW", str("PanePals1"), 0) != 0 {
		notice("桌宠已经在运行了。右键点击任意一个桌宠可以打开菜单。")
		return
	}
	u("SystemParametersInfoW", 48, 0, ptr(&area), 0)
	c := wc{proc: syscall.NewCallback(proc), inst: call(kernel, "GetModuleHandleW", 0), cursor: u("LoadCursorW", 0, 32512), name: str("PanePals1")}
	if u("RegisterClassW", ptr(&c)) == 0 {
		notice("无法注册窗口")
		return
	}
	loadPacks()
	if len(frames) == 0 {
		notice("请先在本机 Packs 目录安装形象包，然后重新启动桌宠。")
		return
	}
	if data, err := os.ReadFile(scaleFile()); err == nil {
		preset, _ = strconv.Atoi(string(data))
	}
	if data, err := os.ReadFile(settingsPath()); err == nil {
		var saved preferences
		if json.Unmarshal(data, &saved) == nil && saved.Mode >= 0 && saved.Mode < len(modeNames) {
			options = saved
		}
	}
	if options.ArtStyle != "" && !switchStyle(options.ArtStyle) {
		options.ArtStyle = ""
	}
	schedule()
	pets = make([]*pet, len(frames))
	go updateLoop()
	for i := range pets {
		p := &pet{idx: i, shown: true}
		p.moveHome()
		p.hwnd = u("CreateWindowExW", 0x80088, c.name, str(titles[i]), 0x80000000, uintptr(p.pos.x), uintptr(p.pos.y), uintptr(p.w), uintptr(p.h), 0, 0, c.inst, 0)
		if p.hwnd == 0 {
			notice("无法创建桌宠窗口")
			return
		}
		pets[i] = p
		p.draw(0, false)
		p.play(0)
		u("ShowWindow", p.hwnd, 4)
		u("SetTimer", p.hwnd, 1, 140, 0)
	}
	var m msg
	for int32(u("GetMessageW", ptr(&m), 0, 0, 0)) > 0 {
		u("TranslateMessage", ptr(&m))
		u("DispatchMessageW", ptr(&m))
	}
}

func readPackFile(id, name string) ([]byte, error) {
	return readDirFile(filepath.Join(packsRoot, id), name)
}
func readDirFile(dir, name string) ([]byte, error) {
	path := filepath.Join(dir, name)
	file, err := os.Lstat(path)
	if err != nil || !file.Mode().IsRegular() || file.Size() > 16<<20 {
		return nil, fmt.Errorf("invalid pack")
	}
	return os.ReadFile(path)
}

func loadPacks() {
	packsRoot = filepath.Join(os.Getenv("LOCALAPPDATA"), "PanePals", "Packs")
	os.MkdirAll(packsRoot, 0700)
	entries, _ := os.ReadDir(packsRoot)
	valid := regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,63}$")
	for _, e := range entries {
		if !e.IsDir() || !valid.MatchString(e.Name()) {
			continue
		}
		var info struct{ ID, DisplayName string }
		b, err := readPackFile(e.Name(), "pet.json")
		if err != nil || json.Unmarshal(b, &info) != nil || info.ID != e.Name() || info.DisplayName == "" || len([]rune(info.DisplayName)) > 40 {
			continue
		}
		dir := filepath.Join(packsRoot, info.ID)
		set, err := play.Load(dir)
		if err != nil {
			continue
		}
		packDirs = append(packDirs, dir)
		frames = append(frames, set)
		names = append(names, info.ID)
		titles = append(titles, info.DisplayName)
	}
}

const asset = "PanePals-windows-x64.exe"
const publicKey = "O3q9VcGeLhISq6MHf1P6JCcZA1VCFyGPXfO41F8RDUE="

func disabled() string { return filepath.Join(packsRoot, "..", "updates.off") }
func auto() bool       { _, err := os.Stat(disabled()); return os.IsNotExist(err) }
func fetch(name string, limit int64) []byte {
	c := http.Client{Timeout: 2 * time.Minute}
	r, err := c.Get("https://github.com/melotusme/PanePals/releases/latest/download/" + name)
	if err != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 || r.Request.URL.Scheme != "https" {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil
	}
	return data
}
func number(s string) int64 {
	parts := regexp.MustCompile("^([0-9]{1,6})[.]([0-9]{1,6})[.]([0-9]{1,6})$").FindStringSubmatch(s)
	if parts == nil {
		return -1
	}
	var n int64
	for _, part := range parts[1:] {
		v, _ := strconv.ParseInt(part, 10, 64)
		n = n*1000000 + v
	}
	return n
}
func updateLoop() {
	time.Sleep(30 * time.Second)
	for {
		if auto() {
			update()
		}
		time.Sleep(6 * time.Hour)
	}
}
func update() {
	manifest := fetch("update.json", 65536)
	var info struct{ Version string }
	if json.Unmarshal(manifest, &info) != nil || number(info.Version) <= number(version) {
		return
	}
	data := fetch(asset, 64<<20)
	if !verified(manifest, data) || !auto() {
		return
	}
	path, err := os.Executable()
	if err != nil {
		return
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".panepals-*.exe")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if file.Close() != nil || err != nil {
		return
	}
	if exec.Command(file.Name(), "--verify").Run() != nil {
		return
	}
	old := path + ".previous"
	if _, err = os.Lstat(old); !os.IsNotExist(err) {
		return
	}
	if os.Rename(path, old) != nil {
		return
	}
	if os.Rename(file.Name(), path) != nil {
		os.Rename(old, path)
		return
	}
	if exec.Command(path, "--updated").Start() != nil {
		os.Remove(path)
		os.Rename(old, path)
		return
	}
	os.Exit(0)
}

func verified(manifest, data []byte) bool {
	var info struct {
		Version string
		Assets  map[string]struct{ Sha256, Signature string }
	}
	if json.Unmarshal(manifest, &info) != nil || number(info.Version) < 0 || len(data) == 0 {
		return false
	}
	a, ok := info.Assets[asset]
	if !ok {
		return false
	}
	key, _ := base64.StdEncoding.DecodeString(publicKey)
	sig, err := base64.StdEncoding.DecodeString(a.Signature)
	return err == nil && ed25519.Verify(key, []byte(asset+"\n"+info.Version+"\n"+a.Sha256), sig) && fmt.Sprintf("%x", sha256.Sum256(data)) == a.Sha256
}
