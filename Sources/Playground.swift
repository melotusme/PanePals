import Cocoa

// A single transparent panel keeps both performers on the same animation clock.
final class Playground: NSImageView {
  let panel = NSPanel(
    contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel],
    backing: .buffered, defer: false)
  private var renderer: Process?
  private var actors = [Pet]()
  var playing: Bool { renderer != nil }
  private var dock: DockTarget?
  private var leaving = false
  private var automated = false
  private var nextFollow = 0.0
  private var startDrag: NSPoint?
  func follow(_ now: Double) {
    guard let target = dock, let pet = actors.first, now >= nextFollow else { return }
    nextFollow = now + 0.08
    guard
      let host = HostWindow.visible().first(where: {
        $0.id == target.host.id && $0.pid == target.host.pid
      }), let rect = target.frame(host, pet)
    else {
      stop()
      return
    }
    if panel.frame != rect { panel.setFrame(rect, display: false) }
  }
  func leave() {
    if leaving || actors.isEmpty {
      stop()
      return
    }
    play(controller.director.exits.draw(15..<18), actors, automated: automated)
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
  override func mouseDown(with event: NSEvent) { startDrag = NSEvent.mouseLocation }
  override func mouseDragged(with event: NSEvent) {
    guard let origin = startDrag, let pet = actors.first, dock != nil else { return }
    let pos = NSEvent.mouseLocation
    if hypot(pos.x - origin.x, pos.y - origin.y) > 6 { controller.director.preview(pet, at: pos) }
  }
  override func mouseUp(with event: NSEvent) {
    defer {
      startDrag = nil
      controller.director.cancel()
    }
    if let origin = startDrag, let pet = actors.first, dock != nil {
      let pos = NSEvent.mouseLocation
      if hypot(pos.x - origin.x, pos.y - origin.y) > 6 {
        stop()
        pet.panel.setFrameOrigin(
          NSPoint(x: pos.x - pet.panel.frame.width / 2, y: pos.y - pet.panel.frame.height / 2))
        pet.save()
        pet.resize(reset: false)
        controller.director.dropped(pet, at: pos)
        return
      }
    }
    leave()
  }
  override func rightMouseDown(with event: NSEvent) { stop() }
  func stop() {
    if let p = renderer, p.isRunning { p.terminate() }
    renderer = nil
    dock = nil
    leaving = false
    controller.director.schedule()
    panel.orderOut(nil)
    image = nil
    for pet in actors where pet.visible { pet.panel.orderFrontRegardless() }
    actors.removeAll()
  }
  func contains(_ pet: Pet) -> Bool { actors.contains { $0 === pet } }
  func addMenu(_ menu: NSMenu, active: Int?, exports: NSMenu) {
    var selected = controller.pets.filter { $0.visible }
    if let active, let i = selected.firstIndex(where: { $0.index == active }) {
      selected.swapAt(0, i)
    }
    let team = Array(selected.prefix(2))
    if renderer != nil { menu.addItem(Item("结束游乐场") { self.stop() }) }
    guard !team.isEmpty else { return }
    let labels =
      team.count == 2
      ? [
        "一起荡秋千 · 另一人推", "排队滑滑梯", "手拉手跳蹦床", "一起挖沙", "一起堆沙堡", "一起放风筝", "互丢沙包", "花园躲猫猫", "双人太极",
        "双人八极拳",
      ]
      : ["荡秋千", "滑滑梯", "跳蹦床", "挖沙", "堆沙堡", "放风筝", "抛接沙包", "花园躲猫猫", "太极拳", "八极拳"]
    controller.director.add(menu, team)
    let games = NSMenu()
    let entry = NSMenuItem(
      title: team.count == 2 ? "游乐场 · 双人" : "游乐场 · 单人", action: nil, keyEquivalent: "")
    entry.submenu = games
    menu.addItem(entry)
    for (n, label) in labels.enumerated() where n != 6 {
      games.addItem(Item(label) { self.play(n, team) })
    }
    if team.count == 2 {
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
  func play(_ kind: Int, _ team: [Pet], target: DockTarget? = nil, automated: Bool = false) {
    let previous = panel.frame
    let continuing = (15...17).contains(kind) && playing
    if continuing {
      if let p = renderer, p.isRunning { p.terminate() }
      renderer = nil
    } else {
      stop()
    }
    leaving = (15...17).contains(kind)
    self.automated = automated
    dock = target
    nextFollow = 0
    guard let first = team.first else { return }
    let p = Process()
    let pipe = Pipe()
    p.executableURL = Self.helper
    p.arguments =
      [target?.impact == true ? "snap" : (target?.pinned == true ? "pin" : "play"), String(kind)]
      + team.compactMap { packs[$0.index].dir?.path }
    let input = target?.rim.court == true ? Pipe() : nil
    if let input {
      _ = fcntl(input.fileHandleForWriting.fileDescriptor, F_SETNOSIGPIPE, 1)
      p.standardInput = input
      p.environment = ProcessInfo.processInfo.environment.merging(["PANEPALS_COURT": "1"]) {
        _, new in new
      }
    }
    p.standardOutput = pipe
    do { try p.run() } catch {
      stop()
      if !automated { alert("无法启动游乐场", error.localizedDescription) }
      return
    }
    let bounds = first.boundsOnScreen
    let old = first.panel.frame
    let width = min(bounds.width - 12, (bounds.height - 12) * 1.5, max(420, old.height * 3), 1296)
    let height = width / 1.5
    panel.setFrame(
      NSRect(
        x: max(bounds.minX, min(bounds.maxX - width, old.midX - width / 2)),
        y: max(bounds.minY, min(bounds.maxY - height, old.minY)), width: width, height: height),
      display: false)
    if let target {
      guard let frame = target.frame(target.host, first) else {
        p.terminate()
        stop()
        return
      }
      panel.setFrame(frame, display: false)
    }
    if continuing {
      let screen = panel.screen?.visibleFrame ?? bounds
      let w = min(screen.width, previous.height * 1.5)
      let x = max(screen.minX, min(screen.maxX - w, previous.midX - w / 2))
      panel.setFrame(NSRect(x: x, y: previous.minY, width: w, height: w / 1.5), display: false)
    }
    panel.level = first.panel.level
    panel.alphaValue = first.panel.alphaValue
    panel.ignoresMouseEvents =
      automated || first.panel.ignoresMouseEvents || target?.rim.court == true
    actors = team
    renderer = p
    // Wait for the first complete frame before hiding the original pet windows.
    DispatchQueue.global(qos: .userInitiated).async {
      let source = pipe.fileHandleForReading
      defer { try? input?.fileHandleForWriting.close() }
      var count = 0
      var start = 0.0
      while p.isRunning || count > 0 {
        var width = 864
        if let input {
          width = DispatchQueue.main.sync {
            guard self.renderer === p else { return 0 }
            let size = self.panel.frame.size
            return max(864, min(3456, Int((576 * size.width / max(1, size.height)).rounded())))
          }
          if width == 0 { break }
          var request = UInt32(width).littleEndian
          do {
            try input.fileHandleForWriting.write(
              contentsOf: withUnsafeBytes(of: &request) { Data($0) })
          } catch { break }
        }
        let length = width * 576 * 4
        var bytes = Data()
        while bytes.count < length {
          guard let chunk = try? source.read(upToCount: length - bytes.count), !chunk.isEmpty else {
            break
          }
          bytes.append(chunk)
        }
        guard bytes.count == length, let provider = CGDataProvider(data: bytes as CFData),
          let cg = CGImage(
            width: width, height: 576, bitsPerComponent: 8, bitsPerPixel: 32,
            bytesPerRow: width * 4,
            space: CGColorSpaceCreateDeviceRGB(),
            bitmapInfo: CGBitmapInfo(rawValue: CGImageAlphaInfo.premultipliedLast.rawValue),
            provider: provider, decode: nil, shouldInterpolate: true, intent: .defaultIntent)
        else { break }
        let now = ProcessInfo.processInfo.systemUptime
        if count == 0 { start = now }
        let delay = start + Double(count) / 30 - now
        if delay > 0 { Thread.sleep(forTimeInterval: delay) }
        let keep = DispatchQueue.main.sync { () -> Bool in
          guard self.renderer === p else { return false }
          let display =
            target?.rim.vertical == true
            ? (cg.cropping(
              to: CGRect(x: kind == 10 || kind == 22 ? 432 : 0, y: 0, width: 432, height: 576))
              ?? cg)
            : cg
          self.image = NSImage(
            cgImage: display, size: NSSize(width: display.width, height: display.height))
          if count == 0 {
            for pet in team { pet.panel.orderOut(nil) }
            self.panel.orderFrontRegardless()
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
            self.leave()
          } else {
            self.stop()
            if p.terminationStatus != 0 && !automated { alert("游乐场播放失败", "请检查本地形象文件是否完整。") }
          }
        }
      }
    }
  }
}
