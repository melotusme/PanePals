import Cocoa

extension Pet {
  func strideFrame(_ step: Int, _ facing: Int) {
    image = DailyMotion.Pose(slot: 9 + step % 6).image(frames, facing: facing)
  }
}

enum PetMode: CaseIterable {
  case normal, shift, control, option, command
  init(_ flags: NSEvent.ModifierFlags) {
    if flags.contains(.control) {
      self = .control
    } else if flags.contains(.option) {
      self = .option
    } else if flags.contains(.command) {
      self = .command
    } else if flags.contains(.shift) {
      self = .shift
    } else {
      self = .normal
    }
  }
  var guide: String {
    switch self {
    case .normal: return "普通　向点击侧走，随机回应 · 跳跃 · 跟手移动"
    case .shift: return "⇧ Shift　大步走 · 高跳 · 锁定横向或纵向"
    case .control: return "⌃ Control　挥手 · 画画 · 左右拖动切换姿势"
    case .option: return "⌥ Option　显隐会话 · 展开会话 · 精细移动"
    case .command: return "⌘ Command　一起走 · 一起跳 · 一起移动"
    }
  }
}

final class PetGesture {
  private var mode = PetMode.normal
  private var members = [Int]()
  private var last = NSPoint.zero
  private var horizontal: Bool?
  private var distance: CGFloat = 0
  private var pending: DispatchWorkItem?
  private var motion: Motion?
  var jumping: Bool { motion?.steps == 0 }
  var active: Bool { motion != nil || pending != nil }
  private struct Motion {
    let start: NSPoint
    let time: Double
    let duration: Double
    let dx, height: CGFloat
    let steps: Int
    let reaction: TapReaction?
  }

  static func addGuide(_ menu: NSMenu) {
    let guide = menu.group("鼠标操作")
    guide.addItem(withTitle: "单击 · 双击 · 拖动", action: nil, keyEquivalent: "")
    guide.addItem(withTitle: "拖到搭档身上 · 松手一起玩", action: nil, keyEquivalent: "")
    guide.addItem(.separator())
    for mode in PetMode.allCases {
      guide.addItem(withTitle: mode.guide, action: nil, keyEquivalent: "")
    }
  }

  func cancel(_ pet: Pet) {
    pending?.cancel()
    pending = nil
    if let motion, motion.height > 0 { pet.panel.setFrameOrigin(motion.start) }
    motion = nil
  }

  func begin(_ pet: Pet, _ event: NSEvent) {
    controller.director.schedule()
    controller.director.cancel()
    controller.sessions.attach(pet.index)
    mode = PetMode(event.modifierFlags)
    let point = NSEvent.mouseLocation
    last = point
    horizontal = nil
    distance = 0
    let team =
      mode == .command ? controller.pets.filter { $0.visible && $0.panel.isVisible } : [pet]
    members = team.map(\.index)
    for actor in team {
      if event.clickCount == 2, let first = actor.gesture.motion, first.steps > 0 {
        actor.panel.setFrameOrigin(first.start)
      }
      actor.gesture.cancel(actor)
      actor.drag = point
      actor.start = actor.panel.frame.origin
      actor.dailyMotion = nil
      actor.moved = false
      actor.greetAfter = ProcessInfo.processInfo.systemUptime + 2
      if !actor.nap { actor.image = actor.frames[1] }
    }
  }

  private var team: [Pet] { controller.pets.filter { members.contains($0.index) } }

  static func offset(_ delta: CGPoint, mode: PetMode, horizontal: Bool) -> CGPoint {
    switch mode {
    case .shift: return horizontal ? CGPoint(x: delta.x, y: 0) : CGPoint(x: 0, y: delta.y)
    case .option: return CGPoint(x: delta.x / 4, y: delta.y / 4)
    case .control: return .zero
    default: return delta
    }
  }

  func move(_ pet: Pet) {
    guard let origin = pet.drag else { return }
    let point = NSEvent.mouseLocation
    let delta = CGPoint(x: point.x - origin.x, y: point.y - origin.y)
    guard pet.moved || hypot(delta.x, delta.y) > 3 else { return }
    if horizontal == nil { horizontal = abs(delta.x) >= abs(delta.y) }
    let shift = Self.offset(delta, mode: mode, horizontal: horizontal!)
    let step = Self.offset(
      CGPoint(x: point.x - last.x, y: point.y - last.y), mode: mode, horizontal: horizontal!)
    last = point
    distance += hypot(step.x, step.y)
    for actor in team {
      actor.moved = true
      actor.nap = false
      actor.queue = []
      if mode == .control {
        let poses = [0, 3, 4, 5, 8, 15, 16, 17, 18, 19, 20, 21, 22, 23]
        let i = Int(delta.x / 16) % poses.count
        actor.image = actor.frames[poses[(i + poses.count) % poses.count]]
        continue
      }
      actor.panel.setFrameOrigin(CGPoint(x: actor.start.x + shift.x, y: actor.start.y + shift.y))
      if abs(step.y) > abs(step.x) * 1.2 {
        actor.image = actor.frames[step.y > 0 ? 17 : 16]
      } else if step.x != 0 {
        actor.strideFrame(
          Int(distance / max(5, actor.panel.frame.height * 0.073)), step.x < 0 ? -1 : 1)
      }
    }
    controller.sessions.follow()
    if mode == .normal { controller.director.preview(pet, at: point) }
  }

