import Cocoa

func verifyWalking() {
  let screen = CGRect(x: -1400, y: -300, width: 1400, height: 900)
  let box = CGRect(x: -900, y: -80, width: 160, height: 174)
  let near = box.offsetBy(dx: 175, dy: 0)
  let far = box.offsetBy(dx: 400, dy: 10)
  precondition(WalkSpace.step(600, from: box, past: [far, near]) == (15, 1))
  precondition(WalkSpace.step(-600, from: near, past: [box]) == (-15, 0))
  precondition(WalkSpace.step(200, from: near, past: [box]) == (200, nil))
  precondition(WalkSpace.step(200, from: box, past: [near.offsetBy(dx: 0, dy: 174)]) == (200, nil))
  for sprout in [true, false] {
    for facing in [-1, 1] {
      let reply = SeatedWave(at: 10, facing: facing, sprout: sprout)
      let poses = [0.1, 0.2, 0.4, 0.6, 0.8, 0.9, 1.1].compactMap { reply.pose(at: 10 + $0) }
      precondition(poses.map { $0.slot } == [0, 3, 4, 3, 4, 3, 2])
      precondition(poses[2].facing == (sprout ? facing : -facing))
      precondition(reply.pose(at: 11.3) == nil)
    }
  }
  precondition(WalkSpace.vacancy(box, in: screen, avoiding: [near]) == nil)
  let corner = CGRect(origin: screen.origin, size: box.size)
  let adjacent = corner.offsetBy(dx: 160, dy: 0)
  precondition(WalkSpace.vacancy(corner, in: screen, avoiding: [corner]) == adjacent.origin)
  precondition(
    WalkSpace.vacancy(corner, in: screen, avoiding: [corner, adjacent])
      == corner.offsetBy(dx: 0, dy: 174).origin)
  for (w, h) in [(340.0, 200.0), (170.0, 380.0)] {
    let tight = CGRect(x: box.midX - w / 2, y: box.midY - h / 2, width: w, height: h)
    precondition(WalkSpace.vacancy(box, in: tight, avoiding: [box]) == nil)
    let (first, second) = WalkSpace.split(box, box, in: tight)!
    let a = CGRect(origin: first, size: box.size)
    let b = CGRect(origin: second, size: box.size)
    precondition(tight.contains(a) && tight.contains(b) && a.intersection(b).isEmpty)
  }

  // Exercise both timer orders, a stationary sleeper, reduced motion and
  // two approaching actors. Check every tick, including the turn and retreat.
  for reverse in [false, true] {
    for reduced in [false, true] {
      for walking in [false, true] {
        var boxes = [box, far]
        var walks = [Stroll(facing: 1), Stroll(facing: -1)]
        var waves = [0, 0]
        var closest = CGFloat.infinity
        for _ in 0..<110 {
          for i in (reverse ? [1, 0] : [0, 1]) where i == 0 || walking {
            let step = walks[i].advance(
              boxes[i], in: screen, past: [boxes[1 - i]], reduced: reduced)
            if case .wave(let t, let partner) = step.drawing {
              precondition(partner == (t == 0 ? 0 : nil))
              if partner != nil { waves[i] += 1 }
            }
            boxes[i].origin.x += step.dx
            let gap = boxes[1].minX - boxes[0].maxX
            precondition(gap >= -0.00001 && screen.contains(boxes[i]))
            closest = min(closest, gap)
          }
        }
        precondition(closest < 0.00001 && walks[0].phase == .finished)
        precondition(waves == [reduced ? 0 : 1, walking && !reduced ? 1 : 0])
        if !walking { precondition(boxes[1] == far) }
        if !reduced { precondition(boxes[1].minX - boxes[0].maxX > 80) }
      }
    }
  }

  // Boxed in at a screen edge or between two neighbours. No endless loop.
  for pinned in [corner, adjacent] {
    let peers = [corner, pinned.offsetBy(dx: pinned.width, dy: 0)].filter { $0 != pinned }
    var walk = Stroll(facing: 1)
    var waves = 0
    for _ in 0..<110 {
      let step = walk.advance(pinned, in: screen, past: peers, reduced: false)
      precondition(step.dx == 0)
      if case .wave(0, _) = step.drawing { waves += 1 }
    }
    precondition(waves == 1 && walk.phase == .finished)
  }
}
