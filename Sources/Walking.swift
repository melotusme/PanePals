import Cocoa

enum WalkSpace {
  // Clip the whole step to the closest panel ahead. Testing the destination
  // alone could skip a narrow neighbour during a long or delayed step.
  static func step(_ dx: CGFloat, from box: CGRect, past peers: [CGRect])
    -> (dx: CGFloat, blocker: Int?)
  {
    var allowed = dx
    var blocker: Int?
    for (index, peer) in peers.enumerated() where peer.minY < box.maxY && peer.maxY > box.minY {
      let previous = allowed
      if dx > 0 && peer.midX >= box.midX {
        allowed = min(allowed, max(0, peer.minX - box.maxX))
      } else if dx < 0 && peer.midX <= box.midX {
        allowed = max(allowed, min(0, peer.maxX - box.minX))
      }
      if allowed != previous { blocker = index }
    }
    return (allowed, blocker)
  }

  // A saved location may predate collision checks. Keep every clear spot,
  // then try the nearest free origin along the other panels' edges.
  static func vacancy(_ box: CGRect, in work: CGRect, avoiding peers: [CGRect]) -> CGPoint? {
    func occupied(_ rect: CGRect) -> Bool {
      peers.contains { !rect.intersection($0).isEmpty }
    }
    guard occupied(box) else { return nil }
    let xs = [box.minX] + peers.flatMap { [floor($0.minX - box.width), ceil($0.maxX)] }
    let ys = [box.minY] + peers.flatMap { [floor($0.minY - box.height), ceil($0.maxY)] }
    var best: CGPoint?
    var distance = CGFloat.infinity
    for y in ys {
      for x in xs {
        let d = hypot(x - box.minX, y - box.minY)
        guard d < distance else { continue }
        let candidate = CGRect(origin: CGPoint(x: x, y: y), size: box.size)
        if work.contains(candidate) && !occupied(candidate) {
          best = candidate.origin
          distance = d
        }
      }
    }
    return best
  }

  // On a narrow display the first pet can block both sides of the screen
  // even though the pair fits. Only then move both, preserving their order.
  static func split(_ a: CGRect, _ b: CGRect, in work: CGRect) -> (CGPoint, CGPoint)? {
    guard !a.intersection(b).isEmpty else { return nil }
    var first = a.origin, second = b.origin
    if ceil(a.width) + ceil(b.width) <= work.width {
      let left = a.midX <= b.midX
      first.x = left ? work.minX : floor(work.maxX - a.width)
      second.x = left ? ceil(first.x + a.width) : floor(first.x - b.width)
    } else if ceil(a.height) + ceil(b.height) <= work.height {
      let below = a.midY <= b.midY
      first.y = below ? work.minY : floor(work.maxY - a.height)
      second.y = below ? ceil(first.y + a.height) : floor(first.y - b.height)
    } else {
      return nil
    }
    return (first, second)
  }
}

// A stroll can yield only once. A second obstacle (including a screen
// edge) on the way back ends the walk instead of bouncing between pets.
struct Stroll {
  enum Phase { case walking, waving, returning, finished }
  private(set) var phase = Phase.walking
  private(set) var facing: Int
  private var tick = 0
  init(facing: Int) { self.facing = facing }

  enum Drawing {
    case stride(DailyMotion.Pose), wave(Double, partner: Int? = nil), rest
  }

  mutating func advance(_ box: CGRect, in work: CGRect, past peers: [CGRect], reduced: Bool)
    -> (dx: CGFloat, drawing: Drawing)
  {
    if phase == .finished { return (0, .rest) }
    if phase == .waving {
      let t = Double(tick) * 0.04
      if t < TapReaction.duration {
        tick += 1
        return (0, .wave(t))
      }
      facing = -facing
      phase = .returning
      tick = 0
    }
    let steps = phase == .walking ? 18 : 6
    let t = Double(tick) * 0.04
    let pose = DailyMotion.walk.pose(at: t, reduced: reduced, steps: steps)
    let last = DailyMotion.walk.pose(at: t - 0.04, reduced: reduced, steps: steps)
    let distance = box.height * (pose.distance - last.distance)
    let left = max(0, box.minX - work.minX)
    let right = max(0, work.maxX - box.maxX)
    if phase == .walking && (facing > 0 ? right : left) < distance { facing = -facing }
    let dx = min(right, max(-left, CGFloat(facing) * distance))
    let (allowed, blocker) = WalkSpace.step(dx, from: box, past: peers)
    if let blocker, phase == .walking && !reduced {
      phase = .waving
      tick = 1
      return (allowed, .wave(0, partner: blocker))
    }
    tick += 1
    if allowed != dx || abs(dx) < distance || t >= DailyMotion.walkDuration(steps: steps) {
      phase = .finished
      return (allowed, .rest)
    }
    return (allowed, .stride(pose))
  }
}

// Reply with the seated drawings. Only the raised hand changes sides.
struct SeatedWave {
  let start: Double
  let mirror: Bool

  init(at now: Double, facing: Int, sprout: Bool) {
    start = now
    mirror = facing != (sprout ? 1 : -1)
  }

  func pose(at now: Double) -> (slot: Int, facing: Int)? {
    let t = now - start
    if t < 0.16 { return (0, 1) }
    if t >= 1.28 { return nil }
    if t >= 1.0 { return (2, 1) }
    let slot = (0.32..<0.52).contains(t) || (0.68..<0.84).contains(t) ? 4 : 3
    return (slot, mirror ? -1 : 1)
  }
}

extension Pet {
  var walkingPeers: [Pet] {
    controller.pets.filter { $0 !== self && $0.visible && !controller.playground.contains($0) }
  }

  var walkingFrame: CGRect {
    let box = panel.frame
    if drag != nil { return CGRect(origin: start, size: box.size) }
    return gesture.footprint(box).union(idleFrame)
  }

  var neighbours: [CGRect] { walkingPeers.map(\.walkingFrame) }

  func waveBack(facing: Int, at now: Double) {
    // A seated blink or smile can yield immediately to a greeting.
    guard !nap, drag == nil, !gesture.active, !touch.active, dailyMotion == nil,
      seatedWave == nil, image === frames[0] || image === frames[1] || image === frames[2],
      queue.isEmpty || (queue.count == 1 && (1...2).contains(queue[0].0))
    else { return }
    seatedWave = SeatedWave(at: now, facing: facing, sprout: packs[index].id == "sprout")
    queue = []
    next = 0
    surprise = max(surprise, now + 4)
    greetAfter = max(greetAfter, now + 2)
  }

  func makeRoom(avoiding peers: [CGRect]) {
    if let point = WalkSpace.vacancy(panel.frame, in: boundsOnScreen, avoiding: peers) {
      panel.setFrameOrigin(point)
      save()
    }
  }
}

extension Controller {
  func separatePets(showing newPet: Pet? = nil) {
    var visible = pets.filter { $0.visible && $0 !== newPet }
    if let newPet, newPet.visible { visible.append(newPet) }
    var placed = [CGRect]()
    for pet in visible {
      pet.makeRoom(avoiding: placed)
      placed.append(pet.panel.frame)
    }
    guard visible.count == 2, visible[0].boundsOnScreen == visible[1].boundsOnScreen,
      let (first, second) = WalkSpace.split(placed[0], placed[1], in: visible[0].boundsOnScreen)
    else { return }
    visible[0].panel.setFrameOrigin(first)
    visible[1].panel.setFrameOrigin(second)
    for pet in visible { pet.save() }
  }
}
