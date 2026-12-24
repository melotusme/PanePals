import Cocoa

// Storage keys are stable even when menu labels or the display order change.
enum AnimationGroup: String, CaseIterable {
  case daily, jump, tap, touch, meeting, playground, sports, screen, window, exit

  var label: String {
    switch self {
    case .daily: return "日常动作"
    case .jump: return "跳一跳"
    case .tap: return "点击回应"
    case .touch: return "触碰与彩蛋"
    case .meeting: return "双人相遇"
    case .playground: return "游乐场"
    case .sports: return "运动场"
    case .screen: return "屏幕边缘"
    case .window: return "窗口边缘"
    case .exit: return "退场"
    }
  }

  static func stage(_ kind: Int, screen: Bool = false) -> Self {
    let base = Duet.base(kind)
    if DuoExit.Action(rawValue: base) != nil { return .exit }
    if base == 25 || base == 26 { return .meeting }
    if Rim.sports.contains(base) || base == 8 || base == 9 { return .sports }
    if base < 10 { return .playground }
    return screen || (27...30).contains(base) ? .screen : .window
  }

  var key: String { "animationSize." + rawValue }
  func read(_ defaults: UserDefaults) -> Int { StageSizing.percent(defaults.integer(forKey: key)) }
  var size: Int { read(prefs) }

  func addMenu(to menu: NSMenu) {
    let selected = size
    let choices = menu.group("\(label) · \(selected)%")
    for n in StageSizing.sizes {
      choices.addItem(Item(n == 100 ? "100% · 跟随待机（默认）" : "\(n)%", n == selected) {
        prefs.set(n, forKey: self.key)
        controller.updateAnimationSize(self)
      })
    }
  }

  // Align one complete drawing to the original foot line. Never save
  // temporary offsets from a large pose near a screen edge.
  static func frame(_ idle: CGRect, in work: CGRect, percent: Int, tall: Bool) -> CGRect {
    let factor = CGFloat(StageSizing.percent(percent)) / 100
    let aspect = idle.width / idle.height / (tall ? 1.5 : 1)
    let height = min(idle.height * factor * (tall ? 1.5 : 1), work.height, work.width / aspect)
    let h = tall ? min(height, max(idle.height, work.maxY - idle.minY)) : height
    let w = h * aspect
    return CGRect(x: max(work.minX, min(work.maxX - w, idle.midX - w / 2)),
                  y: max(work.minY, min(work.maxY - h, idle.minY)), width: w, height: h)
  }
}

extension Controller {
  func updateAnimationSize(_ group: AnimationGroup? = nil) {
    if group == nil || playground.animationGroup == group { playground.resizeStage() }
    for pet in pets where !playground.contains(pet) && (group == nil || pet.poseGroup == group) {
      pet.refreshPoseSize()
    }
  }

  func addAppearance(to menu: NSMenu) {
    let display = menu.group("外观与配置")
    let sizes = display.group("大小设置")
    let current = prefs.integer(forKey: "size")
    let base = sizes.group("待机大小 · \(current) pt")
    for n in [96, 124, 148, 172, 200, 228, 256, 288, 320, 384, 448, 512, 576, 640, 768] {
      base.addItem(Item("\(n) pt", n == current) {
        prefs.set(n, forKey: "size")
        self.refresh(true)
      })
    }
    for group in AnimationGroup.allCases {
      if group == .daily || group == .meeting { sizes.addItem(.separator()) }
      group.addMenu(to: sizes)
    }
    sizes.addItem(.separator())
    sizes.addItem(Item("所有动画恢复 100%") {
      for group in AnimationGroup.allCases { prefs.removeObject(forKey: group.key) }
      self.updateAnimationSize()
    })
    for (name, key) in [("始终置顶", "top"), ("鼠标穿透", "pass"), ("偶尔散步", "roam")] {
      display.addItem(Item(name, prefs.bool(forKey: key)) {
        prefs.set(!prefs.bool(forKey: key), forKey: key)
        self.refresh()
      })
    }
    let opacity = display.group("不透明度")
    for n in [60, 80, 100] {
      let value = Double(n) / 100
      opacity.addItem(Item("\(n)%", prefs.double(forKey: "alpha") == value) {
        prefs.set(value, forKey: "alpha")
        self.refresh()
      })
    }
    display.addItem(Item("回到屏幕右下角") { self.refresh(true) })
  }
}

func verifyAnimationSizes() {
  let suite = "PanePals.SizeTests." + UUID().uuidString.replacingOccurrences(of: "-", with: "")
  let defaults = UserDefaults(suiteName: suite)!
  defer { defaults.removePersistentDomain(forName: suite) }
  for group in AnimationGroup.allCases {
    defaults.set(150, forKey: group.key)
    for other in AnimationGroup.allCases {
      precondition(other.read(defaults) == (group == other ? 150 : 100))
    }
    defaults.removeObject(forKey: group.key)
  }
  for (kind, expected): (Int, AnimationGroup) in [
    (25, .meeting), (26, .meeting), (101, .playground), (108, .sports),
    (119, .sports), (12, .window), (28, .screen), (16, .exit), (36, .exit),
  ] {
    precondition(AnimationGroup.stage(kind) == expected)
  }
  precondition(AnimationGroup.stage(12, screen: true) == .screen)
  let idle = CGRect(x: 100, y: 36, width: 192, height: 208)
  let work = CGRect(x: 0, y: 0, width: 900, height: 700)
  for n in StageSizing.sizes {
    for tall in [true, false] {
      let frame = AnimationGroup.frame(idle, in: work, percent: n, tall: tall)
      precondition(frame.midX == idle.midX && frame.minY == idle.minY && work.contains(frame))
      precondition(abs(frame.width - 192 * CGFloat(n) / 100) < 0.01)
    }
  }
}
