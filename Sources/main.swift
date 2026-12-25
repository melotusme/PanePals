import Cocoa
import ServiceManagement

let prefs = UserDefaults.standard
let fm = FileManager.default
let home = fm.homeDirectoryForCurrentUser
var packs = Pack.all(
  in: CommandLine.arguments.contains("--verify-default")
    ? Bundle.main.bundleURL.appendingPathComponent(".empty") : packsRoot)
if CommandLine.arguments.contains("--verify-default") {
  precondition(packs.isEmpty)
  precondition(fm.isExecutableFile(atPath: Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/Stage").path))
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
  var light: CGFloat = 0 {
    didSet { if oldValue != light { needsDisplay = true } }
  }
  override func draw(_ dirtyRect: NSRect) {
    NSGraphicsContext.current?.imageInterpolation = .high
    guard light > 0, let ctx = NSGraphicsContext.current?.cgContext else {
      super.draw(dirtyRect)
      return
    }
    // Isolate the image from the window backing store. Source-atop keeps
    // antialiased edges, zero-alpha margins and holes exactly as drawn.
    ctx.beginTransparencyLayer(auxiliaryInfo: nil)
    super.draw(dirtyRect)
    NSColor(white: 1, alpha: light).setFill()
    bounds.fill(using: .sourceAtop)
    ctx.endTransparencyLayer()
  }
  let frames: [NSImage]
  var drag: NSPoint?, start = NSPoint.zero
  var moved = false, nap = false
  var mouseNear = false
  var greetAfter = 0.0
  var queue: [(Int, Double)] = []
  private var playingDaily = false
  private var dailyID: Int?
  var currentDaily: Int? {
    playingDaily || dailyMotion != nil || nap ? dailyID : nil
  }
  func cancelDaily() {
    dailyMotion = nil
    playingDaily = false
    dailyID = nil
    nap = false
    queue.removeAll()
    restorePoseSize()
    image = frames[0]
    next = 0
  }
  var next: Double = 0, surprise: Double = 0
  let gesture = PetGesture()
  let touch = TouchInteraction()
  var dailyMotion: DailyMotion? {
    willSet { if dailyMotion == .jump { restorePoseSize() } }
  }
  private(set) var poseGroup: AnimationGroup?
  private var poseOrigin: (idle: CGRect, x: CGFloat)?
  var idleFrame: CGRect {
    guard let origin = poseOrigin else { return panel.frame }
    var idle = origin.idle
    // Only walking changes the saved position. Jump height and the
    // horizontal adjustment at a screen edge belong to this pose alone.
    let work = boundsOnScreen
    idle.origin.x = max(work.minX, min(work.maxX - idle.width,
      idle.minX + panel.frame.minX - origin.x))
    return idle
  }
  func showPoseSize(_ group: AnimationGroup) {
    guard poseGroup != group else { return }
    restorePoseSize()
    poseGroup = group
    let tall = group == .jump && packs[index].jump.tall
    let percent = group.size
    guard tall || percent != 100 else { return }
    let idle = panel.frame
    let frame = AnimationGroup.frame(idle, in: boundsOnScreen, percent: percent, tall: tall)
    imageAlignment = tall ? .alignBottom : .alignCenter
    panel.setFrame(frame, display: false)
    poseOrigin = (idle, panel.frame.minX)
  }
  func restorePoseSize() {
    defer { poseGroup = nil }
    guard poseOrigin != nil else { return }
    let idle = idleFrame
    poseOrigin = nil
    panel.setFrame(idle, display: false)
    imageAlignment = .alignCenter
    if poseGroup == .jump { image = frames[0] }
  }
  func refreshPoseSize() {
    guard let group = poseGroup, !gesture.moving else { return }
    let pose = image
    restorePoseSize()
    showPoseSize(group)
    image = pose
  }
  private var dailyTick = 0
  private var stroll = Stroll(facing: 1)
  var seatedWave: SeatedWave?
  var direction = 1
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
    gesture.cancel(self)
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
  func save() { prefs.set(NSStringFromPoint(idleFrame.origin), forKey: key) }
  static let actions = ["挥挥手", "打招呼", "送颗心", "睡一会儿", "走几步", "醒来", "画给你看", "跳一跳", "捉迷藏"]
  static func poses(_ n: Int) -> [(Int, Double)] {
    switch n {
    case 0: return [(3, 0.18), (4, 0.22), (3, 0.19), (4, 0.28), (3, 0.15)]
    case 1: return [(1, 0.12), (2, 0.22), (3, 0.14), (5, 1.65), (2, 0.44)]
    case 2: return [(1, 0.14), (2, 0.16), (8, 2.4), (2, 0.35)]
    case 3:
      return [(6, 1.2)]
    case 5: return [(1, 0.17), (0, 0.42)]
    case 6: return [(21, 0.68), (22, 0.44), (21, 0.32), (22, 0.58), (23, 1.85)]
    case 8: return [(18, 0.45), (19, 0.65), (20, 0.48), (19, 0.35), (20, 0.75)]
    default: return []
    }
  }
  func performAction(_ n: Int) {
    if gesture.active { gesture.cancel(self) }
    restorePoseSize()
    touch.reset()
    seatedWave = nil
    dailyID = n
    dailyMotion = DailyMotion(rawValue: n)
    dailyTick = 0
    next = 0
    surprise = ProcessInfo.processInfo.systemUptime + Double.random(in: 22...39)
    queue = Self.poses(n)
    playingDaily = !queue.isEmpty
    nap = n == 3
    if dailyMotion == .walk {
      stroll = Stroll(facing: panel.frame.midX > boundsOnScreen.midX ? -1 : 1)
    }
  }
  func tick(_ time: Double, pointer: CGPoint?) {
    guard visible, drag == nil, !gesture.animate(self, time) else { return }
    if touch.tick(self, time, pointer: pointer) {
      seatedWave = nil
      return
    }
    if let seatedWave {
      if let pose = seatedWave.pose(at: time) {
        showPoseSize(.daily)
        image = DailyMotion.Pose(slot: pose.slot).image(frames, facing: pose.facing)
      } else {
        self.seatedWave = nil
        restorePoseSize()
        image = frames[0]
        next = time + 0.18
      }
      return
    }
    if controller.director.mode >= 2 && !nap && dailyMotion == nil && queue.count < 2
      && !controller.playground.playing
    {
      let near = panel.frame.contains(NSEvent.mouseLocation)
      if near && !mouseNear && time >= greetAfter,
        !Interaction.shared.marked(.hidden).contains(Interaction.daily) {
        performAction(0)
        greetAfter = time + 14
      }
      mouseNear = near
    }
    guard time >= next else { return }
    if let motion = dailyMotion {
      let reduced = NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
      if motion == .walk {
        // Leave the drag target still until the invitation has been resolved.
        guard !controller.pets.contains(where: { $0.drag != nil }) else { return }
        showPoseSize(.daily)
        let box = panel.frame
        let peers = walkingPeers
        let step = stroll.advance(
          box.union(idleFrame), in: boundsOnScreen, past: peers.map(\.walkingFrame), reduced: reduced)
        if step.dx != 0 { panel.setFrameOrigin(box.offsetBy(dx: step.dx, dy: 0).origin) }
        switch step.drawing {
        case .stride(let pose):
          image = pose.image(frames, facing: stroll.facing)
        case .wave(let elapsed, let partner):
          if let partner {
            save()
            peers[partner].waveBack(facing: -stroll.facing, at: time)
          }
          image = TapReaction(kind: 3, facing: stroll.facing).image(packs[index], elapsed)
        case .rest:
          dailyMotion = nil
          restorePoseSize()
          image = frames[0]
          save()
        }
        return
      }
      if dailyTick == 0 { showPoseSize(.jump) }
      let elapsed = Double(dailyTick) / JumpPoses.fps
      image = motion.pose(at: elapsed, reduced: reduced).image(frames, jump: packs[index].jump)
      dailyTick += 1
      if dailyTick >= JumpPoses.count { dailyMotion = nil }
      return
    }
    if queue.isEmpty {
      if nap {
        showPoseSize(.daily)
        image = frames[7]
        next = time + 1
        return
      }
      restorePoseSize()
      playingDaily = false
      if time > surprise && controller.director.mode > 1 && !controller.sessions.expanded {
        let pool = [0, 1, 2, 6, 7, 8] + (prefs.bool(forKey: "roam") ? [4, 4] : [])
        if let n = Interaction.shared.dailyChoice(pool) {
          performAction(n)
          return
        }
        surprise = time + 22
      }
      let smile = Int.random(in: 0..<3) == 0
      queue = [(0, Double.random(in: 1.7...3.2)), smile ? (2, 0.55) : (1, 0.13)]
    } else if playingDaily {
      showPoseSize(.daily)
    }
    let (pose, delay) = queue.removeFirst()
    image = frames[pose]
    next = time + delay
  }
  override func mouseDown(with e: NSEvent) { if drag == nil { gesture.begin(self, e) } }
  override func mouseDragged(with e: NSEvent) { gesture.move(self, e) }
  override func mouseUp(with e: NSEvent) { gesture.end(self, e) }
  // AppKit can route Control + primary click through the secondary mouse path.
  override func rightMouseDragged(with e: NSEvent) { gesture.move(self, e) }
  override func rightMouseUp(with e: NSEvent) { gesture.end(self, e) }
  override func rightMouseDown(with e: NSEvent) {
    guard drag == nil else { return }
    if e.modifierFlags.contains(.control) {
      gesture.begin(self, e)
      return
    }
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
  var artStyle = ArtStyle.original
  let bar = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
  var timer: Timer?
  let sessions = SessionCenter()
  lazy var alerts = TerminalAlerts()
  lazy var playground = Playground()
  var review: AnimationReview?
  let director = Director()
  func applicationWillTerminate(_ notification: Notification) {
    review?.close()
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
      let modifiers = NSEvent.modifierFlags.intersection([.option, .command, .shift, .control])
      let pointer =
        modifiers == .option && NSEvent.pressedMouseButtons == 0 ? NSEvent.mouseLocation : nil
      let target = pointer.flatMap { TouchInteraction.target(self.pets, at: $0) }
      for pet in self.pets where !self.playground.contains(pet) {
        pet.tick(now, pointer: target === pet ? pointer : nil)
      }
      self.director.tick(now, self)
      self.sessions.follow()
    }
    timer?.tolerance = 0.008
    sessions.start()
    if CommandLine.arguments.contains("--sessions") { sessions.show(nil) }
    alerts.start()
    updater.start()
  }
  lazy var updater = Updater()
  @discardableResult
  func reloadPacks(style requested: ArtStyle? = nil) -> Bool {
    let base = Pack.all(in: packsRoot)
    let choice = requested ?? ArtStyle(rawValue: prefs.string(forKey: ArtStyle.preference) ?? "") ?? .original
    let next = choice.cast(base)
    if requested != nil && next == nil { return false }
    director.cancel()
    review?.close()
    playground.stop()
    for pet in pets {
      pet.panel.orderOut(nil)
      pet.panel.contentView = nil
    }
    artStyle = next == nil ? .original : choice
    packs = next ?? base
    pets = packs.indices.map(Pet.init)
    separatePets()
    return true
  }
  func menuNeedsUpdate(_ menu: NSMenu) {
    menu.removeAllItems()
    let fresh = makeMenu(nil)
    for item in fresh.items {
      fresh.removeItem(item)
      menu.addItem(item)
    }
  }
  func refresh(_ reset: Bool = false, showing pet: Pet? = nil) {
    director.cancel()
    playground.stop()
    for pet in pets {
      pet.drag = nil
      pet.resize(reset: reset)
    }
    separatePets(showing: pet)
  }
  func applicationDidChangeScreenParameters(_ notification: Notification) { refresh() }
  func reviewItem(_ active: Int? = nil, touches: Bool = false, activity: Int? = nil) -> Item {
    let kind = activity ?? playground.currentKind
    var selected = playground.currentActors
    if selected.isEmpty {
      selected = pets.filter { $0.visible }
      if let active, let i = selected.firstIndex(where: { $0.index == active }) {
        selected.swapAt(0, i)
      }
    }
    let actors = (selected.isEmpty ? pets : selected).prefix(2)
    let team = actors.map { packs[$0.index] }
    return Item(touches ? "触碰与彩蛋预览…" : "快捷预览…") {
      guard !team.isEmpty else { return }
      if self.review == nil { self.review = AnimationReview() }
      self.review?.open(team, startingAt: kind, touches: touches)
    }
  }
  func makeMenu(_ active: Int?) -> NSMenu {
    let menu = NSMenu()
    let daily = active.flatMap { pets[$0].currentDaily }.map { Interaction.daily + $0 }
    Interaction.shared.addMarks(menu, current: playground.currentKind ?? daily, active: active)
    menu.addItem(.separator())
    let actions = menu.group("日常动作")
    // Display order is independent of persisted action and note IDs.
    for i in [4, 7, 8, 0, 1, 2, 6, 3, 5] {
      if [0, 3].contains(i) { actions.addItem(.separator()) }
      let name = Pet.actions[i]
      actions.addItem(
        Item(name) {
          self.playground.stop()
          for p in self.pets where active == nil || active == p.index { p.performAction(i) }
        })
    }
    let people = NSMenu()
    let exports = NSMenu()
    playground.addMenu(menu, active: active, exports: exports)
    let preview = menu.group("动画预览")
    preview.addItem(reviewItem(active))
    preview.addItem(reviewItem(active, touches: true))
    menu.addItem(.separator())
    addStyles(menu)
    menu.addItem(withTitle: "角色与形象", action: nil, keyEquivalent: "").submenu = people
    for i in pets.indices {
      let pet = pets[i]
      people.addItem(
        Item("显示 · " + packs[i].name, pet.visible) {
          prefs.set(pet.visible, forKey: pet.key + "Hidden")
          self.refresh(showing: pet)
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
    addAppearance(to: menu)
    PetGesture.addGuide(menu)
    let conversation = menu.group("会话与提醒")
    conversation.addItem(Item("展开会话", sessions.expanded) { self.sessions.show(active) })
    conversation.addItem(Item("显示会话气泡", !sessions.hidden) { self.sessions.toggleBubble(active) })
    conversation.addItem(.separator())
    alerts.addMenu(conversation.group("终端提醒"))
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
  verifyInteraction()
  verifyAnimationSizes()
  verifyRims()
  verifyEncounters()
  verifyDuoExit()
  verifyTouches()
  verifyAnimationReview()
  verifyDailyMotion()
  verifyWalking()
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
    try fm.createDirectory(at: dest, withIntermediateDirectories: false)
    let data = NSBitmapImageRep(cgImage: testMask()).representation(using: .png, properties: [:])!
    for n in 0..<24 { try data.write(to: dest.appendingPathComponent("\(n).png")) }
    try JSONSerialization.data(withJSONObject: ["id": id, "displayName": id]).write(
      to: dest.appendingPathComponent("pet.json"))
  }
  precondition(Pack.all(in: tmp).count == 3)
  try verifyStyles(tmp)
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
