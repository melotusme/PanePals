import Cocoa

// Precompute only the articulated poses, never a whole movie. The frames
// belong to this pack instance and disappear on reload. Non-human packs
// and unavailable helpers keep the supplied jump cells.
final class JumpPoses {
  private(set) var frames = [NSImage]()
  private static let queue = DispatchQueue(label: "PanePals.jump", qos: .utility)

  func prepare(_ dir: URL?) {
    guard let dir else { return }
    Self.queue.async { [weak self] in
      guard self != nil else { return }
      let process = Process()
      let pipe = Pipe()
      process.executableURL = Playground.helper
      process.arguments = ["poses", "jump", dir.path]
      process.standardOutput = pipe
      do { try process.run() } catch { return }
      let reader = pipe.fileHandleForReading
      defer { try? reader.close() }
      var strip = [CGImage]()
      for _ in 0...16 {
        guard let frame = Playground.readFrame(from: reader, width: 288, height: 312) else { return }
        strip.append(frame.1)
      }
      process.waitUntilExit()
      guard process.terminationStatus == 0 else { return }
      let images = strip
      DispatchQueue.main.async { [weak self] in
        self?.frames = images.map { NSImage(cgImage: $0, size: NSSize(width: 384, height: 416)) }
      }
    }
  }
}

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

    var jumpIndex: Int?

    func image(_ frames: [NSImage], facing: Int = 1, jump: JumpPoses? = nil) -> NSImage {
      let frame: NSImage
      if let i = jumpIndex, let jump, jump.frames.indices.contains(i) {
        frame = jump.frames[i]
      } else {
        frame = frames[slot]
      }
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
    // The same progression is traversed in reverse after contact.
    // All grounded poses use the same baseline.
    func smooth(_ phase: Double) -> Double {
      let u = min(1, max(0, phase))
      return u * u * (3 - 2 * u)
    }
    let flight = min(1, max(0, (t - 0.68) / 0.56))
    let straighten = smooth((t - 0.49) / 0.19) - smooth((t - 1.24) / 0.16)
    let ready = smooth(t / 0.28) - smooth((t - 0.32) / 0.17)
    let settle = smooth((t - 1.40) / 0.21) - smooth((t - 1.61) / 0.19)
    let tuck = smooth(flight / 0.46) - smooth((flight - 0.54) / 0.46)
    if t < 1.80 {
      let index = Int((8 * (straighten + tuck) + 3 * (ready + settle)).rounded())
      let slot = straighten < 0.5 ? 15 : (tuck > 0.4 ? 17 : 16)
      return Pose(
        slot: slot, lift: height * 4 * flight * (1 - flight), scale: scale, jumpIndex: index)
    }
    return Pose(slot: 2)
  }
}

func verifyDailyMotion() {
  for reduced in [false, true] {
    for animation in [DailyMotion.jump, .walk] {
      var previous = 0.0
      for i in 0...220 {
        let pose = animation.pose(at: Double(i) / 100, reduced: reduced)
        precondition(
          (0..<24).contains(pose.slot) && pose.lift >= 0 && pose.lift + pose.scale <= 1.00001)
        if let index = pose.jumpIndex { precondition((0...16).contains(index)) }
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
