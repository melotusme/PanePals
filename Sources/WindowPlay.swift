import Cocoa

enum Side { case left, right, top, bottom }
enum CourtHeight {
  // Fraction of free vertical travel, measured from the bottom in AppKit.
  static var saved: CGFloat {
    get { min(1, max(0, CGFloat(prefs.double(forKey: "courtHeightFraction")))) }
    set { prefs.set(Double(newValue), forKey: "courtHeightFraction") }
  }
  static func fraction(_ y: CGFloat, frameHeight: CGFloat, in clip: CGRect) -> CGFloat? {
    let travel = clip.height - frameHeight
    guard travel > 0 else { return nil }
    return min(1, max(0, (y - clip.minY) / travel))
  }
}
struct Rim {
  let side: Side
  let inside: Bool
  let kind: Int
  let label: String
  var vertical: Bool { side == .left || side == .right }
  var court: Bool { Self.sports.contains(kind) }
  static let sports = [6, 18, 19, 20]
  static let sportNames = ["丢沙包", "打羽毛球", "踢毽子", "踢足球"]
  static func sport(_ k: Int) -> Rim {
    Rim(side: .bottom, inside: true, kind: k, label: sportNames[sports.firstIndex(of: k)!])
  }
  static func choices(_ inside: Bool) -> [Rim] {
    let poses: [(Side, Int, String)] = [
      (.left, inside ? 21 : 10, "左侧 · 探头"), (.right, inside ? 22 : 11, "右侧 · 探头"),
      (.bottom, 12, "下沿 · 挖宝"), (.top, inside ? 23 : 13, "上沿 · 睡觉"),
      (.bottom, inside ? 13 : 23, "下沿 · 睡觉"), (.top, inside ? 14 : 24, "上沿 · 荡秋千"),
      (.bottom, inside ? 24 : 14, "下沿 · 荡秋千"),
    ]
    return poses.map { Rim(side: $0.0, inside: inside, kind: $0.1, label: $0.2) }
  }
  static let stars: [Rim] = [
    Rim(side: .left, inside: true, kind: 27, label: "左侧 · 点星"),
    Rim(side: .right, inside: true, kind: 28, label: "右侧 · 点星"),
    Rim(side: .top, inside: true, kind: 29, label: "上沿 · 吊云摘星"),
    Rim(side: .bottom, inside: true, kind: 30, label: "下沿 · 跃过滚星"),
  ]
  static func pushes(_ inside: Bool) -> [Rim] {
    [
      Rim(side: .top, inside: inside, kind: inside ? 31 : 32, label: "上沿 · 帮忙推秋千"),
      Rim(side: .bottom, inside: inside, kind: inside ? 32 : 31, label: "下沿 · 帮忙推秋千"),
    ]
  }
  // Menu order must not change drag priority or Command-key cycling.
  static func sections(inside: Bool, duo: Bool) -> [[Rim]] {
    let items = choices(inside) + (inside ? stars : []) + (duo ? pushes(inside) : [])
    return [Side.left, .right, .top, .bottom].map { side in
      items.filter { $0.side == side }
    }
  }
  static let screen = stars + choices(true)
  static let all = screen + choices(false)
  func frame(_ host: CGRect, in work: CGRect, height: CGFloat, fraction: CGFloat,
             size: Int = 100, duo: Bool = false) -> CGRect? {
    let clip = host.intersection(work)
    guard !clip.isEmpty, (0...1).contains(fraction) else { return nil }
    let desired = max(96, StageSizing.height(kind, pet: height, duo: duo, size: size))
    if court {
      let fill = min(height * 2, 320, ceil(clip.width / 6))
      let scaled = floor(fill * CGFloat(StageSizing.percent(size)) / 100)
      let h = min(clip.height, clip.width / 1.5, max(desired, scaled))
      guard h >= 96 else { return nil }
      let w = min(clip.width, h * 6)
      return CGRect(
        x: clip.midX - w / 2, y: clip.minY + (clip.height - h) * fraction, width: w, height: h)
    }
    let free: CGFloat
    switch side {
    case .left: free = inside ? clip.width : host.minX - work.minX
    case .right: free = inside ? clip.width : work.maxX - host.maxX
    case .top: free = inside ? clip.height : work.maxY - host.maxY
    case .bottom: free = inside ? clip.height : host.minY - work.minY
    }
    let h =
      vertical
      ? min(desired, free / 0.75, clip.height) : min(desired, free, clip.width / 1.5)
    guard h >= 96 else { return nil }
    let w = h * (vertical ? 0.75 : 1.5)
    let x: CGFloat
    let y: CGFloat
    if vertical {
      if side == .left {
        x = inside ? clip.minX : host.minX - w
      } else {
        x = inside ? clip.maxX - w : host.maxX
      }
      y = min(clip.maxY - h, max(clip.minY, clip.minY + clip.height * fraction - h / 2))
    } else {
      x = min(clip.maxX - w, max(clip.minX, clip.minX + clip.width * fraction - w / 2))
      if side == .top {
        y = inside ? clip.maxY - h : host.maxY
      } else {
        y = inside ? clip.minY : host.minY - h
      }
    }
    return CGRect(x: x, y: y, width: w, height: h)
  }
  func distance(_ at: CGPoint, _ b: CGRect, _ r: CGRect) -> CGFloat {
    let pointer: CGFloat
    let body: CGFloat
    switch side {
    case .left:
      pointer = at.x - r.minX
      body = (inside ? b.minX : b.maxX) - r.minX
    case .right:
      pointer = r.maxX - at.x
      body = (inside ? b.maxX : b.minX) - r.maxX
    case .top:
      pointer = r.maxY - at.y
      body = (inside ? b.maxY : b.minY) - r.maxY
    case .bottom:
      pointer = at.y - r.minY
      body = (inside ? b.minY : b.maxY) - r.minY
    }
    return (pointer >= 0) == inside ? min(abs(pointer), abs(body)) : .infinity
  }
}
struct HostWindow {
  let id: CGWindowID
  let pid: pid_t
  let rect, work: CGRect
  var display: CGDirectDisplayID? = nil
  static var displays: [HostWindow] {
    NSScreen.screens.compactMap { screen in
      guard let id = screen.deviceDescription[NSDeviceDescriptionKey("NSScreenNumber")] as? NSNumber
      else { return nil }
      let area = screen.visibleFrame
      return HostWindow(id: 0, pid: 0, rect: area, work: area, display: id.uint32Value)
    }
  }
  func refreshed() -> HostWindow? {
    if let display { return Self.displays.first { $0.display == display } }
    return Self.visible().first { $0.id == id && $0.pid == pid }
  }
  static func visible() -> [HostWindow] {
    guard let origin = NSScreen.screens.first?.frame.maxY,
      let rows = CGWindowListCopyWindowInfo(
        [.optionOnScreenOnly, .excludeDesktopElements], kCGNullWindowID) as? [[String: Any]]
    else { return [] }
    let screens = NSScreen.screens.map { $0.visibleFrame }
    return rows.compactMap { row in
      guard row[kCGWindowLayer as String] as? Int == 0,
        let id = row[kCGWindowNumber as String] as? CGWindowID,
        let owner = row[kCGWindowOwnerPID as String] as? pid_t, owner != getpid(),
        let bounds = row[kCGWindowBounds as String] as? [String: Any],
        var box = CGRect(dictionaryRepresentation: bounds as CFDictionary), box.width >= 220,
        box.height >= 145
      else { return nil }
      box.origin.y = origin - box.maxY
      guard let work = screens.max(by: { box.intersection($0).area < box.intersection($1).area }),
        work.intersects(box)
      else { return nil }
      return HostWindow(id: id, pid: owner, rect: box, work: work)
    }
  }
}
extension CGRect { fileprivate var area: CGFloat { isNull ? 0 : width * height } }

