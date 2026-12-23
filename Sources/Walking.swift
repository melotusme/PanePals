import Cocoa

enum WalkSpace {
  // Clip the whole step to the closest panel ahead. Testing the destination
  // alone could skip a narrow neighbour during a long or delayed step.
  static func travel(_ dx: CGFloat, from box: CGRect, past peers: [CGRect]) -> CGFloat {
    var allowed = dx
    for peer in peers where peer.minY < box.maxY && peer.maxY > box.minY {
      if dx > 0 && peer.midX >= box.midX {
        allowed = min(allowed, max(0, peer.minX - box.maxX))
      } else if dx < 0 && peer.midX <= box.midX {
        allowed = max(allowed, min(0, peer.maxX - box.minX))
      }
    }
    return allowed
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
    case stride(DailyMotion.Pose), wave(Double), rest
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
    let allowed = WalkSpace.travel(dx, from: box, past: peers)
    if allowed != dx && phase == .walking && !reduced {
      phase = .waving
      tick = 1
      return (allowed, .wave(0))
    }
    tick += 1
    if allowed != dx || abs(dx) < distance || t >= DailyMotion.walkDuration(steps: steps) {
      phase = .finished
      return (allowed, .rest)
    }
    return (allowed, .stride(pose))
  }
}

extension Pet {
  var neighbours: [CGRect] {
    controller.pets.compactMap { other in
      guard other !== self, other.visible, !controller.playground.contains(other) else { return nil }
      let box = other.panel.frame
      if other.drag != nil { return CGRect(origin: other.start, size: box.size) }
      return other.gesture.footprint(box)
    }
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
