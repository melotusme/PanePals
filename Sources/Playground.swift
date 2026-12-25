import Cocoa

// Layout uses points. The renderer's pixel grid and the screen's backing
// scale affect sampling, never the physical size of a performance.
enum StageSizing {
  static let sizes = [75, 100, 125, 150, 200]
  static func percent(_ value: Int) -> Int { sizes.contains(value) ? value : 100 }
  struct Ratio: Decodable { let solo, duo: Int }
  static let ratios: [Ratio] = {
    guard let url = Bundle.main.url(forResource: "StageSizes", withExtension: "json"),
      let data = try? Data(contentsOf: url),
      let table = try? JSONDecoder().decode([Ratio].self, from: data)
    else { return [] }
    return table
  }()
  static func height(_ kind: Int, pet: CGFloat, duo: Bool, size: Int) -> CGFloat {
    let base = Duet.base(kind)
    let ratio = ratios.indices.contains(base) ? ratios[base] : Ratio(solo: 175, duo: 175)
    return floor(pet * CGFloat(duo ? ratio.duo : ratio.solo) * CGFloat(percent(size)) / 10000)
  }
  static func free(_ kind: Int, pet: CGFloat, duo: Bool, size: Int,
                   anchor: CGRect, work: CGRect) -> CGRect {
    let desired = height(kind, pet: pet, duo: duo, size: size)
    let available = min(work.height - 12, (work.width - 12) / 1.5)
    let h = max(2, floor(min(available, desired) / 2) * 2)
    let w = h * 1.5
    return CGRect(x: max(work.minX, min(work.maxX - w, anchor.midX - w / 2)),
                  y: max(work.minY, min(work.maxY - h, anchor.minY)), width: w, height: h)
  }
}