struct DockTarget {
  var host: HostWindow
  var rim: Rim
  var fraction: CGFloat
  let pinned: Bool
  let impact: Bool
  // All actions along one face have identical geometry. Never cycle across
  // the corner, to the opposite side of the glass or into a different app.
  var options: [Rim] {
    (host.display == nil ? Rim.all : Rim.screen).filter {
      $0.side == rim.side && $0.inside == rim.inside
    }
  }
  func sameEdge(_ other: DockTarget) -> Bool {
    host.display == other.host.display && host.id == other.host.id && host.pid == other.host.pid
      && rim.side == other.rim.side && rim.inside == other.rim.inside
  }
  mutating func advance() {
    let choices = options
    guard let index = choices.firstIndex(where: { $0.kind == rim.kind }) else { return }
    rim = choices[(index + 1) % choices.count]
  }
  static func atPointer(_ pet: Pet, _ point: CGPoint) -> DockTarget? {
    screen(pet, rims: Rim.screen, drop: point)
      ?? find(pet, rims: Rim.all, drop: point, pin: true)
  }
  func frame(_ window: HostWindow, _ pet: Pet, duo: Bool = false) -> CGRect? {
    rim.frame(window.rect, in: window.work, height: pet.idleFrame.height,
              fraction: fraction, size: AnimationGroup.stage(rim.kind, screen: window.display != nil).size, duo: duo)
  }
  // Work-area edges remain available on a bare desktop. A drop in the
  // menu bar or Dock is projected back to the nearest usable pixel.
  static func screen(_ pet: Pet, rims: [Rim], drop: CGPoint? = nil, pin: Bool = true) -> DockTarget?
  {
    let box = drop.map { pet.dragFrame(at: $0) } ?? pet.panel.frame
    let at = drop ?? CGPoint(x: box.midX, y: box.midY)
    let screens = HostWindow.displays
    guard
      let host = screens.first(where: { $0.work.contains(at) })
        ?? screens.max(by: { $0.work.intersection(box).area < $1.work.intersection(box).area }),
      drop == nil || host.work.intersects(box) || host.work.contains(at)
    else { return nil }
    return screenTarget(host, rims: rims, box: box, point: at, dragging: drop != nil, pin: pin)
  }
  static func screenTarget(
    _ host: HostWindow, rims: [Rim], box: CGRect, point: CGPoint, dragging: Bool, pin: Bool
  ) -> DockTarget? {
    let r = host.work
    guard !r.isEmpty else { return nil }
    let at = CGPoint(x: min(r.maxX, max(r.minX, point.x)), y: min(r.maxY, max(r.minY, point.y)))
    var best: DockTarget?
    var closest = CGFloat.infinity
    let tolerance = max(18, min(56, box.height * 0.16))
    for rim in rims where rim.inside && !rim.court {
      let f = rim.vertical ? (at.y - r.minY) / r.height : (at.x - r.minX) / r.width
      guard rim.frame(r, in: r, height: box.height, fraction: f, size: AnimationGroup.screen.size) != nil else { continue }
      let pointer: CGFloat
      switch rim.side {
      case .left: pointer = at.x - r.minX
      case .right: pointer = r.maxX - at.x
      case .top: pointer = r.maxY - at.y
      case .bottom: pointer = at.y - r.minY
      }
      let distance = rim.distance(at, box, r)
      // At corners prefer the pointer edge over a trailing foot.
      let score = pointer <= tolerance ? pointer : tolerance + distance
      guard !dragging || (distance <= tolerance && score < closest) else { continue }
      let target = DockTarget(host: host, rim: rim, fraction: f, pinned: pin, impact: dragging)
      if !dragging { return target }
      best = target
      closest = score
    }
    return best
  }
  static func find(_ pet: Pet, rims: [Rim], drop: NSPoint? = nil, pin: Bool = false,
                   duo: Bool = false) -> DockTarget?
  {
    let box = drop.map { pet.dragFrame(at: $0) } ?? pet.panel.frame
    var best: DockTarget?
    var distance = max(18, min(56, box.height * 0.16)) + 0.01
    var covered = [CGRect]()
    for window in HostWindow.visible() {
      let clip = window.rect.intersection(window.work)
      defer { covered.append(clip) }
      guard window.work.intersects(box) else { continue }
      let at = drop ?? CGPoint(x: clip.midX, y: clip.midY)
      for rim in rims {
        let fraction =
          rim.court
          ? CourtHeight.saved
          : (rim.vertical ? (at.y - clip.minY) / clip.height : (at.x - clip.minX) / clip.width)
        let delta = drop == nil ? 0 : rim.distance(at, box, clip)
        guard delta < distance else { continue }
        let target = DockTarget(
          host: window, rim: rim, fraction: fraction, pinned: pin, impact: drop != nil)
        guard let rect = target.frame(window, pet, duo: duo) else { continue }
        var contact = at
        switch rim.side {
        case .left: contact.x = clip.minX + 1
        case .right: contact.x = clip.maxX - 1
        case .top: contact.y = clip.maxY - 1
        case .bottom: contact.y = rim.court ? rect.midY : clip.minY + 1
        }
        guard
          !covered.contains(where: {
            $0.contains(contact) || $0.contains(CGPoint(x: rect.midX, y: rect.midY))
              || ($0.intersects(rect) && rim.court)
          })
        else { continue }
        if drop == nil { return target }
        distance = delta
        best = target
      }
    }
    return best
  }
}

