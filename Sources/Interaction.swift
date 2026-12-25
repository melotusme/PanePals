import Cocoa

// Review a specific cut, but hide the whole activity across casts and styles.
// Daily actions use a separate namespace from the Stage protocol.
struct Interaction {
  static let daily = 200
  static let games = [0, 1, 2, 3, 4, 5, 7, 6, 18, 19, 20, 8, 9]
  static let modes = ["沿用原方式", "只播一次", "单个动画循环", "不同动画各播一次"]
  static let limits = [0, 15, 30, 60, 180, 300, 600, 1800]
  static let shared = Interaction(defaults: prefs)
  let defaults: UserDefaults

  enum Mark: String {
    case improve = "activities.improve"
    case hidden = "activities.hidden"
  }
  func marked(_ mark: Mark) -> Set<Int> {
    Set(defaults.array(forKey: mark.rawValue) as? [Int] ?? [])
  }
  func toggle(_ mark: Mark, _ id: Int) {
    var ids = marked(mark)
    if !ids.insert(id).inserted { ids.remove(id) }
    defaults.set(ids.sorted(), forKey: mark.rawValue)
  }
  func dailyChoice(_ pool: [Int]) -> Int? {
    let hidden = marked(.hidden)
    return pool.filter { !hidden.contains(Self.daily + $0) }.randomElement()
  }
  var mode: Int {
    get {
      let n = defaults.integer(forKey: "duoPlayback")
      return Self.modes.indices.contains(n) ? n : 0
    }
    nonmutating set { defaults.set(newValue, forKey: "duoPlayback") }
  }
  var limit: Int {
    get {
      let n = defaults.integer(forKey: "duoSeconds")
      return Self.limits.contains(n) ? n : 0
    }
    nonmutating set { defaults.set(newValue, forKey: "duoSeconds") }
  }
  var spacing: Int {
    get { min(100, max(0, defaults.object(forKey: "courtSpacing") as? Int ?? 40)) }
    nonmutating set { defaults.set(newValue, forKey: "courtSpacing") }
  }

  // Keep the drawings at the same scale. The renderer uses the extra width
  // for the distance between contact points, including both projectiles.
  static func court(_ frame: CGRect, in bounds: CGRect, spacing: Int) -> CGRect {
    let lo = frame.height * 1.5
    let hi = min(frame.height * 6, bounds.width)
    guard hi >= lo else { return frame }
    let width = lo + (hi - lo) * CGFloat(spacing) / 100
    let x = max(bounds.minX, min(bounds.maxX - width, frame.midX - width / 2))
    return CGRect(x: x, y: frame.minY, width: width, height: frame.height)
  }
  static func drag(_ frame: CGRect, in bounds: CGRect, start: Int, dx: CGFloat) -> Int {
    let span = min(frame.height * 6, bounds.width) - frame.height * 1.5
    guard span > 0 else { return start }
    return min(100, max(0, start + Int((200 * dx / span).rounded())))
  }

  struct Run {
    let loop: Bool
    let deadline: Double?
    var remaining: [Int]
    func done(_ now: Double) -> Bool { deadline.map { now >= $0 } ?? false }
    mutating func next(_ now: Double, hidden: Set<Int>) -> Int? {
      guard !done(now) else { return nil }
      while let k = remaining.popLast() {
        if !hidden.contains(k) { return k }
      }
      return nil
    }
  }
  func start(_ code: Int, pinned: Bool, now: Double) -> Run {
    let hidden = marked(.hidden)
    let remaining =
      mode == 3
      ? (Self.games + [25, 26]).filter {
        $0 != Duet.base(code) && !hidden.contains($0)
      }.shuffled() : []
    return Run(
      loop: mode == 2 || (mode == 0 && (pinned || limit > 0)),
      deadline: limit == 0 ? nil : now + Double(limit), remaining: remaining)
  }

  static func timeLabel(_ n: Int) -> String {
    n == 0 ? "不限时" : (n < 60 ? "\(n) 秒" : "\(n / 60) 分钟")
  }
  func addSettings(_ menu: NSMenu) {
    let play = menu.group("双人播放 · " + Self.modes[mode])
    for (i, name) in Self.modes.enumerated() {
      play.addItem(
        Item(name, i == mode) {
          self.mode = i
          controller.playground.restartPlayback()
        })
    }
    let duration = menu.group("互动时长上限 · " + Self.timeLabel(limit))
    for n in Self.limits {
      duration.addItem(
        Item(Self.timeLabel(n), n == limit) {
          self.limit = n
          if n > 0 && self.mode == 0 { self.mode = 2 }
          controller.playground.restartPlayback()
        })
    }
    let distance = menu.group("双人运动间距 · \(spacing)%")
    distance.addItem(withTitle: "按住 ⇧ 左右拖动任一角色", action: nil, keyEquivalent: "")
    distance.addItem(.separator())
    for (n, name) in [(0, "最近"), (20, "较近"), (40, "适中"), (60, "较远"), (80, "远"), (100, "最远")] {
      distance.addItem(
        Item("\(name) · \(n)%", n == spacing) {
          self.spacing = n
          controller.playground.updateSpacing()
        })
    }
  }

  static func family(_ id: Int) -> Int { id >= daily ? id : Duet.base(id) }
  static let activities: [(id: Int, name: String)] =
    AnimationReview.scenes.map { ($0.kind, $0.label) }
    + Pet.actions.enumerated().map { (daily + $0.offset, "日常 · " + $0.element) }

  func addMarks(_ menu: NSMenu, current: Int?, active: Int? = nil) {
    let items = Self.activities
    let improve = marked(.improve)
    let hidden = marked(.hidden)
    func commands(_ target: NSMenu, _ id: Int, _ suffix: String) {
      let base = Self.family(id)
      let label = items.first { $0.id == base }?.name ?? ""
      target.addItem(
        Item((improve.contains(id) ? "移出待改进" : "加入待改进") + suffix) {
          self.toggle(.improve, id)
        })
      target.addItem(
        Item((hidden.contains(base) ? "恢复随机" : "隐藏并跳过随机") + " · " + label) {
          self.toggle(.hidden, base)
          if !hidden.contains(base) { controller.hideActivity(base) }
        })
    }
    if let current, let item = items.first(where: { $0.id == current }) {
      commands(menu, current, " · " + item.name)
      menu.addItem(.separator())
    }
    for (title, selected) in [("待改进", improve), ("已隐藏", hidden)] {
      let marked = items.filter { selected.contains($0.id) }
      let group = menu.group("\(title)（\(marked.count)）")
      if marked.isEmpty {
        group.addItem(withTitle: "播放时右键即可添加", action: nil, keyEquivalent: "")
      }
      for item in marked {
        let sub = group.group(item.name)
        sub.addItem(controller.reviewItem(active, activity: item.id))
        commands(sub, item.id, "")
      }
    }
  }
}

extension Controller {
  func hideActivity(_ id: Int) {
    if playground.activityID == id { playground.stop() }
    for pet in pets where pet.currentDaily == id - Interaction.daily {
      pet.cancelDaily()
    }
  }
}
