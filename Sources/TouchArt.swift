import Cocoa

// Only complete full-body drawings. Load both pages of a handshake together.
final class TouchLibrary {
  private let dir: URL
  private var cache = [TouchAction: [NSImage]]()
  init(_ dir: URL) { self.dir = dir }
  func load(_ action: TouchAction) -> [NSImage] {
    if let frames = cache[action] { return frames }
    let frames = JumpPoses.load(dir, names: action.files)
    cache[action] = frames
    return frames
  }
}

extension TouchAction {
  var files: [String] {
    if self == .hand { return ["cel-touch-hand-0.png", "cel-touch-hand-1.png"] }
    return ["cel-touch-\(rawValue).png"]
  }

  // Holds are in 25 Hz ticks. The grip and release read separately from
  // the elbow strokes. The three discoveries linger on their reveal.
  var holds: [Int] {
    switch self {
    case .hand: return [2, 2, 2, 2, 2, 3, 3, 2, 3, 3, 3, 4, 3, 2, 2, 3]
    case .flowers, .orbit, .drawing: return [4, 5, 6, 6, 6, 8, 12, 15]
    case .head: return [2, 3, 4, 6, 4, 6, 4, 3]
    default: return [2, 3, 4, 5, 6, 5, 4, 3]
    }
  }

  func frame(at elapsed: Double, reduced: Bool) -> Int {
    if reduced {
      switch self {
      case .hand: return 9
      case .chest: return 5
      case .head: return 3
      case .flowers, .orbit, .drawing: return 6
      default: return 4
      }
    }
    var tick = Int(max(0, elapsed) * 25)
    for (i, hold) in holds.enumerated() {
      if tick < hold { return i }
      tick -= hold
    }
    return holds.count - 1
  }

  // Older packs only supply the standard poses.
  var fallback: [Int] {
    switch self {
    case .head: return [0, 1, 1, 2, 1, 2, 1, 0]
    case .hand: return [0, 0, 3, 3, 4, 4, 4, 3, 3, 4, 4, 3, 3, 1, 1, 0]
    case .eyes: return [0, 18, 19, 19, 20, 20, 1, 0]
    case .nose: return [0, 18, 18, 1, 6, 1, 2, 0]
    case .cheek: return [0, 18, 1, 2, 1, 2, 1, 0]
    case .chest: return [0, 1, 2, 8, 8, 8, 1, 0]
    case .belly: return [0, 1, 2, 1, 2, 2, 1, 0]
    case .foot: return [9, 10, 11, 13, 14, 11, 10, 9]
    case .flowers: return [0, 18, 19, 20, 3, 4, 2, 2]
    case .orbit: return [18, 2, 3, 4, 16, 15, 8, 8]
    case .drawing: return [21, 22, 21, 22, 21, 22, 23, 23]
    }
  }
}

extension Contact {
  func image(_ pack: Pack, elapsed: Double, reduced: Bool) -> NSImage {
    let frames = pack.touches.load(action)
    let i = action.frame(at: elapsed, reduced: reduced)
    let pose = DailyMotion.Pose(slot: frames.isEmpty ? action.fallback[i] : i)
    let mirrored: Bool
    switch action {
    case .hand: mirrored = frames.isEmpty && pack.id != "sprout" ? !left : left
    case .foot: mirrored = left
    case .cheek: mirrored = !left
    default: mirrored = false
    }
    return pose.image(frames.isEmpty ? pack.frames : frames, facing: mirrored ? -1 : 1)
  }
}