// A mouse-transparent preview stays on the selected side, above the dragged pet.
final class SnapHint: NSView {
  let panel = NSPanel(
    contentRect: .zero, styleMask: [.borderless, .nonactivatingPanel], backing: .buffered,
    defer: false)
  var rim: Rim?
  private var caption = ""
  private var still: NSImage?
  private weak var guest: Pet?
  private weak var host: Pet?
  private func clearLight() {
    host?.light = 0
    guest?.light = 0
    guest = nil
    host = nil
  }
  private func illuminate() {
    guard let host else { return }
    let phase = ProcessInfo.processInfo.systemUptime * 9
    let strength =
      NSWorkspace.shared.accessibilityDisplayShouldReduceMotion ? 0.26 : 0.32 + 0.22 * sin(phase)
    host.light = strength
    guest?.light = strength
  }
  var timer: Timer?
  init() {
    super.init(frame: .zero)
    panel.contentView = self
    panel.isOpaque = false
    panel.backgroundColor = .clear
    panel.hasShadow = false
    panel.ignoresMouseEvents = true
    panel.level = .popUpMenu
    panel.hidesOnDeactivate = false
    panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
  }
  required init?(coder: NSCoder) { fatalError() }
  func show(_ target: DockTarget?, _ pet: Pet) {
    guard let target, let rect = target.frame(target.host, pet) else {
      hide()
      return
    }
    clearLight()
    still = nil
    rim = target.rim
    let whereTo = target.host.display != nil ? "屏幕" : (target.rim.inside ? "内侧" : "外侧")
    caption = "\(whereTo) · \(target.rim.label)"
    if target.options.count > 1 { caption += "  ⌘换" }
    present(rect)
  }
  func tap(_ reaction: TapReaction, pet: Pet, number: Int) {
    // A still belongs to the chooser. Only mouseUp may animate the pet.
    still = reaction.image(packs[pet.index], 0.48)
    caption = "\(TapReaction.names[reaction.kind])  \(number)/\(TapReaction.names.count)"
    above(pet.panel.frame, pet)
  }
  func invite(_ match: Encounter, guest: Pet) {
    still = nil
    self.host = match.host
    self.guest = guest
    illuminate()
    rim = nil
    var title = match.duet.title + (match.swapped ? " · 换位" : "")
    if [0, 31, 32].contains(match.duet.code) {
      let rider = match.swapped ? guest : match.host
      title = String(packs[rider.index].name.prefix(7)) + " 坐秋千"
    }
    caption = "松手 · " + title + "  ⌘ 切换"
    above(match.box, match.host)
  }
  private func above(_ box: CGRect, _ pet: Pet) {
    // Keep the text above the silhouettes, never fill the target rectangle.
    let work =
      NSScreen.screens.first { $0.frame.contains(CGPoint(x: box.midX, y: box.midY)) }?
      .visibleFrame ?? pet.boundsOnScreen
    let width = min(work.width, still != nil ? 194 : max(170, CGFloat(caption.count) * 14 + 20))
    let height: CGFloat = still != nil ? 64 : 38
    let x = max(work.minX, min(work.maxX - width, box.midX - width / 2))
    let y = box.maxY + height <= work.maxY ? box.maxY : max(work.minY, box.minY - height)
    present(CGRect(x: x, y: y, width: width, height: height))
  }
  private func present(_ rect: CGRect) {
    panel.setFrame(rect, display: false)
    if still == nil && timer == nil {
      let t = Timer(timeInterval: 1 / 30, repeats: true) { [weak self] _ in
        self?.illuminate()
        self?.needsDisplay = true
      }
      RunLoop.main.add(t, forMode: .common)
      timer = t
    }
    if !panel.isVisible { panel.orderFrontRegardless() }
    needsDisplay = true
  }
  func hide() {
    clearLight()
    timer?.invalidate()
    timer = nil
    panel.orderOut(nil)
    rim = nil
    still = nil
    caption = ""
  }
  override func draw(_ dirtyRect: NSRect) {
    guard !caption.isEmpty else { return }
    NSColor.clear.setFill()
    bounds.fill(using: .copy)
    if let still {
      NSColor(white: 0.10, alpha: 0.94).setFill()
      NSBezierPath(roundedRect: bounds.insetBy(dx: 2, dy: 4), xRadius: 13, yRadius: 13).fill()
      still.draw(in: CGRect(x: 8, y: 8, width: 44, height: 48))
      caption.draw(
        at: CGPoint(x: 59, y: 33),
        withAttributes: [
          .font: NSFont.systemFont(ofSize: 14, weight: .semibold), .foregroundColor: NSColor.white,
        ])
      "⌘ 切换 · 松手播放".draw(
        at: CGPoint(x: 59, y: 13),
        withAttributes: [
          .font: NSFont.systemFont(ofSize: 12, weight: .medium),
          .foregroundColor: NSColor(white: 0.9, alpha: 1),
        ])
      return
    }
    let pulse =
      NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
      ? 0.5 : (1 + sin(ProcessInfo.processInfo.systemUptime * 8)) / 2
    let accent =
      (rim?.inside ?? true)
      ? NSColor(srgbRed: 0.13, green: 0.92, blue: 0.78, alpha: 1)
      : NSColor(srgbRed: 1, green: 0.73, blue: 0.26, alpha: 1)
    if let rim {
      let outline = NSBezierPath(
        roundedRect: bounds.insetBy(dx: 3, dy: 3), xRadius: 15, yRadius: 15)
      accent.withAlphaComponent(0.08 + 0.06 * pulse).setFill()
      outline.fill()
      accent.withAlphaComponent(0.8).setStroke()
      outline.lineWidth = 2
      outline.stroke()
      let rail: NSRect
      if rim.vertical {
        rail = NSRect(
          x: (rim.side == .left) == rim.inside ? 0 : bounds.width - 6, y: 12, width: 6,
          height: bounds.height - 24)
      } else {
        rail = NSRect(
          x: 12, y: (rim.side == .bottom) == rim.inside ? 0 : bounds.height - 6,
          width: bounds.width - 24, height: 6)
      }
      accent.setFill()
      NSBezierPath(roundedRect: rail, xRadius: 3, yRadius: 3).fill()
      let r = 4 + 2 * pulse
      NSColor.white.setFill()
      NSBezierPath(ovalIn: NSRect(x: rail.midX - r, y: rail.midY - r, width: r * 2, height: r * 2))
        .fill()
    }
    let label = caption as NSString
    var attrs: [NSAttributedString.Key: Any] = [
      .font: NSFont.systemFont(ofSize: 13, weight: .semibold), .foregroundColor: NSColor.white,
    ]
    let width = label.size(withAttributes: attrs).width
    if width > bounds.width - 16 {
      attrs[.font] = NSFont.systemFont(
        ofSize: max(8, 13 * (bounds.width - 16) / width), weight: .semibold)
    }
    let text = label.size(withAttributes: attrs)
    let pill = NSRect(
      x: bounds.midX - text.width / 2 - 7, y: bounds.maxY - text.height - 16,
      width: text.width + 14, height: text.height + 10)
    NSColor(white: 0.10, alpha: 0.92).setFill()
    NSBezierPath(roundedRect: pill, xRadius: 10, yRadius: 10).fill()
    label.draw(at: NSPoint(x: pill.minX + 7, y: pill.minY + 5), withAttributes: attrs)
  }
}
struct Deck {
  var remaining = [Int]()
  var last: Int?
  // Keep the original indices valid across changes to the hidden set.
  mutating func pick(_ range: Range<Int>, allowing: (Int) -> Bool) -> Int? {
    for _ in 0..<(remaining.count + range.count) {
      let next = draw(range)
      if allowing(next) { return next }
    }
    return nil
  }
  mutating func draw(_ range: Range<Int>) -> Int {
    if remaining.isEmpty {
      remaining = Array(range).shuffled()
      if remaining.count > 1 && remaining.last == last { remaining.swapAt(0, remaining.count - 1) }
    }
    let next = remaining.removeLast()
    last = next
    return next
  }
}

