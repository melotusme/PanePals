import Cocoa

// A binary alpha mask for hit testing and temporary pack validation.
func testMask() -> CGImage {
  let context = CGContext(data: nil, width: 384, height: 416, bitsPerComponent: 8,
    bytesPerRow: 0, space: CGColorSpaceCreateDeviceRGB(),
    bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
  context.fill(CGRect(x: 100, y: 40, width: 184, height: 336))
  return context.makeImage()!
}

func verifyTouches() {
  var press = CommandPress(down: false)
  precondition(!press.pressed([]) && press.pressed(.command))
  for _ in 0..<200 { precondition(!press.pressed(.command)) }
  precondition(!press.pressed([.command, .shift]) && !press.pressed([]))
  precondition(press.pressed(.command))
  let options = TapReaction.choices(0, 0)
  var chooser = TapSelection(options, at: 0)!
  precondition(chooser.takeHint(at: 0.05) == nil && chooser.choice == options[0])
  precondition(chooser.takeHint(at: 0.2)?.1 == 1)
  for i in 1...10 {
    let now = Double(i) * 3
    let next = i % options.count
    precondition(!press.pressed([]))
    if press.pressed(.command) { chooser.advance(at: now) }
    let hint = chooser.takeHint(at: now)
    precondition(hint?.0 == options[next] && hint?.1 == next + 1)
    // A local key event and a subsequent poll must count as a single press.
    precondition(!press.pressed(.command) && chooser.takeHint(at: now + 0.01) == nil)
    precondition(chooser.takeHint(at: now + 2) == nil && chooser.choice == options[next])
  }
  let mask = NSImage(cgImage: testMask(), size: .zero)
  let touch = TouchInteraction()
  precondition(touch.opaque(CGPoint(x: 192, y: 220), in: mask))
  precondition(!touch.opaque(CGPoint(x: 4, y: 4), in: mask))
  precondition(!touch.opaque(CGPoint(x: 135, y: 15), in: mask))
  precondition(touch.opaque(CGPoint(x: 135, y: 343), in: mask))

  let probes: [(TouchAction, CGFloat, CGFloat)] = [
    (.head, 192, 56), (.eyes, 162, 154), (.nose, 191, 184), (.cheek, 135, 192),
    (.hand, 124, 331), (.hand, 258, 341), (.chest, 192, 255), (.belly, 193, 320), (.foot, 125, 377),
  ]
  for (action, x, y) in probes {
    let point = CGPoint(x: x, y: y)
    precondition(TouchAction.hit(point, sprout: false) == action)
    var input = TouchInput()
    precondition(input.sample(point, hit: action, at: 0) == nil)
    precondition(input.sample(point, hit: action, at: 0.1)?.action == action)
    precondition(input.sample(point, hit: action, at: 4) == nil)
  }
  var strokes = TouchInput()
  for x in [130, 160, 190, 226, 252, 220] {
    _ = strokes.sample(CGPoint(x: x, y: 85), hit: .head, at: 0.1)
  }
  precondition(strokes.sample(CGPoint(x: 163, y: 90), hit: .head, at: 0.4)?.action == .flowers)
  var hands = TouchInput()
  let left = CGPoint(x: 130, y: 330)
  let right = CGPoint(x: 250, y: 330)
  _ = hands.sample(left, hit: .hand, at: 0)
  precondition(hands.sample(left, hit: .hand, at: 0.1)?.left == true)
  _ = hands.sample(right, hit: .hand, at: 0.3)
  precondition(hands.sample(right, hit: .hand, at: 0.4)?.action == .drawing)
  for direction: CGFloat in [-1, 1] {
    var loop = TouchInput()
    var count = 0
    for i in 0...36 {
      let a = direction * CGFloat(i) * .pi / 18
      let p = CGPoint(x: 192 + 78 * cos(a), y: 200 + 78 * sin(a))
      if loop.sample(p, hit: TouchAction.hit(p, sprout: false), at: Double(i) * 0.04)?.action
        == .orbit
      {
        count += 1
      }
    }
    precondition(count == 1)
  }
  for action in TouchAction.allCases {
    precondition(action.holds.allSatisfy { $0 > 0 })
    precondition(action.files.count * 8 == action.holds.count)
    precondition(action.holds.count == action.fallback.count)
    for reduced in [true, false] {
      let frames = (0..<action.holds.reduce(0, +)).map {
        action.frame(at: (Double($0) + 0.01) / 25, reduced: reduced)
      }
      precondition(Set(frames).count == (reduced ? 1 : action.holds.count))
    }
  }
}
