import Cocoa

// IDs match the stage renderer. Window geometry is kept in memory only.
enum Rim: Int, CaseIterable {
  case left = 10
  case right, dig, nap, hanging
  var vertical: Bool { self == .left || self == .right }
  var label: String {
    ["左侧探头", "右侧探头", "上沿挖宝", "上沿睡觉", "下沿荡秋千"][rawValue - Rim.left.rawValue]
  }
  func frame(_ r: CGRect, in work: CGRect, height: CGFloat, fraction: CGFloat) -> CGRect? {
    let free: CGFloat
    switch self {
    case .left: free = r.minX - work.minX
    case .right: free = work.maxX - r.maxX
    case .dig, .nap: free = work.maxY - r.maxY
    case .hanging: free = r.minY - work.minY
    }
    // Side scenes use only the outer half of the canvas.
    let ratio: CGFloat = vertical ? 0.75 : 1.5
    let h =
      vertical
      ? min(height * 1.55, free / ratio, r.height, work.height)
      : min(height * 1.55, free, r.width / ratio, work.width / ratio)
    guard h >= 96 else { return nil }
    let w = h * ratio
    let x: CGFloat
    let y: CGFloat
    if vertical {
      let lo = max(work.minY, r.minY)
      let hi = min(work.maxY, r.maxY) - h
      guard hi >= lo else { return nil }
      x = self == .left ? r.minX - w : r.maxX
      y = min(hi, max(lo, r.minY + r.height * fraction - h / 2))
    } else {
      let lo = max(work.minX, r.minX)
      let hi = min(work.maxX, r.maxX) - w
      guard hi >= lo else { return nil }
      x = min(hi, max(lo, r.minX + r.width * fraction - w / 2))
      y = self == .hanging ? r.minY - h : r.maxY
    }
    return CGRect(x: x, y: y, width: w, height: h)
  }
}

struct HostWindow {
  let id: CGWindowID
  let pid: pid_t
  let rect, work: CGRect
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
  let host: HostWindow
  let rim: Rim
  let fraction: CGFloat
  let pinned: Bool
  func frame(_ window: HostWindow, _ pet: Pet) -> CGRect? {
    rim.frame(window.rect, in: window.work, height: pet.panel.frame.height, fraction: fraction)
  }
  static func find(_ pet: Pet, rims: [Rim], drop: NSPoint? = nil, pin: Bool = false) -> DockTarget?
  {
    let box = pet.panel.frame
    let threshold = max(18, min(56, box.height * 0.16))
    var best: DockTarget?
    var distance = CGFloat.infinity
    var covered = [CGRect]()
    for window in HostWindow.visible() {
      let r = window.rect
      defer { covered.append(r) }
      guard window.work.intersects(box) else { continue }
      for rim in rims {
        let at = drop ?? NSPoint(x: r.midX, y: r.midY)
        let fraction = rim.vertical ? (at.y - r.minY) / r.height : (at.x - r.minX) / r.width
        guard (0...1).contains(fraction) else { continue }
        let target = DockTarget(host: window, rim: rim, fraction: fraction, pinned: pin)
        guard let frame = target.frame(window, pet) else { continue }
        var contact = at
        let delta: CGFloat
        switch rim {
        case .left:
          contact.x = r.minX
          delta = min(abs(at.x - r.minX), abs(box.maxX - r.minX))
        case .right:
          contact.x = r.maxX
          delta = min(abs(at.x - r.maxX), abs(box.minX - r.maxX))
        case .dig, .nap:
          contact.y = r.maxY
          delta = min(abs(at.y - r.maxY), abs(box.minY - r.maxY))
        case .hanging:
          contact.y = r.minY
          delta = min(abs(at.y - r.minY), abs(box.maxY - r.minY))
        }
        guard
          !covered.contains(where: {
            $0.contains(contact) || $0.contains(CGPoint(x: frame.midX, y: frame.midY))
          })
        else { continue }
        if drop == nil { return target }
        if delta <= threshold && delta < distance {
          distance = delta
          best = target
        }
      }
    }
    return best
  }
}

struct Deck {
  var remaining = [Int]()
  var last: Int?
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
    guard mode > 0, now >= next else { return }
    schedule()
    let visible = controller.pets.filter { $0.visible }
    guard !visible.isEmpty,
      visible.allSatisfy({ !$0.nap && $0.drag == nil && $0.walk == 0 && $0.queue.count <= 2 }),
      !controller.alerts.showing
    else { return }
    let actors = Array(visible.shuffled().prefix(2))
    if mode == 1 {
      actors.first?.performAction([0, 1, 2, 6, 8].randomElement()!)
      return
    }
    random(actors, auto: true)
  }
  func random(_ team: [Pet], auto: Bool) {
    guard let pet = team.first else { return }
    if mode == 4 || Int.random(in: 0..<3) == 0 {
      let first = Rim(rawValue: edges.draw(Rim.left.rawValue..<(Rim.hanging.rawValue + 1)))!
      if let anchor = DockTarget.find(
        pet, rims: [first] + Rim.allCases.filter { $0 != first }.shuffled())
      {
        controller.playground.play(anchor.rim.rawValue, team, target: anchor, automated: auto)
        return
      }
    }
    controller.playground.play(scenes.draw(0..<Rim.left.rawValue), team, automated: auto)
  }
  func dropped(_ pet: Pet, at point: NSPoint) {
    schedule()
    if snap,
      let target = DockTarget.find(pet, rims: Rim.allCases.shuffled(), drop: point, pin: true)
    {
      controller.playground.play(target.rim.rawValue, [pet], target: target)
    }
  }
  func add(_ menu: NSMenu, _ team: [Pet]) {
    guard let first = team.first else { return }
    let settings = NSMenu()
    settings.addItem(Item("随机演一场") { self.random(team, auto: false) })
    for (i, label) in Self.strategies.enumerated() {
      settings.addItem(
        Item(label, i == mode) {
          prefs.set(i, forKey: "playStrategy")
          self.schedule()
        })
    }
    let windows = NSMenu()
    windows.addItem(Item("拖到窗口边缘吸附", snap) { prefs.set(self.snap, forKey: "snapDisabled") })
    windows.addItem(.separator())
    for rim in Rim.allCases {
      windows.addItem(
        Item(rim.label) {
          if let target = DockTarget.find(first, rims: [rim], pin: true) {
            controller.playground.play(rim.rawValue, team, target: target)
          } else {
            alert("窗口边缘空间不足", "请把同一屏幕的窗口移离屏幕边缘，留出至少 96 点高度。")
          }
        })
    }
    for (label, sub) in [("窗口互动", windows), ("随机编排 · " + Self.strategies[mode], settings)] {
      let entry = NSMenuItem(title: label, action: nil, keyEquivalent: "")
      entry.submenu = sub
      menu.addItem(entry)
    }
  }
}