struct CommandPress {
  var down: Bool
  mutating func pressed(_ flags: NSEvent.ModifierFlags) -> Bool {
    let wasDown = down
    down = flags.contains(.command)
    return down && !wasDown
  }
}

final class Director {
  static let strategies = ["仅手动", "安静陪伴", "均衡随机", "活泼互动", "优先玩窗口"]
  var mode: Int { min(4, max(0, prefs.integer(forKey: "playStrategy"))) }
  var next = 0.0
  var scenes = Deck(), exits = Deck(), edges = Deck()
  var snap: Bool { !prefs.bool(forKey: "snapDisabled") }
  var times: [ClosedRange<Double>] { [0...0, 300...540, 90...180, 35...70, 60...120] }
  func schedule() { next = ProcessInfo.processInfo.systemUptime + Double.random(in: times[mode]) }
  func tick(_ now: Double, _ controller: Controller) {
    let stage = controller.playground
    if stage.playing {
      stage.follow(now)
      return
    }
    guard mode > 0, now >= next, !controller.sessions.expanded else { return }
    schedule()
    let visible = controller.pets.filter { $0.visible }
    guard !visible.isEmpty,
      visible.allSatisfy({
        !$0.nap && !$0.gesture.active && !$0.touch.active && $0.drag == nil && $0.dailyMotion == nil
          && $0.seatedWave == nil && $0.queue.count <= 2
      }),
      !controller.alerts.showing
    else { return }
    let actors = Array(visible.shuffled().prefix(2))
    if mode == 1 {
      if let n = Interaction.shared.dailyChoice([0, 1, 2, 6, 8]) { actors.first?.performAction(n) }
      return
    }
    random(actors, auto: true)
  }
  func game(_ k: Int, _ team: [Pet], auto: Bool = false) {
    guard let pet = team.first else { return }
    let base = Duet.base(k)
    let anchor = Rim.sports.contains(base) ? DockTarget.find(pet, rims: [.sport(base)]) : nil
    controller.playground.play(k, team, target: anchor, automated: auto)
  }
  func random(_ team: [Pet], auto: Bool) {
    guard let pet = team.first else { return }
    let hidden = Interaction.shared.marked(.hidden)
    func allowed(_ rim: Rim) -> Bool { !hidden.contains(rim.kind) }
    if mode == 4 || Int.random(in: 0..<3) == 0 {
      if Bool.random(), let target = DockTarget.screen(pet, rims: Rim.screen.filter(allowed).shuffled(), pin: false)
      {
        controller.playground.play(target.rim.kind, team, target: target, automated: auto)
        return
      }
      let pool = Rim.all + Rim.sports.map { Rim.sport($0) }
      if let first = edges.pick(pool.indices, allowing: { allowed(pool[$0]) }) {
        var order = pool
        let preferred = order.remove(at: first)
        let rims = [preferred] + order.filter(allowed).shuffled()
        if let anchor = DockTarget.find(pet, rims: rims, duo: team.count == 2) {
          controller.playground.play(anchor.rim.kind, team, target: anchor, automated: auto)
          return
        }
      }
    }
    let kinds = Interaction.games
    if let i = scenes.pick(kinds.indices, allowing: { !hidden.contains(kinds[$0]) }) {
      game(kinds[i], team, auto: auto)
    } else if !auto {
      alert("没有可随机播放的动作", "可以在「已隐藏」中恢复游乐场或运动场动作。")
    }
  }
  private lazy var hint = SnapHint()
  private var candidate: DockTarget?
  private var encounter: Encounter?
  private var command = CommandPress(down: false)
  private var tracking: Timer?
  private var modifierMonitor: Any?
  private var selection: TapSelection?
  var selectedTap: TapReaction? { selection?.choice }

