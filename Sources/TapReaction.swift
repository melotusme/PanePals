import Cocoa

// Decode only requested strips. Reject an incomplete sheet as a unit.
final class TapLibrary {
  private let dir: URL
  private var cache = [Int: [NSImage]]()
  init(_ dir: URL) { self.dir = dir }
  func load(_ kind: Int) -> [NSImage] {
    if let strip = cache[kind] { return strip }
    let strip = JumpPoses.load(dir, names: ["cel-tap-\(kind).png"])
    cache[kind] = strip
    return strip
  }
}

// Selection has no animation clock. Each option produces one static hint
// and stays selected until the gesture commits it or leaves the target.
struct TapSelection {
  private let options: [TapReaction]
  private var index = 0
  private var hintAt: Double?

  init?(_ options: [TapReaction], at now: Double) {
    guard !options.isEmpty else { return nil }
    self.options = options
    hintAt = now + 0.14
  }
  var choice: TapReaction { options[index] }
  mutating func advance(at now: Double) {
    index = (index + 1) % options.count
    hintAt = now
  }
  mutating func takeHint(at now: Double) -> (TapReaction, Int)? {
    guard let hintAt, now >= hintAt else { return nil }
    self.hintAt = nil
    return (choice, index + 1)
  }
}

struct TapReaction: Equatable {
  static let names = ["接星星", "接泡泡", "击掌", "挥手", "踢星星", "拾宝石", "鞠躬", "捂脸躲猫猫"]
  static let fallback = [
    [0, 2, 3, 4, 16, 17, 4, 2], [1, 2, 3, 16, 17, 15, 2, 0], [9, 10, 15, 3, 16, 4, 2, 0],
    [0, 2, 3, 4, 3, 4, 3, 2], [9, 10, 11, 13, 14, 11, 10, 9], [21, 22, 21, 22, 21, 22, 23, 23],
    [0, 2, 1, 15, 15, 1, 2, 0], [0, 18, 19, 20, 19, 20, 18, 2],
  ]
  static let starts = [0, 3, 6, 9, 12, 16, 19, 22]
  static let duration = 1.04
  let kind, facing: Int
  // Coordinates normalised to the pet bounds, positive y towards the head.
  static func choices(_ x: CGFloat, _ y: CGFloat) -> [TapReaction] {
    let choices: [Int]
    if hypot(x, y) < 0.12 {
      choices = [7, 3]
    } else if abs(y) <= abs(x) * 0.41421356 {
      choices = [2, 3]
    } else if abs(x) <= abs(y) * 0.41421356 {
      choices = y > 0 ? [0, 1] : [5, 6]
    } else {
      choices = y > 0 ? [1, 2] : [4, 5]
    }
    // Keep the two closest reactions first, then let the user reach every strip.
    return (choices + names.indices.filter { !choices.contains($0) }).map {
      TapReaction(kind: $0, facing: x < 0 ? -1 : 1)
    }
  }
  func image(_ pack: Pack, _ elapsed: Double) -> NSImage {
    guard elapsed < Self.duration else { return pack.frames[0] }
    let n = Self.starts.lastIndex { $0 <= Int(max(0, elapsed) * 25) } ?? 0
    let strip = pack.taps.load(kind)
    let pose = DailyMotion.Pose(slot: strip.isEmpty ? Self.fallback[kind][n] : n)
    return pose.image(strip.isEmpty ? pack.frames : strip, facing: facing)
  }
  static func verify() {
    let defaults = [[4, 5, 4], [2, 7, 2], [1, 0, 1]]
    for x in -1...1 {
      for y in -1...1 {
        let list = choices(CGFloat(x) * 0.3, CGFloat(y) * 0.3)
        precondition(list[0].kind == defaults[y + 1][x + 1])
        precondition(list.count == names.count && Set(list.map(\.kind)) == Set(names.indices))
        for choice in list {
          precondition(choice.facing == (x < 0 ? -1 : 1))
        }
      }
    }
    precondition(choices(0, 0.3)[1].kind == 1 && choices(0, -0.3)[1].kind == 6)
  }
}
