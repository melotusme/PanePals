import Cocoa
import ImageIO

// The margins are part of each drawing. A whole sheet is decoded once,
// and all 64 crops must be available before the first frame is shown.
struct JumpPoses {
  static let count = 64
  static let fps = 25.0
  let frames: [NSImage]
  var tall: Bool { frames.first?.size.height == 624 }

  init(dir: URL) {
    frames = Self.load(dir, names: (0..<8).map { "hop-\($0).png" }, jump: true)
  }

  static func load(_ dir: URL, names: [String], jump: Bool = false) -> [NSImage] {
    var result = [NSImage]()
    let visible = CGContext(
      data: nil, width: 32, height: 32, bitsPerComponent: 8, bytesPerRow: 32 * 4,
      space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
    guard let visible, let pixels = visible.data else { return [] }
    let sample = CGRect(x: 0, y: 0, width: 32, height: 32)
    var cellHeight: Int?
    for name in names {
      guard let url = Pack.file(dir, name, limit: 4 << 20),
        let src = CGImageSourceCreateWithURL(url as CFURL, nil),
        CGImageSourceGetType(src) as String? == "public.png",
        let meta = CGImageSourceCopyPropertiesAtIndex(src, 0, nil) as? [String: Any],
        meta[kCGImagePropertyPixelWidth as String] as? Int == 1152,
        let height = meta[kCGImagePropertyPixelHeight as String] as? Int,
        height == 624 || (jump && height == 936),
        cellHeight == nil || cellHeight == height / 2,
        let sheet = CGImageSourceCreateImageAtIndex(
          src, 0, [kCGImageSourceShouldCacheImmediately: true] as CFDictionary)
      else { return [] }
      let h = height / 2
      cellHeight = h
      for i in 0..<8 {
        let cell = CGRect(x: (i % 4) * 288, y: (i / 4) * h, width: 288, height: h)
        guard let frame = sheet.cropping(to: cell) else { return [] }
        visible.clear(sample)
        visible.draw(frame, in: sample)
        guard
          UnsafeRawBufferPointer(start: pixels, count: 32 * 32 * 4).contains(where: { $0 >= 32 })
        else { return [] }
        result.append(NSImage(cgImage: frame, size: NSSize(width: 384, height: h * 4 / 3)))
      }
    }
    return result
  }

  static func flight(_ progress: CGFloat, tall: Bool = false) -> CGFloat {
    let t = min(1, max(0, (progress * CGFloat(count) - (tall ? 32 : 31)) / 17))
    return 4 * t * (1 - t)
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
    var reduced = false

    func image(_ frames: [NSImage], facing: Int = 1, jump: JumpPoses? = nil) -> NSImage {
      let frame: NSImage
      let offset: CGFloat
      let zoom: CGFloat
      if let i = jumpIndex, let jump, jump.frames.indices.contains(i) {
        frame = jump.frames[i]
        let arc = JumpPoses.flight(CGFloat(i) / CGFloat(JumpPoses.count), tall: jump.tall)
        offset = reduced ? -(jump.tall ? 0.142 : 0.067) * arc : 0
        zoom = 1
      } else {
        frame = frames[slot]
        offset = lift
        zoom = scale
      }
      if facing >= 0 && offset == 0 && zoom == 1 { return frame }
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
            x: rect.width * (1 - zoom) / 2, y: rect.height * offset,
            width: rect.width * zoom, height: rect.height * zoom))
        return true
      }
    }
  }

  var duration: Double { self == .walk ? 2.16 : Double(JumpPoses.count) / JumpPoses.fps }
  static let strideDistance = 18.0 * 0.085
  static func walkDuration(steps: Int) -> Double { walk.duration * Double(steps) / 18 }

  func pose(at seconds: Double, reduced: Bool, steps: Int = 18) -> Pose {
    if self == .walk {
      // Accelerate and brake over the first and last two steps. Match feet
      // to distance rather than time, with a small rise over the planted leg.
      let u = min(1, max(0, seconds / Self.walkDuration(steps: steps)))
      let ramp = 0.1
      let end = min(u, 1 - u)
      let progress = (end < ramp ? end * end / (2 * ramp) : end - ramp / 2) / (1 - ramp)
      let phase = Double(steps) * (u <= 0.5 ? progress : 1 - progress)
      let lift = reduced ? 0 : 0.012 * pow(sin(.pi * phase / 3), 2)
      return Pose(
        slot: 9 + Int(phase.rounded()) % 6,
        distance: phase * 0.085, lift: lift, scale: 0.988)
    }

    // Sample the same single forward pass in the menu, gestures and review.
    let t = max(0, min(duration, seconds))
    let i = min(JumpPoses.count - 1, Int(t * JumpPoses.fps + 1e-8))
    let flight = JumpPoses.flight(t / duration)
    // Packs without the sequence keep their intact, original poses.
    let slot: Int
    switch i {
    case 0...5, 59...: slot = 0
    case 6...28, 50...58: slot = 15
    case 35...44: slot = 17
    default: slot = 16
    }
    let lift = reduced ? 0.025 : 0.10
    return Pose(
      slot: slot, lift: lift * flight, scale: slot == 0 ? 1 : 1 - lift, jumpIndex: i,
      reduced: reduced)
  }
}

func verifyDailyMotion() {
  for reduced in [false, true] {
    for animation in [DailyMotion.jump, .walk] {
      var previous = 0.0
      for i in 0...Int(animation.duration * 100) {
        let pose = animation.pose(at: Double(i) / 100, reduced: reduced)
        precondition(
          (0..<24).contains(pose.slot) && pose.lift >= 0 && pose.lift + pose.scale <= 1.00001)
        if let index = pose.jumpIndex { precondition((0..<JumpPoses.count).contains(index)) }
        precondition(pose.distance >= previous && pose.distance - previous < 0.009)
        previous = pose.distance
      }
      precondition(abs(previous - (animation == .walk ? DailyMotion.strideDistance : 0)) < 0.00001)
    }
  }
  let jump = DailyMotion.jump
  for fps in [25.0, 30.0] {
    for reduced in [false, true] {
      var last = -1
      for n in 0...Int(ceil(jump.duration * fps)) {
        let pose = jump.pose(at: Double(n) / fps, reduced: reduced)
        let i = pose.jumpIndex!
        precondition(i == last || i == last + 1)
        if i < 31 || i >= 48 { precondition(pose.lift == 0) }
        last = i
      }
      precondition(last == JumpPoses.count - 1)
    }
  }
  for i in 0..<64 {
    let lift = JumpPoses.flight(CGFloat(i) / 64, tall: true)
    precondition((lift > 0) == (33...48).contains(i))
    precondition(lift <= 1)
  }
  TapReaction.verify()
  precondition(jump.pose(at: 1.58, reduced: false).slot == 17)
  precondition(jump.pose(at: 1.92, reduced: false).lift == 0)
}