  func hold(_ pet: Pet, flags: NSEvent.ModifierFlags, taps: [TapReaction] = []) {
    cancel()
    command = CommandPress(down: flags.contains(.command))
    selection = TapSelection(taps, at: ProcessInfo.processInfo.systemUptime)
    // A remote client can deliver down/up in one run-loop pass. Keep both
    // transitions. Poll as well for nonactivating panels that lack key focus.
    modifierMonitor = NSEvent.addLocalMonitorForEvents(matching: .flagsChanged) {
      [weak self, weak pet] event in
      if let pet, event.keyCode == 54 || event.keyCode == 55 {
        self?.update(pet, event.modifierFlags, at: ProcessInfo.processInfo.systemUptime)
      }
      return event
    }
    var releasedAt: Double?
    let timer = Timer(timeInterval: 1.0 / 120, repeats: true) { [weak self, weak pet] timer in
      guard let self, let pet else {
        timer.invalidate()
        return
      }
      let now = ProcessInfo.processInfo.systemUptime
      // Give the queued mouseUp precedence. Clean up if capture was lost.
      guard NSEvent.pressedMouseButtons & 1 != 0 else {
        if let releasedAt, now - releasedAt > 0.3 {
          self.cancel()
          pet.drag = nil
          pet.image = pet.frames[pet.nap ? 7 : 0]
        } else if releasedAt == nil {
          releasedAt = now
        }
        return
      }
      releasedAt = nil
      self.update(pet, NSEvent.modifierFlags, at: now)
    }
    RunLoop.main.add(timer, forMode: .common)
    tracking = timer
  }

