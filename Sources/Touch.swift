import Cocoa

// Coordinates are in the neutral 384 x 416 drawing, measured from the top.
// Keep the hit map stable when a reaction hides the eyes or raises a hand.
enum TouchAction: String, CaseIterable {
  case head, hand, eyes, nose, cheek, chest, belly, foot, flowers, orbit, drawing

  var label: String {
    switch self {
    case .head: return "摸摸头"
    case .hand: return "握握手"
    case .eyes: return "蒙眼躲猫猫"
    case .nose: return "鼻尖停蝴蝶"
    case .cheek: return "戳戳脸颊"
    case .chest: return "给你比心"
    case .belly: return "挠痒痒"
    case .foot: return "踢踢小脚"
    case .flowers: return "来回摸头 · 戴花冠"
    case .orbit: return "画个圈 · 抱住星星"
    case .drawing: return "先后握两只手 · 画给你看"
    }
  }

  var duration: Double { Double(holds.reduce(0, +)) / 25 }

  static func hit(_ point: CGPoint, sprout: Bool) -> TouchAction {
    let x = abs(point.x - 192)
    let y = point.y
    if sprout {
      if y < 178 { return .head }
      if y > 316 { return .foot }
      if y > 246 && x > 86 { return .hand }
      if y < 220 && x < 85 { return .eyes }
      if y < 254 { return x < 33 ? .nose : .cheek }
      return y < 286 ? .chest : .belly
    }
    if y < 131 { return .head }
    if y < 169 && x < 69 { return .eyes }
    if y < 232 { return x < 25 && y <= 207 ? .nose : .cheek }
    if y >= 355 { return .foot }
    if x > 36 && (y > 295 || x > 78) { return .hand }
    return y < 288 ? .chest : .belly
  }
}

struct Contact: Equatable {
  let action: TouchAction
  let left: Bool
  init(_ action: TouchAction, _ point: CGPoint) {
    self.action = action
    left = (action == .hand || action == .foot || action == .cheek) && point.x < 192
  }
}

// A few samples of dwell reject grazing other regions on the way to the hand.
// Stroke and orbit detection run independently of dwell, including the spaces
// just outside the silhouette. Only an opaque contact can start a simple touch.
struct TouchInput {
  private var pending, last: Contact?
  private var since = 0.0
  private var hand: (left: Bool, time: Double)?
  private var stroke: (x: CGFloat, direction: Int, time: Double)?
  private var angle: CGFloat?
  private var total: CGFloat = 0
  private var started = 0.0
  private var restingUntil = 0.0

  mutating func sample(_ point: CGPoint, hit: TouchAction?, at now: Double) -> Contact? {
    let current = hit.map { Contact($0, point) }
    if now < restingUntil {
      last = current
      pending = current
      return nil
    }
    if current != pending {
      pending = current
      since = now
    }
    if circle(point, at: now) { return reward(.orbit, point, now) }
    if hit == .head {
      if rub(point.x, at: now) { return reward(.flowers, point, now) }
    } else {
      stroke = nil
    }
    guard now - since >= 0.075, current != last else { return nil }
    last = current
    if let current, current.action == .hand {
      if let hand, hand.left != current.left && now - hand.time <= 2.2 {
        return reward(.drawing, point, now)
      }
      hand = (current.left, now)
    }
    return current
  }

  private mutating func reward(_ action: TouchAction, _ point: CGPoint, _ now: Double) -> Contact {
    self = TouchInput()
    restingUntil = now + action.duration
    return Contact(action, point)
  }

  private mutating func rub(_ x: CGFloat, at now: Double) -> Bool {
    guard let s = stroke, now - s.time < 1.6 else {
      stroke = (x, 0, now)
      return false
    }
    let dx = x - s.x
    if s.direction != 0 && dx * CGFloat(s.direction) < -55 { return true }
    if abs(dx) >= 55 || dx * CGFloat(s.direction) > 0 {
      stroke = (x, dx > 0 ? 1 : -1, now)
    }
    return false
  }

  private mutating func circle(_ p: CGPoint, at now: Double) -> Bool {
    let x = p.x - 192
    let y = p.y - 200
    guard hypot(x, y) > 39 else {
      angle = nil
      return false
    }
    let a = atan2(y, x)
    defer { angle = a }
    guard let angle, now - started < 2.5 else {
      total = 0
      started = now
      return false
    }
    let step = atan2(sin(a - angle), cos(a - angle))
    if abs(step) > 1.7 {
      total = 0
      started = now
    } else {
      total += step
    }
    return abs(total) >= 1.82 * .pi
  }
}