  func end(_ pet: Pet, _ event: NSEvent) {
    guard pet.drag != nil else { return }
    let actors = team
    for actor in actors { actor.drag = nil }
    if pet.moved {
      if mode == .normal, controller.director.join(pet, at: NSEvent.mouseLocation) { return }
      for actor in actors {
        if mode != .control {
          let f = actor.panel.frame
          let b = actor.boundsOnScreen
          actor.panel.setFrameOrigin(
            CGPoint(
              x: max(b.minX, min(b.maxX - f.width, f.minX)),
              y: max(b.minY, min(b.maxY - f.height, f.minY))))
          actor.save()
          actor.queue = [(15, 0.10), (2, 0.18)]
          actor.next = 0
        } else {
          actor.next = ProcessInfo.processInfo.systemUptime + 1.25
        }
      }
      if mode == .normal { controller.director.dropped(pet, at: NSEvent.mouseLocation) }
      return
    }
    let double = event.clickCount > 1
    let point = NSEvent.mouseLocation
    let box = pet.panel.frame
    let dx = (point.x - box.midX) / box.width
    let dy = (point.y - box.midY) / box.height
    let facing: CGFloat = dx < 0 ? -1 : 1
    if mode == .option {
      pet.image = pet.frames[0]
      if double {
        controller.sessions.show(pet.index, force: true)
      } else {
        let item = DispatchWorkItem { [weak pet] in
          guard let pet else { return }
          self.pending = nil
          controller.sessions.toggleBubble(pet.index)
        }
        pending = item
        DispatchQueue.main.asyncAfter(deadline: .now() + NSEvent.doubleClickInterval, execute: item)
      }
      return
    }
    for actor in actors {
      if mode == .control {
        actor.performAction(double ? 6 : 0)
        continue
      }
      if actor.nap && !double {
        actor.performAction(5)
        continue
      }
      let extra =
        mode == .normal && !double && Bool.random()
        && !NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
      let reaction = extra ? TapReaction.pick(dx, dy, variant: Int.random(in: 0...1)) : nil
      actor.gesture.launch(
        actor, jump: double, large: mode == .shift, facing: facing, reaction: reaction)
    }
  }

  private func launch(_ pet: Pet, jump: Bool, large: Bool, facing: CGFloat, reaction: TapReaction?)
  {
    let f = pet.panel.frame
    let b = pet.boundsOnScreen
    let reduced = NSWorkspace.shared.accessibilityDisplayShouldReduceMotion
    let stride = f.height * (large ? 0.92 : 0.32) * (reduced ? 0.25 : 1)
    let dx = min(b.maxX - f.maxX, max(b.minX - f.minX, stride * facing))
    // The drawings include the first tenth of a panel height of lift.
    // Only the extra height needs free screen space above the pet.
    let rise = min(max(0, b.maxY - f.maxY), f.height * (large ? 0.52 : 0.20)) * (reduced ? 0 : 1)
    pet.nap = false
    pet.queue = []
    pet.next = 0
    motion = Motion(
      start: f.origin, time: ProcessInfo.processInfo.systemUptime,
      duration: jump ? DailyMotion.jump.duration : (large ? 0.86 : 0.56),
      dx: jump ? 0 : dx, height: jump ? rise : 0, steps: jump ? 0 : (large ? 12 : 6),
      reaction: reaction)
    pet.direction = facing < 0 ? -1 : 1
  }

  static func arc(_ progress: CGFloat) -> CGFloat {
    JumpPoses.flight(progress)
  }

  func animate(_ pet: Pet, _ now: Double) -> Bool {
    guard let m = motion else { return false }
    // Leave a brief anticipation pose so a second click can supersede the first step.
    let delay = m.steps == 0 ? 0.0 : 0.1
    guard now >= m.time + delay else { return true }
    let t = CGFloat(min(1, max(0, (now - m.time - delay) / m.duration)))
    if m.steps == 0 {
      pet.panel.setFrameOrigin(CGPoint(x: m.start.x, y: m.start.y + m.height * Self.arc(t)))
      let pose = DailyMotion.jump.pose(
        at: t * m.duration, reduced: NSWorkspace.shared.accessibilityDisplayShouldReduceMotion)
      pet.image = pose.image(pet.frames, jump: packs[pet.index].jump)
    } else {
      pet.panel.setFrameOrigin(CGPoint(x: m.start.x + m.dx * t * t * (3 - 2 * t), y: m.start.y))
      pet.strideFrame(min(m.steps - 1, Int(t * CGFloat(m.steps))), pet.direction)
    }
    if t >= 1 {
      if let reaction = m.reaction {
        let elapsed = now - m.time - delay - m.duration
        if elapsed < TapReaction.duration {
          pet.image = reaction.image(packs[pet.index], elapsed)
          return true
        }
      }
      motion = nil
      pet.save()
      pet.queue = [(m.steps == 0 ? 8 : (m.reaction == nil ? 2 : 0), m.steps == 0 ? 0.72 : 0.18)]
      pet.next = 0
    }
    return true
  }
}