  func update(_ pet: Pet, _ flags: NSEvent.ModifierFlags, at now: Double) {
    if command.pressed(flags) {
      if selection != nil {
        selection?.advance(at: now)
      } else if var match = encounter {
        match.selection.advance()
        encounter = match
        hint.invite(match, guest: pet)
      } else if candidate != nil {
        candidate?.advance()
        hint.show(candidate, pet)
      }
    }
    if let (reaction, number) = selection?.takeHint(at: now) {
      hint.tap(reaction, pet: pet, number: number)
    }
  }

  func join(_ guest: Pet, at point: NSPoint) -> Bool {
    // Recheck the live geometry on mouse-up. A moved or closed host
    // must never accept a stale invitation.
    guard let shown = encounter,
      let match = Encounter.find(guest, at: point, keeping: shown),
      match.host === shown.host, match.source == shown.source
    else { return false }
    cancel()
    let host = match.host
    let stage = controller.playground
    let continuing = stage.contains(host)
    if !stage.contains(guest) {
      guest.panel.orderOut(nil)
      guest.panel.setFrameOrigin(guest.start)
      guest.image = guest.frames[0]
    }
    host.gesture.cancel(host)
    stage.play(
      match.duet.code, match.swapped ? [guest, host] : [host, guest], target: match.dock,
      joining: true,
      keepStage: continuing)
    if !stage.playing && guest.visible {
      guest.panel.orderFrontRegardless()
    }
    return true
  }
  func preview(_ pet: Pet, at point: NSPoint) {
    selection = nil
    encounter = Encounter.find(pet, at: point, keeping: encounter)
    if let match = encounter {
      candidate = nil
      hint.invite(match, guest: pet)
      return
    }
    var target = snap ? DockTarget.atPointer(pet, point) : nil
    if let previous = candidate, target?.sameEdge(previous) == true {
      target?.rim = previous.rim
    }
    candidate = target
    hint.show(candidate, pet)
  }
  func cancel() {
    if let modifierMonitor { NSEvent.removeMonitor(modifierMonitor) }
    modifierMonitor = nil
    tracking?.invalidate()
    tracking = nil
    selection = nil
    hint.hide()
    encounter = nil
    candidate = nil
  }
  // Validate before clamping the pet into the screen. Never substitute an
  // unpreviewed action (or window) just because the mouse was released.
  func finishDrop(_ pet: Pet, at point: NSPoint) -> DockTarget? {
    schedule()
    defer { cancel() }
    guard snap, let candidate, var live = DockTarget.atPointer(pet, point),
      live.sameEdge(candidate)
    else { return nil }
    live.rim = candidate.rim
    return live
  }
  func add(_ menu: NSMenu, _ team: [Pet]) -> NSMenu {
    let first = team[0]
    let screens = menu.group("屏幕边缘")
    let windows = menu.group("窗口边缘")
    for (parent, screen, inside) in [
      (screens, true, true), (windows.group("窗口内侧"), false, true),
      (windows.group("窗口外侧"), false, false),
    ] {
      for (i, section) in Rim.sections(inside: inside, duo: team.count == 2).enumerated() {
        if i > 0 { parent.addItem(.separator()) }
        for rim in section {
          parent.addItem(
            Item(rim.label) {
              let edge =
                screen
                ? DockTarget.screen(first, rims: [rim])
                : DockTarget.find(first, rims: [rim], pin: true, duo: team.count == 2)
              if let edge {
                controller.playground.play(rim.kind, team, target: edge)
              } else if screen {
                alert("无法放置动作", "当前屏幕的可用区域太小。")
              } else {
                alert("没有可用的窗口边缘", inside ? "请放大同屏窗口或移开遮挡。" : "请给窗口外侧留出空间，全屏时可选择窗口内侧。")
              }
            })
        }
      }
    }
    menu.addItem(.separator())
    let controls = menu.group("互动设置")
    Interaction.shared.addSettings(controls)
    controls.addItem(Item("拖到窗口或屏幕边缘吸附", snap) { prefs.set(self.snap, forKey: "snapDisabled") })
    let height = controls.group("互动位置")
    for (name, value): (String, CGFloat) in [("顶部", 1), ("中部", 0.5), ("底部", 0)] {
      height.addItem(
        Item(name, CourtHeight.saved == value) {
          CourtHeight.saved = value
          controller.playground.setCourtHeight(value)
        })
    }
    let settings = controls.group("随机编排 · " + Self.strategies[mode])
    settings.addItem(Item("随机演一场") { self.random(team, auto: false) })
    settings.addItem(.separator())
    for (i, label) in Self.strategies.enumerated() {
      settings.addItem(
        Item(label, i == mode) {
          prefs.set(i, forKey: "playStrategy")
          self.schedule()
        })
    }
    return controls
  }
}