final class TouchInteraction {
  private var input = TouchInput()
  private var playing: (contact: Contact, start: Double)?
  private var mask: CGContext?
  private var engaged = false
  private var raisedHand: CGPoint?
  var active: Bool { playing != nil || engaged }

  func reset() {
    input = TouchInput()
    engaged = false
    raisedHand = nil
    playing = nil
  }

  func opaque(_ p: CGPoint, in image: NSImage) -> Bool {
    if mask == nil {
      guard let cg = image.cgImage(forProposedRect: nil, context: nil, hints: nil),
        let alpha = CGContext(
          data: nil, width: 96, height: 104, bitsPerComponent: 8,
          bytesPerRow: 384, space: CGColorSpaceCreateDeviceRGB(),
          bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
      else { return false }
      alpha.draw(cg, in: CGRect(x: 0, y: 0, width: 96, height: 104))
      mask = alpha
    }
    guard let data = mask?.data, (0..<384).contains(p.x), (0..<416).contains(p.y) else {
      return false
    }
    return data.load(fromByteOffset: Int(p.y / 4) * 384 + Int(p.x / 4) * 4 + 3, as: UInt8.self)
      >= 48
  }

  static func target(_ pets: [Pet], at point: CGPoint) -> Pet? {
    // Window Server overlays can occupy the entire display. Resolve only
    // our own visible panels, using their order when two drawings overlap.
    let candidates = pets.filter {
      $0.visible && !$0.nap && !$0.panel.ignoresMouseEvents && $0.panel.isVisible
        && $0.panel.isOnActiveSpace && $0.panel.frame.contains(point)
        && !controller.playground.contains($0)
    }
    if candidates.count <= 1 { return candidates.first }
    let windows = NSApp.orderedWindows
    return candidates.filter { pet in
      pet.touch.opaque(local(point, in: pet.panel.frame), in: pet.frames[0])
    }.min {
      (windows.firstIndex(of: $0.panel) ?? Int.max) < (windows.firstIndex(of: $1.panel) ?? Int.max)
    }
  }

  private static func local(_ point: CGPoint, in box: CGRect) -> CGPoint {
    CGPoint(x: (point.x - box.minX) * 384 / box.width, y: (box.maxY - point.y) * 416 / box.height)
  }

  func tick(_ pet: Pet, _ now: Double, pointer: CGPoint?) -> Bool {
    let pack = packs[pet.index]
    if let point = pointer {
      let p = Self.local(point, in: pet.panel.frame)
      // A greeting can already be underway when Option goes down. Let the
      // user take the outstretched hand, even beyond the seated silhouette.
      let sprout = pack.id == "sprout"
      if !engaged && (pet.image === pet.frames[3] || pet.image === pet.frames[4]) {
        let palm = sprout ? CGPoint(x: 328, y: 196) : CGPoint(x: 86, y: 196)
        if hypot(p.x - palm.x, p.y - palm.y) < 48 { raisedHand = p }
      }
      if let start = raisedHand, hypot(p.x - start.x, p.y - start.y) > 30 { raisedHand = nil }
      let hit =
        raisedHand != nil
        ? .hand
        : (opaque(p, in: pet.frames[0]) ? TouchAction.hit(p, sprout: sprout) : nil)
      engaged = true
      if let contact = input.sample(p, hit: hit, at: now) {
        playing = (contact, now)
        pet.dailyMotion = nil
        pet.queue = []
        pet.showPoseSize(.touch)
        pet.mouseNear = true
        pet.greetAfter = now + 3
        pet.surprise = max(pet.surprise, now + 5)
      }
    } else if engaged {
      input = TouchInput()
      engaged = false
      raisedHand = nil
    }

    guard let playing else { return engaged }
    let elapsed = now - playing.start
    if elapsed >= playing.contact.action.duration {
      self.playing = nil
      pet.restorePoseSize()
      pet.image = pet.frames[0]
      pet.next = now + 0.25
    } else {
      pet.image = playing.contact.image(
        pack, elapsed: elapsed,
        reduced: NSWorkspace.shared.accessibilityDisplayShouldReduceMotion)
    }
    return true
  }
}
