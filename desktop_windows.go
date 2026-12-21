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
	"strconv"
	"time"

	"fmt"
	"github.com/melotusme/PanePals/play"
	xd "golang.org/x/image/draw"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed .build/sprout/*.png THIRD_PARTY.md
var assets embed.FS
var names, titles []string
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
	var m monitorInfo
	m.Size = uint32(unsafe.Sizeof(m))
	if u("GetMonitorInfoW", u("MonitorFromWindow", hwnd, 2), ptr(&m)) == 0 {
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
	p.paint(frames[p.idx][n], p.pos, pt{p.w, p.h}, mirror)
	p.last = n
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
	xd.ApproxBiLinear.Scale(dest, dest.Rect, im, im.Bounds(), xd.Src, nil)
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
		p.draw(p.last, false)
	}
}

var dwm = syscall.NewLazyDLL("dwmapi.dll")
var modeNames = []string{"仅手动", "安静陪伴", "均衡随机", "活泼互动", "优先玩窗口"}
var rimNames = []string{"左侧探头", "右侧探头", "上沿挖宝", "上沿睡觉", "下沿荡秋千"}

type preferences struct {
	Mode    int
	SnapOff bool
}

var options = preferences{Mode: 2}
var sceneDeck, exitDeck, edgeDeck play.Deck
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
func choose(actors []*pet, auto bool) {
	if options.Mode == 4 || rand.IntN(3) == 0 {
		first := edgeDeck.Draw(play.PeekLeft, play.Fly)
		kinds := []int{first}
		for _, n := range rand.Perm(len(rimNames)) {
			if k := play.PeekLeft + n; k != first {
				kinds = append(kinds, k)
			}
		}
		if link := findEdge(actors[0], kinds, nil, false); link != nil {
			begin(actors, link.kind, link, auto)
			return
		}
	}
	begin(actors, sceneDeck.Draw(0, play.PeekLeft), nil, auto)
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
		if p.nap || p.step > 0 || len(p.seq) > 0 {
			return
		}
		actors = append(actors, p)
	}
	if len(actors) == 0 {
		return
	}
	rand.Shuffle(len(actors), func(i, j int) { actors[i], actors[j] = actors[j], actors[i] })
	if options.Mode == 1 {
		actors[0].play([]int{0, 1, 2, 5, 7}[rand.IntN(5)])
		return
	}
	choose(actors[:min(len(actors), 2)], true)
}

type target struct {
	hwnd     uintptr
	owner    uint32
	kind     int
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
func findEdge(p *pet, kinds []int, drop *pt, pinned bool) *target {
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
				f, delta = play.Distance(k, r, petBox, image.Pt(int(drop.x), int(drop.y)))
			}
			box := play.DockFrame(k, r, work, int(p.h), f)
			if box.Empty() || delta > limit {
				continue
			}
			center := box.Min.Add(box.Size().Div(2))
			blocked := false
			for _, top := range covered {
				if center.In(top) {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			best = &target{id, pid, k, f, pinned}
			if drop == nil {
				return best
			}
			limit = delta
		}
		covered = append(covered, r)
	}
	return best
}
func (p *pet) snap(cur pt) {
	if options.SnapOff {
		return
	}
	kinds := rand.Perm(len(rimNames))
	for i := range kinds {
		kinds[i] += play.PeekLeft
	}
	if link := findEdge(p, kinds, &cur, true); link != nil {
		begin([]*pet{p}, link.kind, link, false)
	}
}
func (s *show) follow() bool {
	a := s.edge
	box, pid := hostBox(a.hwnd)
	if pid != a.owner {
		return false
	}
	frame := play.DockFrame(a.kind, box, monitor(a.hwnd).Work.box(), int(s.actors[0].h), a.fraction)
	if frame.Empty() {
		return false
	}
	s.pos = pt{int32(frame.Min.X), int32(frame.Min.Y)}
	s.size = pt{int32(frame.Dx()), int32(frame.Dy())}
	return true
}
func (s *show) leave() {
	if s.scene.Kind >= play.Fly {
		stopShow()
		return
	}
	if s.edge != nil && s.edge.kind <= play.PeekRight {
		s.size.x *= 2
		a := monitor(s.actors[0].hwnd).Work
		s.size.x = min(s.size.x, a.r-a.l)
		s.size.y = s.size.x * 2 / 3
		s.pos.x = max(a.l, min(a.r-s.size.x, s.pos.x-s.size.x/4))
	}
	s.scene = play.New(exitDeck.Draw(play.Fly, play.SceneCount), s.scene.Cast)
	s.edge = nil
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
	edge      *target
	automated bool
	actors    []*pet
	scene     *play.Stage
	start     time.Time
	pos, size pt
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
	stopShow()
	p := actors[0]
	a := monitor(p.hwnd).Work
	w := min(max(480, p.h*3), a.r-a.l-12, (a.b-a.t-12)*3/2, 1728)
	h := w * 2 / 3
	x := max(a.l, min(a.r-w, p.pos.x+p.w/2-w/2))
	y := max(a.t, min(a.b-h, p.pos.y+p.h-h))
	cast := play.Cast{frames[p.idx]}
	if len(actors) == 2 {
		other := actors[1]
		cast = append(cast, frames[other.idx])
		u("ShowWindow", other.hwnd, 0)
	}
	current = &show{edge, automated, actors, play.New(kind, cast), time.Now(), pt{x, y}, pt{w, h}}
	if automated {
		transparent(p, true)
	}
	u("SetTimer", p.hwnd, 1, 1000/play.FPS, 0)
	current.render()
}
func (s *show) render() {
	t := time.Since(s.start).Seconds()
	if s.edge != nil && !s.follow() {
		stopShow()
		return
	}
	if t >= s.scene.Duration() {
		if s.edge != nil && s.edge.pinned {
			t = math.Mod(t, s.scene.Duration())
		} else {
			s.leave()
			return
		}
	}
	frame := s.scene.Playback(t, s.edge != nil && s.edge.pinned)
	if s.edge != nil && s.edge.kind <= play.PeekRight {
		left := 0
		if s.edge.kind == play.PeekLeft {
			left = play.W / 2
		}
		frame = frame.SubImage(image.Rect(left, 0, left+play.W/2, play.H)).(*image.RGBA)
	}
	s.actors[0].paint(frame, s.pos, s.size, false)
}
func stopShow() {
	if current == nil {
		return
	}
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

var actions = [][]int{{3, 4, 3, 4, 3}, {1, 2, 5, 5, 5, 5, 5, 5, 5, 2}, {8, 8, 8, 8, 8, 8, 8, 8, 8, 8}, {6, 6, 6, 6, 6, 7}, {}, {21, 21, 21, 22, 22, 21, 22, 23, 23, 23, 23, 23, 23}, {15, 16, 17, 17, 16, 15}, {18, 19, 19, 19, 20, 20, 19, 20, 20}}

func (p *pet) play(i int) {
	p.step = 0
	p.wait = 0
	p.nap = i == 3
	p.seq = actions[i]
	if i == 4 {
		p.step = 18
		p.dir = 1
		if p.pos.x > (area.l+area.r)/2 {
			p.dir = -1
		}
	}
}
func (p *pet) tick() {
	if !p.shown {
		return
	}
	if p.step > 0 {
		area := monitor(p.hwnd).Work
		width := p.w
		dx := width / 10
		if p.pos.x+width+dx >= area.r {
			p.dir = -1
		}
		if p.pos.x-dx < area.l {
			p.dir = 1
		}
		p.pos.x += int32(p.dir) * dx
		p.draw(9+(18-p.step)%6, p.dir < 0)
		p.step--
		return
	}
	if len(p.seq) > 0 {
		p.draw(p.seq[0], false)
		p.seq = p.seq[1:]
		return
	}
	if p.nap {
		return
	}
	if p.wait == 0 {
		p.draw(0, false)
	}
	p.wait++
	if options.Mode >= 2 && !menuOpen && current == nil {
		var cur pt
		u("GetCursorPos", ptr(&cur))
		near := cur.x >= p.pos.x && cur.y >= p.pos.y && cur.x <= p.pos.x+p.w && cur.y <= p.pos.y+p.h
		entered := near && !p.mouseNear
		p.mouseNear = near
		if entered && time.Now().After(p.greetAfter) {
			p.greetAfter = time.Now().Add(14 * time.Second)
			p.play(0)
			return
		}
	}
	if p.wait%26 == 0 {
		p.draw(1, false)
	} else if p.wait%26 == 1 {
		p.draw(0, false)
	}
	if p.wait == 220 && options.Mode > 1 {
		p.play(int(call(syscall.NewLazyDLL("kernel32.dll"), "GetTickCount64") % 3))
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
	for _, id := range names {
		if _, err := readPackFile(id, "spritesheet.webp"); err != nil {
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
			data, e := readPackFile(id, file)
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
	add := func(id uintptr, s string, on bool) {
		var flags uintptr
		if on {
			flags = 8
		}
		u("AppendMenuW", m, flags, id, str(s))
	}
	actors := p.participants()
	title := "游乐场 · 单人"
	labels := [play.PeekLeft]string{"荡秋千", "滑滑梯", "跳蹦床", "挖沙", "堆沙堡", "放风筝", "抛接沙包", "花园躲猫猫", "太极拳", "八极拳"}
	if len(actors) == 2 {
		title = "游乐场 · 双人"
		labels = [play.PeekLeft]string{"一起荡秋千 · 另一人推", "排队滑滑梯", "手拉手跳蹦床", "一起挖沙", "一起堆沙堡", "一起放风筝", "互丢沙包", "花园躲猫猫", "双人太极", "双人八极拳"}
	}
	games := u("CreatePopupMenu")
	for i, v := range labels {
		u("AppendMenuW", games, 0, uintptr(20+i), str(v))
	}
	u("AppendMenuW", m, 16, games, str(title))
	edges := u("CreatePopupMenu")
	strategies := u("CreatePopupMenu")
	check := func(v bool) uintptr {
		if v {
			return 8
		}
		return 0
	}
	u("AppendMenuW", edges, check(!options.SnapOff), 60, str("拖到窗口边缘吸附"))
	for i, name := range rimNames {
		u("AppendMenuW", edges, 0, uintptr(61+i), str(name))
	}
	u("AppendMenuW", m, 16, edges, str("窗口互动"))
	u("AppendMenuW", strategies, 0, 70, str("随机演一场"))
	for i, name := range modeNames {
		u("AppendMenuW", strategies, check(i == options.Mode), uintptr(71+i), str(name))
	}
	u("AppendMenuW", m, 16, strategies, str("随机编排 · "+modeNames[options.Mode]))
	sub := u("CreatePopupMenu")
	for i, v := range play.Heights {
		label := fmt.Sprintf("%d px", v)
		if i == 0 {
			label = "自动（按屏幕分辨率）"
		}
		var flag uintptr
		if preset == v {
			flag = 8
		}
		u("AppendMenuW", sub, flag, uintptr(i+40), str(label))
	}
	u("AppendMenuW", m, 16, sub, str(fmt.Sprintf("大小 · %d px", p.h)))
	u("AppendMenuW", m, 2048, 0, 0)
	for i, s := range []string{"挥挥手", "打招呼", "送颗心", "睡一会儿", "走几步", "画给你看", "跳一跳", "捉迷藏"} {
		add(uintptr(i+1), s, false)
	}
	u("AppendMenuW", m, 2048, 0, 0)
	for i, o := range pets {
		if o != p {
			add(uintptr(100+i), "显示"+titles[i], o.shown)
		}
	}
	add(16, "打开形象目录（重启载入）", false)
	add(17, "后台自动更新 · "+version, auto())
	add(11, "回到右下角", false)
	on, _ := login(false)
	add(12, "登录时启动", on)
	if len(actors) == 2 {
		add(30, "安装双人组合到 Codex", false)
		add(31, "导出双人组合给 Orca", false)
	}
	add(13, "安装单人形象到 ChatGPT / Codex", false)
	add(14, "打开 Orca 导入目录", false)
	add(15, "退出PanePals", false)
	u("SetForegroundWindow", p.hwnd)
	cmd := u("TrackPopupMenu", m, 0x102, uintptr(pt.x), uintptr(pt.y), 0, p.hwnd, 0)
	p.handleMenu(cmd, actors)
}

func (p *pet) handleMenu(cmd uintptr, actors []*pet) {
	switch cmd {
	case 0:
		return
	case 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		begin(actors, int(cmd)-20, nil, false)
	case 60:
		options.SnapOff = !options.SnapOff
		savePlay()
	case 61, 62, 63, 64, 65:
		k := play.PeekLeft + int(cmd) - 61
		if a := findEdge(p, []int{k}, nil, true); a != nil {
			begin(actors, k, a, false)
		} else {
			notice("请在同一屏幕的窗口边缘留出足够空间后重试。")
		}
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
			u("ShowWindow", o.hwnd, 4)
		} else {
			u("ShowWindow", o.hwnd, 0)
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
var anchor, base pt
var moved bool

func proc(hwnd uintptr, message uint32, w, l uintptr) uintptr {
	for _, p := range pets {
		if p == nil || hwnd != p.hwnd {
			continue
		}
		switch message {
		case 0x113:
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
			if p != active {
				p.tick()
			}
			return 0
		case 0x201:
			schedule()
			if current != nil {
				if current.actors[0] == p {
					if current.edge == nil {
						current.leave()
						return 0
					}
				} else {
					stopShow()
				}
			}
			active = p
			base = p.pos
			moved = false
			u("GetCursorPos", ptr(&anchor))
			u("SetCapture", hwnd)
			return 0
		case 0x200:
			if active == p {
				var cur pt
				u("GetCursorPos", ptr(&cur))
				dx, dy := cur.x-anchor.x, cur.y-anchor.y
				if dx*dx+dy*dy > 12 {
					if current != nil {
						stopShow()
						base = pt{anchor.x - p.w/2, anchor.y - p.h/2}
					}
					moved = true
					p.step = 0
					p.pos = pt{base.x + dx, base.y + dy}
					u("SetWindowPos", hwnd, 0, uintptr(p.pos.x), uintptr(p.pos.y), 0, 0, 21)
				}
			}
			return 0
		case 0x202:
			if active == p {
				active = nil
				u("ReleaseCapture")
				if current != nil {
					current.leave()
					return 0
				}
				if moved {
					m := monitor(hwnd)
					p.size(m)
					p.pos.x = max(m.Work.l, min(p.pos.x, m.Work.r-p.w))
					p.pos.y = max(m.Work.t, min(p.pos.y, m.Work.b-p.h))
					p.draw(p.last, false)
					var cur pt
					u("GetCursorPos", ptr(&cur))
					p.snap(cur)
				} else {
					if p.nap {
						p.play(0)
					} else {
						p.play(1)
					}
				}
			}
			return 0
		case 0x215:
			active = nil
			return 0
		case 0x205:
			stopShow()
			p.menu()
			return 0
		case 0x10:
			u("PostQuitMessage", 0)
			return 0
		case 0x7e:
			stopShow()
			u("SystemParametersInfoW", 48, 0, ptr(&area), 0)
			p.moveHome()
			p.draw(0, false)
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
		cast := play.Cast(frames[:min(len(frames), 2)])
		for i := 0; i < play.SceneCount; i++ {
			st := play.New(i, cast)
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
	if data, err := os.ReadFile(scaleFile()); err == nil {
		preset, _ = strconv.Atoi(string(data))
	}
	if data, err := os.ReadFile(settingsPath()); err == nil {
		var saved preferences
		if json.Unmarshal(data, &saved) == nil && saved.Mode >= 0 && saved.Mode < len(modeNames) {
			options = saved
		}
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
	path := filepath.Join(packsRoot, id, name)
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
		loadFrames(info.ID, info.DisplayName, false)
	}
	if len(frames) == 0 {
		loadFrames("sprout", "芽芽", true)
	}
}

func loadFrames(id, name string, builtin bool) {
	var set play.Frames
	for i := 0; i < 24; i++ {
		file := fmt.Sprintf("%d.png", i)
		var b []byte
		var err error
		if builtin {
			b, err = assets.ReadFile(".build/sprout/" + file)
		} else {
			b, err = readPackFile(id, file)
		}
		if err != nil {
			return
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width > 1024 || cfg.Height > 1024 {
			return
		}
		set[i], err = png.Decode(bytes.NewReader(b))
		if err != nil {
			return
		}
	}
	if !builtin {
		set.LoadExtras(filepath.Join(packsRoot, id))
	}
	frames = append(frames, set)
	names = append(names, id)
	titles = append(titles, name)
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