func verifyRims() {
  let wide = CGRect(x: 0, y: 0, width: 5120, height: 1440)
  precondition(StageSizing.ratios.count == 37)
  precondition(StageSizing.percent(0) == 100 && StageSizing.percent(999) == 100)
  let anchor = CGRect(x: 2200, y: 40, width: 210, height: 228)
  for duo in [false, true] {
    for base in StageSizing.ratios.indices {
      var previous: CGFloat = 0
      for size in StageSizing.sizes {
        let box = StageSizing.free(base, pet: 228, duo: duo, size: size, anchor: anchor, work: wide)
        precondition(box.height > previous && box.width == box.height * 1.5)
        precondition(box.midX == anchor.midX && box.minY == anchor.minY && wide.contains(box))
        previous = box.height
      }
    }
  }
  precondition(StageSizing.height(25, pet: 228, duo: true, size: 100) == 307)
  precondition(StageSizing.height(101, pet: 228, duo: true, size: 100) == 581)
  for pet: CGFloat in [96, 172, 320, 1024] {
    for size in StageSizing.sizes {
      let b = Rim.sport(6).frame(wide, in: wide, height: pet, fraction: 0.5, size: size)!
      precondition(wide.contains(b) && b.midX == wide.midX && b.width <= 6 * b.height)
      let small = CGRect(x: -480, y: 80, width: 480, height: 280)
      let free = StageSizing.free(1, pet: pet, duo: true, size: size, anchor: anchor, work: small)
      precondition(small.contains(free) && free.width == free.height * 1.5)
      for rim in Rim.screen {
        let edge = rim.frame(small, in: small, height: pet, fraction: 1, size: size, duo: true)!
        precondition(small.contains(edge))
      }
    }
  }
  let work = CGRect(x: -1920, y: 0, width: 1920, height: 1080)
  let host = CGRect(x: -1500, y: 260, width: 960, height: 540)
  let display = HostWindow(id: 0, pid: 0, rect: work, work: work, display: 1)
  for inside in [true, false] {
    for duo in [true, false] {
      let sections = Rim.sections(inside: inside, duo: duo)
      let expected =
        Rim.choices(inside) + (inside ? Rim.stars : []) + (duo ? Rim.pushes(inside) : [])
      precondition(sections.flatMap { $0 }.map(\.kind).sorted() == expected.map(\.kind).sorted())
      for (i, prefix) in ["左侧", "右侧", "上沿", "下沿"].enumerated() {
        precondition(sections[i].allSatisfy { $0.label.hasPrefix(prefix + " · ") })
      }
    }
  }
  for rim in Rim.screen {
    let b = rim.frame(work, in: work, height: 172, fraction: 0.5)!
    var pt = CGPoint(x: b.midX, y: b.midY)
    switch rim.side {
    case .left: pt.x = work.minX
    case .right: pt.x = work.maxX
    case .bottom: pt.y = work.minY - 12
    case .top: pt.y = work.maxY + 12
    }
    let match = DockTarget.screenTarget(
      display, rims: Rim.screen, box: b, point: pt, dragging: true, pin: true)
    precondition(match?.rim.side == rim.side && match?.host.display == 1 && match?.pinned == true)
    var selected = match!
    let initial = selected
    var visited = Set<Int>()
    for _ in selected.options {
      precondition(selected.sameEdge(initial))
      visited.insert(selected.rim.kind)
      selected.advance()
    }
    precondition(selected.rim.kind == initial.rim.kind && visited.count == selected.options.count)
    precondition(visited.count >= 2)
  }
  for rim in Rim.all + Rim.pushes(true) + Rim.pushes(false) {
    precondition((rim.frame(work, in: work, height: 172, fraction: 0.5) != nil) == rim.inside)
    for f: CGFloat in [0, 0.5, 1] {
      let b = rim.frame(host, in: work, height: 172, fraction: f)!
      precondition(work.contains(b) && host.contains(b) == rim.inside)
      precondition(rim.distance(CGPoint(x: b.midX, y: b.midY), b, host) < 0.001)
    }
  }
  for k in Rim.sports {
    for rect in [host, work] {
      for f: CGFloat in [0, 0.33, 0.5, 1] {
        let b = Rim.sport(k).frame(rect, in: work, height: 172, fraction: f)!
        precondition(b.width == rect.width && rect.contains(b))
        let restored = CourtHeight.fraction(b.minY, frameHeight: b.height, in: rect)!
        precondition(abs(restored - f) < 0.00001)
      }
    }
  }
}
