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
	"net/http"
	"regexp"
	"strconv"
	"time"

	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed .build/sprout/*.png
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
	idx             int
	pos             pt
	shown, nap      bool
	seq             []int
	wait, step, dir int
	last            int
}

var pets []*pet
var frames [][24]image.Image
var area rect
var width, height int32 = 168, 182

func (p *pet) draw(n int, mirror bool) {
	im := frames[p.idx][n]
	size := pt{width, height}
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
	pixels := unsafe.Slice((*uint32)(bits), int(width*height))
	for y := 0; y < int(height); y++ {
		for x := 0; x < int(width); x++ {
			i := x
			if mirror {
				i = int(width) - 1 - x
			}
			r, bg, b, a := im.At(i*im.Bounds().Dx()/int(width), y*im.Bounds().Dy()/int(height)).RGBA()
			pixels[y*int(width)+x] = (a>>8)<<24 | (r>>8)<<16 | (bg>>8)<<8 | b>>8
		}
	}
	blend := [4]byte{0, 0, 255, 1}
	u("UpdateLayeredWindow", p.hwnd, 0, ptr(&p.pos), ptr(&size), dc, ptr(&src), 0, ptr(&blend), 2)
	g("SelectObject", dc, prev)
	g("DeleteObject", bm)
	p.last = n
}
func (p *pet) moveHome() {
	cols := max(1, int((area.r-area.l-24)/width))
	rows := max(1, int((area.b-area.t-15)/height))
	p.pos = pt{area.r - width*int32(1+p.idx%cols) - 24, area.b - height*int32(1+(p.idx/cols)%rows) - 15}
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
	if p.wait%26 == 0 {
		p.draw(1, false)
	} else if p.wait%26 == 1 {
		p.draw(0, false)
	}
	if p.wait == 220 {
		p.play(int(call(syscall.NewLazyDLL("kernel32.dll"), "GetTickCount64") % 3))
	}
}
func export(orca bool) error {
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
	add(13, "安装到 ChatGPT / Codex", false)
	add(14, "打开 Orca 导入目录", false)
	add(15, "退出PanePals", false)
	u("SetForegroundWindow", p.hwnd)
	cmd := u("TrackPopupMenu", m, 0x102, uintptr(pt.x), uintptr(pt.y), 0, p.hwnd, 0)
	switch cmd {
	case 0:
		return
	case 16:
		exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), packsRoot).Start()
	case 17:
		if auto() {
			os.WriteFile(disabled(), nil, 0600)
		} else {
			os.Remove(disabled())
		}
	default:
		if cmd < 100 {
			p.play(int(cmd) - 1)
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
		if e := export(cmd == 14); e != nil {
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
			if p != active {
				p.tick()
			}
			return 0
		case 0x201:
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
				if !moved {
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
			p.menu()
			return 0
		case 0x10:
			u("PostQuitMessage", 0)
			return 0
		case 0x7e:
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
	u("SetProcessDPIAware")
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
	pets = make([]*pet, len(frames))
	go updateLoop()
	for i := range pets {
		p := &pet{idx: i, shown: true}
		p.moveHome()
		p.hwnd = u("CreateWindowExW", 0x80088, c.name, str(titles[i]), 0x80000000, uintptr(p.pos.x), uintptr(p.pos.y), uintptr(width), uintptr(height), 0, 0, c.inst, 0)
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
	var set [24]image.Image
	for i := range set {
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