// A single transparent panel keeps both performers on the same animation clock.
final class Playground: NSImageView {
  let panel = NSPanel(
    contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel],
    backing: .buffered, defer: false)
  override func draw(_ dirtyRect: NSRect) {
    NSGraphicsContext.current?.imageInterpolation = .high
    super.draw(dirtyRect)
  }
  private var renderer: Process?
  private var actors = [Pet]()
  var playing: Bool { renderer != nil }
  var currentActors: [Pet] { actors }
  private(set) var currentKind: Int?
  private var dock: DockTarget?
  var currentDock: DockTarget? { dock }
  private var sceneTime = 0.0
  private var soloFrame: (data: Data, width: Int, crop: Int)?

  func hitSolo(at pointer: CGPoint, guest: CGRect) -> Bool {
    guard !leaving, panel.isVisible, let frame = soloFrame else { return false }
    let box = panel.frame
    let width = dock?.rim.vertical == true ? 432 : frame.width
    let scale = min(box.width / CGFloat(width), box.height / 576)
    guard scale > 0 else { return false }
    // Sample around the grabbed point and the middle of the moving pet.
    // A long transparent stretch of a sports court must not invite a drop.
    for center in [pointer, CGPoint(x: guest.midX, y: guest.midY)] {
      for dx in -2...2 {
        for dy in -2...2 {
          let x = Int(
            floor(
              (center.x + CGFloat(dx) * guest.width * 0.10 - box.midX) / scale + CGFloat(width) / 2)
          )
          let y = Int(
            floor((box.midY - center.y + CGFloat(dy) * guest.height * 0.10) / scale + 288))
          if (0..<width).contains(x), (0..<576).contains(y),
            frame.data[4 * (y * frame.width + frame.crop + x) + 3] >= 48
          {
            return true
          }
        }
      }
    }
    return false
  }
  private var leaving = false
  private let duoExit = DuoExit(defaults: prefs)
  private var automated = false
  private var nextFollow = 0.0
  private var startDrag: NSPoint?
  private var dragFrame = CGRect.zero
  private var spacingDrag: (start: Int, sign: CGFloat, bounds: CGRect)?
  private var liveSpacing: Int?
  private var run: Interaction.Run?
  var activityID: Int? { currentKind.map(Duet.base) }
  private var duoCourt: Bool { sport && actors.count == 2 }
  private var courtBounds: CGRect {
    if let host = dock?.host { return host.rect.intersection(host.work) }
    return panel.screen?.visibleFrame ?? actors.first?.boundsOnScreen ?? panel.frame
  }
  private func spaced(_ frame: CGRect, in bounds: CGRect) -> CGRect {
    guard duoCourt else { return frame }
    return Interaction.court(frame, in: bounds, spacing: liveSpacing ?? Interaction.shared.spacing)
  }
  func updateSpacing() {
    guard duoCourt else { return }
    if dock != nil {
      nextFollow = 0
      follow(ProcessInfo.processInfo.systemUptime)
    } else {
      panel.setFrame(spaced(panel.frame, in: courtBounds), display: false)
    }
  }
  func restartPlayback() {
    guard let code = currentKind, !leaving, actors.count == 2 else { return }
    play(code, actors, target: dock, automated: automated, keepStage: true)
  }
  private func completed() {
    let now = ProcessInfo.processInfo.systemUptime
    if let next = run?.next(now, hidden: Interaction.shared.marked(.hidden)) {
      play(next, actors, automated: automated, resume: run)
    } else {
      leave(completed: true)
    }
  }
  private var movedGroup = false
  private var sport = false
  private var movesAsGroup: Bool { !leaving && (actors.count > 1 || sport) }
  private func positionFree(in work: CGRect) {
    let frame = panel.frame
    var pos = frame.origin
    if prefs.object(forKey: "courtHeightFraction") != nil {
      pos.y = work.minY + max(0, work.height - frame.height) * CourtHeight.saved
    }
    if prefs.object(forKey: "groupWidthFraction") != nil {
      pos.x =
        work.minX + max(0, work.width - frame.width)
        * CGFloat(prefs.double(forKey: "groupWidthFraction"))
    }
    panel.setFrameOrigin(pos)
  }
  func setCourtHeight(_ value: CGFloat) {
    guard playing, movesAsGroup else { return }
    if dock == nil, let work = panel.screen?.visibleFrame {
      positionFree(in: work)
      return
    }
    guard dock?.rim.court == true else { return }
    dock?.fraction = value
    nextFollow = 0
    follow(ProcessInfo.processInfo.systemUptime)
  }
  func follow(_ now: Double) {
    if run?.done(now) == true {
      leave(completed: true)
      return
    }
    guard let target = dock, let pet = actors.first, now >= nextFollow else { return }
    nextFollow = now + 0.08
    guard
      let host = target.host.refreshed(), let rect = target.frame(host, pet, duo: actors.count == 2)
    else {
      stop()
      return
    }
    dock?.host = host
    let frame = spaced(rect, in: host.rect.intersection(host.work))
    if panel.frame != frame { panel.setFrame(frame, display: false) }
  }
  private var exitSchedule = DuoExit.Schedule()
  func leave(completed: Bool = false) {
    guard !leaving, !actors.isEmpty, actors.count != 2 || duoExit.mode != .off,
      exitSchedule.allow(
        duoExit.frequency, completed: completed, now: ProcessInfo.processInfo.systemUptime),
      let (first, second) = duoExit.next(
        actors.map { packs[$0.index].id }, deck: &controller.director.exits)
    else {
      stop()
      return
    }
    play(first, actors, automated: automated, secondExit: second)
  }
  static var helper: URL { Bundle.main.bundleURL.appendingPathComponent("Contents/Helpers/Stage") }
  init() {
    super.init(frame: .zero)
    imageScaling = .scaleProportionallyUpOrDown
    panel.contentView = self
    panel.isOpaque = false
    panel.backgroundColor = .clear
    panel.hasShadow = false
    panel.hidesOnDeactivate = false
    panel.isReleasedWhenClosed = false
    panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
    setAccessibilityLabel("游乐场，点击结束")
  }
  required init?(coder: NSCoder) { fatalError() }
  override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
  // Poll the visible frame instead of monitoring other apps' mouse events.
  // While dragging, retain capture even when the actor moves out from under the pointer.
  private func updateHitTesting(_ bytes: Data, width: Int, crop: Int) {
    guard startDrag == nil, actors.first?.panel.ignoresMouseEvents == false else { return }
    if automated && !NSEvent.modifierFlags.contains(.shift) {
      panel.ignoresMouseEvents = true
      return
    }
    guard movesAsGroup || automated else { return }
    let pos = NSEvent.mouseLocation
    let view = panel.frame
    let imageWidth = dock?.rim.vertical == true ? 432 : width
    let scale = min(view.width / CGFloat(imageWidth), view.height / 576)
    guard scale > 0 else { return }
    let x = Int(floor((pos.x - view.midX) / scale + CGFloat(imageWidth) / 2))
    let y = Int(floor((view.midY - pos.y) / scale + 288))
    let pass =
      !(0..<imageWidth).contains(x) || !(0..<576).contains(y)
      || bytes[4 * (y * width + crop + x) + 3] < 24
    if panel.ignoresMouseEvents != pass { panel.ignoresMouseEvents = pass }
  }
  override func mouseDown(with event: NSEvent) {
    startDrag = NSEvent.mouseLocation
    dragFrame = panel.frame
    spacingDrag = nil
    if duoCourt && event.modifierFlags.contains(.shift) {
      spacingDrag = (Interaction.shared.spacing, NSEvent.mouseLocation.x < dragFrame.midX ? -1 : 1, courtBounds)
    }
    movedGroup = false
    if !movesAsGroup, dock != nil, let pet = actors.first {
      controller.director.hold(pet, flags: event.modifierFlags)
    }
  }
  override func mouseDragged(with event: NSEvent) {
    guard let origin = startDrag, let pet = actors.first else { return }
    let pos = NSEvent.mouseLocation
    let dx = pos.x - origin.x
    let dy = pos.y - origin.y
    guard movedGroup || hypot(dx, dy) > 6 else { return }
    guard movesAsGroup else {
      if dock != nil { controller.director.preview(pet, at: pos) }
      return
    }
    movedGroup = true
    if let drag = spacingDrag {
      liveSpacing = Interaction.drag(dragFrame, in: drag.bounds, start: drag.start, dx: dx * drag.sign)
      if dock == nil {
        panel.setFrame(spaced(dragFrame, in: drag.bounds), display: false)
      } else {
        updateSpacing()
      }
      return
    }
    let desired = dragFrame.offsetBy(dx: dx, dy: dy)
    if var anchor = dock {
      let clip = anchor.host.rect.intersection(anchor.host.work)
      guard !clip.isEmpty else { return }
      if anchor.rim.court {
        guard let f = CourtHeight.fraction(desired.minY, frameHeight: panel.frame.height, in: clip)
        else { return }
        anchor.fraction = f
      } else {
        // Pairs docked on an edge slide together along it.
        let f =
          anchor.rim.vertical
          ? (desired.midY - clip.minY) / clip.height : (desired.midX - clip.minX) / clip.width
        anchor.fraction = min(1, max(0, f))
      }
      guard let frame = anchor.frame(anchor.host, pet, duo: actors.count == 2) else { return }
      dock = anchor
      panel.setFrame(spaced(frame, in: clip), display: false)
    } else if let work = NSScreen.screens.first(where: { $0.frame.contains(pos) })?.visibleFrame {
      let frame = spaced(desired, in: work)
      panel.setFrame(CGRect(
        x: max(work.minX, min(work.maxX - frame.width, frame.minX)),
        y: max(work.minY, min(work.maxY - frame.height, frame.minY)),
        width: frame.width, height: frame.height), display: false)
    }
  }
  override func mouseUp(with event: NSEvent) {
    defer {
      startDrag = nil
      liveSpacing = nil
      spacingDrag = nil
      controller.director.cancel()
    }
    guard startDrag != nil else { return }
    if spacingDrag != nil {
      if let liveSpacing { Interaction.shared.spacing = liveSpacing }
      return
    }
    if movedGroup {
      if let anchor = dock, anchor.rim.court {
        CourtHeight.saved = anchor.fraction
      } else if dock == nil, let work = panel.screen?.visibleFrame {
        let frame = panel.frame
        if let f = CourtHeight.fraction(frame.minY, frameHeight: frame.height, in: work) {
          CourtHeight.saved = f
        }
        if work.width > frame.width {
          let f = (frame.minX - work.minX) / (work.width - frame.width)
          prefs.set(Double(min(1, max(0, f))), forKey: "groupWidthFraction")
        }
      }
      return
    }
    if let origin = startDrag, let pet = actors.first, dock != nil {
      let pos = NSEvent.mouseLocation
      if hypot(pos.x - origin.x, pos.y - origin.y) > 6 {
        if controller.director.join(pet, at: pos) { return }
        let target = controller.director.finishDrop(pet, at: pos)
        stop()
        pet.panel.setFrameOrigin(
          NSPoint(x: pos.x - pet.panel.frame.width / 2, y: pos.y - pet.panel.frame.height / 2))
        pet.save()
        pet.resize(reset: false)
        pet.makeRoom(avoiding: pet.neighbours)
        if let target { play(target.rim.kind, [pet], target: target) }
        return
      }
    }
    leave()
  }
  private func addSwap(_ menu: NSMenu) {
    guard actors.count == 2, !leaving, let code = currentKind else { return }
    let verb = [0, 31, 32].contains(code) ? "坐秋千" : "先上场"
    let name = packs[actors[1].index].name
    menu.addItem(
      Item("交换分工 · " + name + verb) {
        guard self.actors.count == 2, self.currentKind == code else { return }
        self.play(
          code, Array(self.actors.reversed()), target: self.dock, joining: true, keepStage: true,
          resume: self.run)
      })
  }
  override func rightMouseDown(with event: NSEvent) {
    let menu = NSMenu()
    Interaction.shared.addMarks(menu, current: currentKind)
    if actors.count == 2 && !leaving { Interaction.shared.addSettings(menu) }
    menu.addItem(controller.reviewItem())
    if let group = animationGroup { group.addMenu(to: menu) }
    controller.addAppearance(to: menu)
    addSwap(menu)
    addExitMenu(menu, actors)
    menu.addItem(Item("结束互动") { self.stop() })
    NSMenu.popUpContextMenu(menu, with: event, for: self)
  }
  var animationGroup: AnimationGroup? {
    currentKind.map { AnimationGroup.stage($0, screen: dock?.host.display != nil) }
  }
  func resizeStage() {
    guard playing, let pet = actors.first, let kind = currentKind, let group = animationGroup else { return }
    if dock != nil {
      nextFollow = 0
      follow(ProcessInfo.processInfo.systemUptime)
      return
    }
    let work = panel.screen?.visibleFrame ?? pet.boundsOnScreen
    let rect = StageSizing.free(kind, pet: pet.panel.frame.height, duo: actors.count == 2,
                                size: group.size, anchor: panel.frame, work: work)
    panel.setFrame(spaced(rect, in: work), display: false)
    if movesAsGroup { positionFree(in: work) }
  }
  func stop() {
    if startDrag != nil { controller.director.cancel() }
    if let p = renderer, p.isRunning { p.terminate() }
    renderer = nil
    currentKind = nil
    run = nil
    liveSpacing = nil
    spacingDrag = nil
    soloFrame = nil
    startDrag = nil
    dock = nil
    leaving = false
    controller.director.schedule()
    panel.orderOut(nil)
    image = nil
    let returning = actors
    actors.removeAll()
    for pet in returning where pet.visible {
      pet.makeRoom(avoiding: pet.neighbours)
      pet.panel.orderFrontRegardless()
    }
  }
  func contains(_ pet: Pet) -> Bool { actors.contains { $0 === pet } }
  private func addExitMenu(_ menu: NSMenu, _ team: [Pet]) {
    let pair = team.map { (id: packs[$0.index].id, name: packs[$0.index].name) }
    let preview: (() -> Void)? =
      playing || team.count != 2
      ? nil
      : {
        guard !self.playing else { return }
        self.play(
          self.duoExit.action(pair[0].id).rawValue, team,
          secondExit: self.duoExit.action(pair[1].id).rawValue)
      }
    duoExit.addMenu(menu, team: pair, preview: preview)
    if !playing {
      let samples = menu.group("预览退场")
      for action in DuoExit.Action.allCases {
        samples.addItem(
          Item(action.title) {
            guard !self.playing else { return }
            self.play(action.rawValue, team)
          })
      }
    }
  }
  func addMenu(_ menu: NSMenu, active: Int?, exports: NSMenu) {
    var selected = controller.pets.filter { $0.visible }
    if let active, let i = selected.firstIndex(where: { $0.index == active }) {
      selected.swapAt(0, i)
    }
    let team = Array(selected.prefix(2))
    addSwap(menu)
    if renderer != nil { menu.addItem(Item("结束互动") { self.stop() }) }
    guard !team.isEmpty else { return }
    let soloLabels = ["荡秋千", "滑滑梯", "跳蹦床", "挖沙", "堆沙堡", "放风筝", "丢沙包", "花园躲猫猫", "太极拳", "八极拳"]
    let duo = team.count == 2
    let games = menu.group(duo ? "游乐场 · 双人" : "游乐场 · 单人")
    let sports = menu.group(duo ? "运动场 · 双人" : "运动场 · 单人")
    // Put alternate cuts next to the original activity. Both use the
    // same court lookup so a sports variant stays attached to its window.
    func addGame(_ parent: NSMenu, _ kind: Int, _ label: String) {
      if duo, let cuts = Duet.choices[kind] {
        let choices = parent.group(label)
        for cut in cuts.reversed() {
          choices.addItem(Item(cut.title) { controller.director.game(cut.code, team) })
        }
      } else {
        parent.addItem(Item(label) { controller.director.game(kind, team) })
      }
    }
    if duo {
      for cut in Duet.extras where [25, 26].contains(cut.code) {
        games.addItem(Item("相遇 · " + cut.title) { self.play(cut.code, team) })
      }
      games.addItem(.separator())
    }
    for k in [0, 1, 2, 3, 4, 5, 7] {
      if k == 3 { games.addItem(.separator()) }
      addGame(games, k, soloLabels[k])
    }
    for (kind, name) in zip(Rim.sports, Rim.sportNames) { addGame(sports, kind, name) }
    sports.addItem(.separator())
    for k in [8, 9] { addGame(sports, k, soloLabels[k]) }
    if selected.count == 2 {
      let solo = games.group("单人开场 · 等搭档加入")
      for k in [0, 1, 2, 3, 4, 5, 7, 6, 18, 19, 20, 8, 9] {
        if k == 6 || k == 8 { solo.addItem(.separator()) }
        let sport = Rim.sports.firstIndex(of: k)
        let title = sport.map { Rim.sportNames[$0] } ?? soloLabels[k]
        solo.addItem(
          Item(title) {
            let edge = sport == nil ? nil : DockTarget.find(team[0], rims: [.sport(k)], pin: true)
            self.play(k, [team[0]], target: edge, loop: true)
          })
      }
    }
    let settings = controller.director.add(menu, team)
    addExitMenu(settings, actors.count == 2 ? actors : team)
    if duo {
      let pair = team.sorted { $0.index < $1.index }
      for orca in [false, true] {
        exports.addItem(
          Item(orca ? "导出双人组合给 Orca…" : "安装双人组合到 Codex…") {
            self.export(pair, orca: orca)
          })
      }
    }
  }
  private func export(_ team: [Pet], orca: Bool) {
    let root =
      orca ? packsRoot.deletingLastPathComponent().appendingPathComponent("Orca") : petHome()
    let p = Process()
    p.executableURL = Self.helper
    p.arguments =
      [orca ? "orca" : "pair", root.path] + team.compactMap { packs[$0.index].dir?.path }
    p.standardOutput = FileHandle.nullDevice
    p.terminationHandler = { proc in
      DispatchQueue.main.async {
        if proc.terminationStatus != 0 {
          alert("组合导出失败", "请检查本地形象和导出目录。已有的同名文件会保留。")
        } else if orca {
          NSWorkspace.shared.open(root)
          alert("已导出双人搭档", "请在 Orca 中选择 duo- 开头的 .codex-pet 文件夹中的 pet.json。")
        } else {
          alert("已安装双人搭档", "请在 Codex 的伙伴设置里刷新并选择「双人搭档」。")
        }
      }
    }
    do { try p.run() } catch { alert("无法导出组合", error.localizedDescription) }
  }
  static func readFrame(from source: FileHandle, width: Int, height: Int = 576) -> (Data, CGImage)?
  {
    let length = width * height * 4
    var bytes = Data()
    while bytes.count < length {
      guard let chunk = try? source.read(upToCount: length - bytes.count), !chunk.isEmpty else {
        break
      }
      bytes.append(chunk)
    }
    guard bytes.count == length, let provider = CGDataProvider(data: bytes as CFData),
      let cg = CGImage(
        width: width, height: height, bitsPerComponent: 8, bitsPerPixel: 32,
        bytesPerRow: width * 4,
        space: CGColorSpaceCreateDeviceRGB(),
        bitmapInfo: CGBitmapInfo(rawValue: CGImageAlphaInfo.premultipliedLast.rawValue),
        provider: provider, decode: nil, shouldInterpolate: true, intent: .defaultIntent)
    else { return nil }
    return (bytes, cg)
  }
  func play(
    _ kind: Int, _ team: [Pet], target: DockTarget? = nil, automated: Bool = false,
    loop: Bool = false,
    joining: Bool = false, keepStage: Bool = false, secondExit: Int? = nil,
    resume: Interaction.Run? = nil
  ) {
    startDrag = nil
    spacingDrag = nil
    liveSpacing = nil
    let base = Duet.base(kind)
    soloFrame = nil
    let previous = panel.frame
    let isExit = DuoExit.Action(rawValue: kind) != nil
    let continuing = playing && (isExit || resume != nil)
    if continuing || keepStage {
      if let p = renderer, p.isRunning { p.terminate() }
      renderer = nil
    } else {
      stop()
    }
    leaving = isExit
    let pinned = loop || target?.pinned == true
    run = !isExit && team.count == 2
      ? resume ?? Interaction.shared.start(kind, pinned: pinned, now: ProcessInfo.processInfo.systemUptime)
      : nil
    let repeatScene = run?.loop ?? pinned
    self.automated = automated
    dock = target
    nextFollow = 0
    guard let first = team.first else { return }
    let p = Process()
    let pipe = Pipe()
    p.executableURL = Self.helper
    var code = String(kind)
    if isExit, team.count == 2, let secondExit, kind != secondExit {
      code += ",\(secondExit)"
    }
    p.arguments =
      [
        target?.impact == true && !joining && repeatScene
          ? "snap" : (repeatScene ? "pin" : "play"), code,
      ]
      + team.compactMap { packs[$0.index].dir?.path }
    sport = Rim.sports.contains(base)
    let variableWidth = target?.rim.court == true || (sport && team.count == 2)
    let interactive = variableWidth || (team.count == 1 && !leaving)
    let input = interactive ? Pipe() : nil
    var environment = ProcessInfo.processInfo.environment
    if joining && !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion {
      environment["PANEPALS_JOIN_LIGHT"] = "1"
    }
    if let input {
      _ = fcntl(input.fileHandleForWriting.fileDescriptor, F_SETNOSIGPIPE, 1)
      p.standardInput = input
      environment["PANEPALS_INTERACTIVE"] = "1"
    }
    let swings = [0, 14, 24, 31, 32]
    let inheritsPhase =
      keepStage && swings.contains(base)
      && currentKind.map { swings.contains(Duet.base($0)) } == true
    let timeOffset = inheritsPhase ? sceneTime : 0
    if inheritsPhase, let currentKind {
      environment["PANEPALS_JOIN_SWING"] = "\(Duet.base(currentKind)) \(timeOffset)"
    }
    p.environment = environment
    p.standardOutput = pipe
    do { try p.run() } catch {
      stop()
      if !automated { alert("无法启动游乐场", error.localizedDescription) }
      return
    }
    for pet in team { pet.gesture.cancel(pet) }
    let bounds = first.boundsOnScreen
    actors = team
    if let target {
      guard let frame = target.frame(target.host, first, duo: team.count == 2) else {
        p.terminate()
        stop()
        return
      }
      panel.setFrame(spaced(frame, in: target.host.rect.intersection(target.host.work)), display: false)
    } else if !keepStage {
      let work = continuing ? panel.screen?.visibleFrame ?? bounds : bounds
      let frame = StageSizing.free(kind, pet: first.panel.frame.height, duo: team.count == 2,
        size: AnimationGroup.stage(kind).size, anchor: continuing ? previous : first.panel.frame, work: work)
      panel.setFrame(spaced(frame, in: work), display: false)
    } else if duoCourt {
      panel.setFrame(spaced(previous, in: courtBounds), display: false)
    }
    if !leaving && !joining && !continuing && !keepStage && target == nil && (team.count > 1 || sport) {
      positionFree(in: bounds)
    }
    panel.level = first.panel.level
    panel.alphaValue = first.panel.alphaValue
    panel.ignoresMouseEvents =
      automated || first.panel.ignoresMouseEvents
    renderer = p
    currentKind = kind
    // Wait for the first complete frame before hiding the original pet windows.
    DispatchQueue.global(qos: .userInitiated).async {
      let source = pipe.fileHandleForReading
      defer { try? input?.fileHandleForWriting.close() }
      var count = 0
      var start = 0.0
      while p.isRunning || count > 0 {
        var width = 864
        if let input {
          let (w, light) = DispatchQueue.main.sync { () -> (Int, UInt32) in
            guard self.renderer === p else { return (0, 0) }
            let size = self.panel.frame.size
            let w =
              variableWidth
              ? max(864, min(3456, Int((576 * size.width / max(1, size.height)).rounded()))) : 864
            return (w, UInt32(first.light * 255))
          }
          if w == 0 { break }
          width = w
          var request = (UInt32(w) | (light << 16)).littleEndian
          do {
            try input.fileHandleForWriting.write(
              contentsOf: withUnsafeBytes(of: &request) { Data($0) })
          } catch { break }
        }
        guard let (bytes, cg) = Self.readFrame(from: source, width: width) else { break }
        let now = ProcessInfo.processInfo.systemUptime
        if count == 0 { start = now }
        let delay = start + Double(count) / 30 - now
        if delay > 0 { Thread.sleep(forTimeInterval: delay) }
        let keep = DispatchQueue.main.sync { () -> Bool in
          guard self.renderer === p else { return false }
          let display =
            target?.rim.vertical == true
            ? (cg.cropping(
              to: CGRect(x: [10, 22, 28].contains(base) ? 432 : 0, y: 0, width: 432, height: 576))
              ?? cg)
            : cg
          let crop = target?.rim.vertical == true && [10, 22, 28].contains(base) ? 432 : 0
          self.sceneTime =
            timeOffset
            + max(0, Double(count) / 30 - (target?.impact == true && !joining ? 0.09 : 0))
          if team.count == 1 && !self.leaving {
            self.soloFrame = (bytes, width, crop)
          }
          self.updateHitTesting(bytes, width: width, crop: crop)
          self.image = NSImage(
            cgImage: display, size: NSSize(width: display.width, height: display.height))
          if count == 0 {
            for pet in team { pet.panel.orderOut(nil) }
            self.panel.orderFrontRegardless()
            if team.count == 1 && !self.leaving {
              for pet in controller.pets where pet.visible && pet !== first {
                pet.panel.orderFrontRegardless()
              }
            }
          }
          return true
        }
        if !keep { break }
        count += 1
      }
      try? source.close()
      p.waitUntilExit()
      DispatchQueue.main.async {
        if self.renderer === p {
          if p.terminationStatus == 0 && !self.leaving {
            self.completed()
          } else {
            self.stop()
            if p.terminationStatus != 0 && !automated { alert("游乐场播放失败", "请检查本地形象文件是否完整。") }
          }
        }
      }
    }
  }
}
