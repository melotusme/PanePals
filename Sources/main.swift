import Cocoa
import ServiceManagement

let prefs = UserDefaults.standard
let fm = FileManager.default
let home = fm.homeDirectoryForCurrentUser
var packs = Pack.all(
  in: CommandLine.arguments.contains("--verify-default")
    ? Bundle.main.bundleURL.appendingPathComponent(".empty") : packsRoot)
if CommandLine.arguments.contains("--verify-default") {
  precondition(packs.count == 1 && packs[0].id == "sprout")
  exit(0)
}
if CommandLine.arguments.count == 4 && CommandLine.arguments[1] == "--verify-feed" {
  let release = try JSONDecoder().decode(
    Release.self, from: Data(contentsOf: URL(fileURLWithPath: CommandLine.arguments[2])))
  let data = try Data(contentsOf: URL(fileURLWithPath: CommandLine.arguments[3]))
  precondition(release.verified(data) && !release.verified(data + Data([0])))
  let temp = fm.temporaryDirectory.appendingPathComponent(
    UUID().uuidString.replacingOccurrences(of: "-", with: ""))
  try fm.createDirectory(at: temp, withIntermediateDirectories: false)
  defer { try? fm.removeItem(at: temp) }
  _ = try unpack(data, release, temp)
  print("Verified release, tested unpack and rejected corrupted archive")
  exit(0)
}
func petHome() -> URL {
  let dir = ProcessInfo.processInfo.environment["CODEX_HOME"].flatMap {
    $0.hasPrefix("/") ? URL(fileURLWithPath: $0) : nil
  }
  return (dir ?? home.appendingPathComponent(".codex")).appendingPathComponent("pets")
}
func alert(_ title: String, _ message: String) {
  let box = NSAlert()
  box.messageText = title
  box.informativeText = message
  box.runModal()
}
final class Pet: NSImageView {
  let index: Int
  let panel = NSPanel(
    contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel], backing: .buffered,
    defer: false)
  let frames: [NSImage]
  var drag: NSPoint?, start = NSPoint.zero
  var moved = false, nap = false
  var mouseNear = false
  var greetAfter = 0.0
  var queue: [(Int, Double)] = []
  var next: Double = 0, surprise: Double = 0
  var walk = 0, direction = 1
  var key: String { "pet." + packs[index].id }
  var visible: Bool { !prefs.bool(forKey: key + "Hidden") }
  var boundsOnScreen: NSRect { (panel.screen ?? NSScreen.main!).visibleFrame }
  init(_ i: Int) {
    index = i
    frames = packs[i].frames
    super.init(frame: .zero)
    imageScaling = .scaleProportionallyUpOrDown
    image = frames[0]
    panel.contentView = self
    panel.isOpaque = false
    panel.backgroundColor = .clear
    panel.hasShadow = false
    panel.isReleasedWhenClosed = false
    panel.hidesOnDeactivate = false
    panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
    setAccessibilityLabel(packs[i].name)
    resize(reset: false)
    performAction(0)
  }
  required init?(coder: NSCoder) { fatalError() }
  override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
  func resize(reset: Bool) {
    let h = min(CGFloat(prefs.integer(forKey: "size")), NSScreen.main!.visibleFrame.height - 26)
    let w = h * 192 / 208
    let screen = NSScreen.main!.visibleFrame
    let cols = max(1, Int((screen.width - 20) / w))
    let rows = max(1, Int((screen.height - 12) / h))
    let def = NSPoint(
      x: screen.maxX - w * CGFloat(index % cols + 1) - 20,
      y: screen.minY + 12 + CGFloat((index / cols) % rows) * h)
    var origin = reset ? def : (prefs.string(forKey: key).map { NSPointFromString($0) } ?? def)
    let rect = NSRect(origin: origin, size: NSSize(width: w, height: h))
    if !NSScreen.screens.contains(where: { $0.visibleFrame.contains(rect) }) { origin = def }
    panel.setFrame(NSRect(origin: origin, size: rect.size), display: true)
    panel.level = prefs.bool(forKey: "top") ? .floating : .normal
    panel.alphaValue = CGFloat(prefs.double(forKey: "alpha"))
    panel.ignoresMouseEvents = prefs.bool(forKey: "pass")
    if visible { panel.orderFrontRegardless() } else { panel.orderOut(nil) }
    save()
  }
  func save() { prefs.set(NSStringFromPoint(panel.frame.origin), forKey: key) }
  func performAction(_ n: Int) {
    walk = 0
    nap = false
    next = 0
    surprise = ProcessInfo.processInfo.systemUptime + Double.random(in: 22...39)
    switch n {
    case 0: queue = [(3, 0.18), (4, 0.22), (3, 0.19), (4, 0.28), (3, 0.15)]
    case 1: queue = [(1, 0.12), (2, 0.22), (3, 0.14), (5, 1.65), (2, 0.44)]
    case 2: queue = [(1, 0.14), (2, 0.16), (8, 2.4), (2, 0.35)]
    case 3:
      queue = [(6, 1.2)]
      nap = true
    case 5: queue = [(1, 0.17), (0, 0.42)]
    case 6: queue = [(21, 0.68), (22, 0.44), (21, 0.32), (22, 0.58), (23, 1.85)]
    case 7: queue = [(15, 0.27), (16, 0.13), (17, 0.32), (16, 0.12), (15, 0.25), (2, 0.5)]
    case 8: queue = [(18, 0.45), (19, 0.65), (20, 0.48), (19, 0.35), (20, 0.75)]
    case 4:
      queue = []
      walk = 18
      direction = panel.frame.midX > boundsOnScreen.midX ? -1 : 1
    default: queue = []
    }
  }
  func tick(_ time: Double) {
    guard visible, drag == nil else { return }
    if controller.director.mode >= 2 && !nap && walk == 0 && queue.count < 2
      && !controller.playground.playing
    {
      let near = panel.frame.contains(NSEvent.mouseLocation)
      if near && !mouseNear && time >= greetAfter {
        performAction(0)
        greetAfter = time + 14
      }
      mouseNear = near
    }
    guard time >= next else { return }
    if walk > 0 {
      let s = boundsOnScreen
      let f = panel.frame
      let dx = f.height * 0.085
      if f.maxX + dx > s.maxX { direction = -1 }
      if f.minX - dx < s.minX { direction = 1 }
      let img = frames[9 + (18 - walk) % 6]
      if direction < 0 {
        image = NSImage(size: img.size, flipped: false) { r in
          NSGraphicsContext.saveGraphicsState()
          defer { NSGraphicsContext.restoreGraphicsState() }
          let tx = NSAffineTransform()
          tx.translateX(by: r.width, yBy: 0)
          tx.scaleX(by: -1, yBy: 1)
          tx.concat()
          img.draw(in: r)
          return true
        }
      } else {
        image = img
      }
      panel.setFrameOrigin(NSPoint(x: f.minX + CGFloat(direction) * dx, y: f.minY))
      walk -= 1
      next = time + 0.115
      if walk == 0 { save() }
      return
    }
    if queue.isEmpty {
      if nap {
        image = frames[7]
        next = time + 1
        return
      }
      if time > surprise && controller.director.mode > 1 {
        performAction(
          ([0, 1, 2, 6, 7, 8] + (prefs.bool(forKey: "roam") ? [4, 4] : [])).randomElement()!)
        return
      }
      queue = [(0, Double.random(in: 2.5...5)), (1, 0.13)]
    }
    let (pose, delay) = queue.removeFirst()
    image = frames[pose]
    next = time + delay
  }
  override func mouseDown(with e: NSEvent) {
    controller.director.schedule()
    drag = NSEvent.mouseLocation
    start = panel.frame.origin
    moved = false
    controller.director.cancel()
  }
  override func mouseDragged(with e: NSEvent) {
    guard let d = drag else { return }
    let p = NSEvent.mouseLocation
    let x = p.x - d.x
    let y = p.y - d.y
    if abs(x) + abs(y) > 3 {
      moved = true
      walk = 0
      panel.setFrameOrigin(NSPoint(x: start.x + x, y: start.y + y))
      controller.director.preview(self, at: p)
    }
  }
  override func mouseUp(with e: NSEvent) {
    drag = nil
    if moved {
      save()
      resize(reset: false)
      controller.director.dropped(self, at: NSEvent.mouseLocation)
      return
    }
    performAction(nap ? 5 : (e.clickCount > 1 ? 2 : 1))
  }
  override func rightMouseDown(with e: NSEvent) {
    NSMenu.popUpContextMenu(controller.makeMenu(index), with: e, for: self)
  }
}
extension NSMenu {
  func group(_ name: String) -> NSMenu {
    let item = NSMenuItem(title: name, action: nil, keyEquivalent: "")
    let child = NSMenu(title: name)
    item.submenu = child
    addItem(item)
    return child
  }
}
final class Item: NSMenuItem {
  let call: () -> Void
  init(_ name: String, _ checked: Bool = false, _ call: @escaping () -> Void) {
    self.call = call
    super.init(title: name, action: #selector(hit), keyEquivalent: "")
    target = self
    state = checked ? .on : .off
  }
  @objc func hit() { call() }
  required init(coder: NSCoder) { fatalError() }
}
final class Controller: NSObject, NSApplicationDelegate, NSMenuDelegate {
  var pets = [Pet]()
  let bar = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
  var timer: Timer?
  let sessions = SessionCenter()
  lazy var alerts = TerminalAlerts()
  lazy var playground = Playground()
  let director = Director()
  func applicationWillTerminate(_ notification: Notification) {
    playground.stop()
    alerts.stop()
  }
  func applicationDidFinishLaunching(_ notification: Notification) {
    prefs.register(defaults: ["playStrategy": 2, "size": 172, "alpha": 1.0, "top": true])
    reloadPacks()
    director.schedule()
    bar.button?.image = NSImage(
      systemSymbolName: "heart.fill", accessibilityDescription: "PanePals")
    bar.menu = NSMenu()
    bar.menu?.delegate = self
    timer = Timer.scheduledTimer(withTimeInterval: 0.04, repeats: true) { _ in
      let now = ProcessInfo.processInfo.systemUptime
      self.director.tick(now, self)
      for pet in self.pets where !self.playground.contains(pet) { pet.tick(now) }
    }
    timer?.tolerance = 0.008
    sessions.start()
    if CommandLine.arguments.contains("--sessions") { sessions.show(near: nil) }
    alerts.start()
    updater.start()
  }
  lazy var updater = Updater()
  func reloadPacks() {
    playground.stop()
    for pet in pets {
      pet.panel.orderOut(nil)
      pet.panel.contentView = nil
    }
    packs = Pack.all(in: packsRoot)
    pets = packs.indices.map(Pet.init)
  }
  func menuNeedsUpdate(_ menu: NSMenu) {
    menu.removeAllItems()
    let fresh = makeMenu(nil)
    for item in fresh.items {
      fresh.removeItem(item)
      menu.addItem(item)
    }
  }
  func refresh(_ reset: Bool = false) {
    playground.stop()
    for pet in pets { pet.resize(reset: reset) }
  }
  func applicationDidChangeScreenParameters(_ notification: Notification) { refresh() }
  func makeMenu(_ active: Int?) -> NSMenu {
    let menu = NSMenu()
    menu.addItem(Item("Agent 会话…") { self.sessions.show(near: active.flatMap { self.pets[$0].panel.frame }) })
    menu.addItem(.separator())
    let actions = menu.group("日常动作")
    for (i, name) in ["挥挥手", "打招呼", "送颗心", "睡一会儿", "走几步", "醒来", "画给你看", "跳一跳", "捉迷藏"].enumerated() {
      actions.addItem(
        Item(name) {
          self.playground.stop()
          for p in self.pets where active == nil || active == p.index { p.performAction(i) }
        })
    }
    let people = NSMenu()
    let exports = NSMenu()
    playground.addMenu(menu, active: active, exports: exports)
    menu.addItem(.separator())
    menu.addItem(withTitle: "角色与形象", action: nil, keyEquivalent: "").submenu = people
    for i in pets.indices {
      let pet = pets[i]
      people.addItem(
        Item("显示" + packs[i].name, pet.visible) {
          prefs.set(pet.visible, forKey: pet.key + "Hidden")
          self.refresh()
        })
    }
    people.addItem(.separator())
    people.addItem(
      Item("添加本地形象…") {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = true
        panel.prompt = "添加形象"
        guard panel.runModal() == .OK else { return }
        defer { self.reloadPacks() }
        do {
          for url in panel.urls {
            guard let pack = Pack.load(url) else { throw PackError.invalid }
            try Pack.copy(pack, to: packsRoot.appendingPathComponent(pack.id), includeFrames: true)
          }
        } catch { alert("导入未完成", error.localizedDescription) }
      })
    people.addItem(
      Item("打开形象目录") {
        try? fm.createDirectory(at: packsRoot, withIntermediateDirectories: true)
        NSWorkspace.shared.open(packsRoot)
      })
    people.addItem(Item("重新载入形象") { self.reloadPacks() })
    for orca in [false, true] {
      people.addItem(
        Item(orca ? "打开 Orca 导入目录…" : "安装到 ChatGPT / Codex…") {
          do {
            try exportPacks(orca: orca)
            alert(
              "已导出兼容形象",
              orca ? "在 Orca 中选择 .codex-pet 文件夹里的 pet.json。" : "重新打开支持本地桌宠的应用，在个性化设置里选择形象。")
          } catch { alert("导出未完成", error.localizedDescription) }
        })
    }
    if !exports.items.isEmpty {
      people.addItem(withTitle: "双人组合", action: nil, keyEquivalent: "").submenu = exports
    }
    let display = menu.group("外观与位置")
    for (name, key) in [("始终置顶", "top"), ("鼠标穿透", "pass"), ("偶尔散步", "roam")] {
      display.addItem(
        Item(name, prefs.bool(forKey: key)) {
          prefs.set(!prefs.bool(forKey: key), forKey: key)
          self.refresh()
        })
    }
    for (name, key, values) in [
      ("大小", "size", [96, 124, 148, 172, 200, 228, 256, 288, 320, 384, 448, 512, 576, 640, 768]),
      ("不透明度", "alpha", [60, 80, 100]),
    ] {
      let root = NSMenuItem(title: name, action: nil, keyEquivalent: "")
      let sub = NSMenu()
      for n in values {
        let a = key == "alpha"
        let v = Double(n) / (a ? 100 : 1)
        sub.addItem(
          Item("\(n)" + (a ? "%" : " pt"), prefs.double(forKey: key) == v) {
            prefs.set(v, forKey: key)
            self.refresh(!a)
          })
      }
      root.submenu = sub
      display.addItem(root)
    }
    display.addItem(Item("回到屏幕右下角") { self.refresh(true) })
    alerts.addMenu(menu.group("终端提醒"))
    let system = menu.group("启动与更新")
    system.addItem(
      Item("登录时启动", SMAppService.mainApp.status == .enabled) {
        do {
          let service = SMAppService.mainApp
          if service.status == .enabled { try service.unregister() } else { try service.register() }
          if service.status == .requiresApproval { SMAppService.openSystemSettingsLoginItems() }
        } catch { alert("请先把PanePals拖到应用程序", error.localizedDescription) }
      })
    updater.addMenu(system)
    menu.addItem(.separator())
    menu.addItem(Item("退出 PanePals") { NSApp.terminate(nil) })
    return menu
  }
}
if CommandLine.arguments.contains("--verify") {
  verifyRims()
  testSessions()
  testAlerts()
  try testClaude()
  testUpdates()
  let tmp = fm.temporaryDirectory.appendingPathComponent(
    UUID().uuidString.replacingOccurrences(of: "-", with: ""))
  try fm.createDirectory(at: tmp, withIntermediateDirectories: false)
  defer { try? fm.removeItem(at: tmp) }
  for id in ["alpha", "beta", "gamma"] {
    let dest = tmp.appendingPathComponent(id)
    try fm.copyItem(at: Bundle.main.resourceURL!.appendingPathComponent("sprout"), to: dest)
    try JSONSerialization.data(withJSONObject: ["id": id, "displayName": id]).write(
      to: dest.appendingPathComponent("pet.json"))
  }
  precondition(Pack.all(in: tmp).count == 3)
  try fm.removeItem(at: tmp.appendingPathComponent("beta/1.png"))
  precondition(Pack.all(in: tmp).count == 2)
  try fm.createSymbolicLink(
    at: tmp.appendingPathComponent("beta/1.png"),
    withDestinationURL: tmp.appendingPathComponent("alpha/1.png"))
  precondition(Pack.all(in: tmp).count == 2)
  print("Loaded", packs.count, "packs,", packs.flatMap { $0.frames }.count, "frames")
  exit(0)
}
let app = NSApplication.shared
let controller = Controller()
app.setActivationPolicy(.accessory)
app.delegate = controller
app.run()
