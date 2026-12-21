import Cocoa

// The live pet and the review window sample the same path in units of pet height.
// Walking moves the panel horizontally. A jump stays entirely inside its canvas.
enum DailyMotion: Int {
  case walk = 4
  case jump = 7

  struct Pose {
    let slot: Int
    var distance: CGFloat = 0
    var lift: CGFloat = 0
    var scale: CGFloat = 1

    func image(_ frames: [NSImage], facing: Int = 1) -> NSImage {
      let frame = frames[slot]
      if facing >= 0 && lift == 0 && scale == 1 { return frame }
      return NSImage(size: frame.size, flipped: false) { rect in
        NSGraphicsContext.saveGraphicsState()
        defer { NSGraphicsContext.restoreGraphicsState() }
        if facing < 0 {
          let flip = NSAffineTransform()
          flip.translateX(by: rect.width, yBy: 0)
          flip.scaleX(by: -1, yBy: 1)
          flip.concat()
        }
        frame.draw(
          in: NSRect(
            x: rect.width * (1 - scale) / 2, y: rect.height * lift,
            width: rect.width * scale, height: rect.height * scale))
        return true
      }
    }
  }

  var duration: Double { self == .walk ? 2.16 : 2.20 }
  static let strideDistance = 18.0 * 0.085

  func pose(at seconds: Double, reduced: Bool) -> Pose {
    let t = max(0, min(duration, seconds))
    if self == .walk {
      // Accelerate and brake over the first and last two steps. Match feet
      // to distance rather than time, with a small rise over the planted leg.
      let u = t / duration
      let ramp = 0.1
      let end = min(u, 1 - u)
      let progress = (end < ramp ? end * end / (2 * ramp) : end - ramp / 2) / (1 - ramp)
      let phase = 18 * (u <= 0.5 ? progress : 1 - progress)
      let lift = reduced ? 0 : 0.012 * pow(sin(.pi * phase / 3), 2)
      return Pose(
        slot: 9 + Int(phase.rounded()) % 6,
        distance: phase * 0.085, lift: lift, scale: 0.988)
    }

    // Rise from sitting, stand, compress, extend and tuck in flight, then
    // cushion the landing before returning to the seated pose. Keep the
    // same scale throughout the flight, reserving room even for full cells.
    let height = reduced ? 0.025 : 0.10
    let scale = 1 - height
    if t < 0.16 { return Pose(slot: 15, scale: 1 - height * t / 0.16) }
    if t < 0.44 { return Pose(slot: 16, scale: scale) }
    if t < 0.68 { return Pose(slot: 15, scale: scale) }
    if t < 1.24 {
      let flight = (t - 0.68) / 0.56
      return Pose(
        slot: (0.20...0.80).contains(flight) ? 17 : 16,
        lift: height * 4 * flight * (1 - flight), scale: scale)
    }
    if t < 1.44 { return Pose(slot: 15, scale: scale) }
    if t < 1.64 { return Pose(slot: 16, scale: scale) }
    if t < 1.80 { return Pose(slot: 15, scale: 1 - height * (1.80 - t) / 0.16) }
    return Pose(slot: 2)
  }
}

func verifyDailyMotion() {
  for reduced in [false, true] {
    for animation in [DailyMotion.jump, .walk] {
      var previous = 0.0
      for i in 0...216 {
        let pose = animation.pose(at: Double(i) / 100, reduced: reduced)
        precondition(
          (0..<24).contains(pose.slot) && pose.lift >= 0 && pose.lift + pose.scale <= 1.00001)
        precondition(pose.distance >= previous && pose.distance - previous < 0.009)
        previous = pose.distance
      }
      precondition(abs(previous - (animation == .walk ? DailyMotion.strideDistance : 0)) < 0.00001)
    }
  }
  let jump = DailyMotion.jump
  precondition(jump.pose(at: 0.96, reduced: false).slot == 17)
  precondition(jump.pose(at: 1.25, reduced: false).lift == 0)
}
