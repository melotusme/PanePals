import Cocoa

// Keep keyboard handling on the focused window. In particular Command-Up/Down
// should still navigate documents in every other app.
final class AnimationReview: NSWindow {
  static let scenes: [(kind: Int, label: String)] =
    [
      (19, "踢毽子"), (6, "丢沙包"), (18, "打羽毛球"), (20, "踢足球"),
      (0, "荡秋千"), (1, "滑滑梯"), (2, "跳蹦床"), (3, "挖沙"), (4, "堆沙堡"),
      (5, "放风筝"), (7, "花园躲猫猫"), (8, "太极拳"), (9, "八极拳"),
      (10, "窗口外侧 · 左侧 · 探头"), (11, "窗口外侧 · 右侧 · 探头"),
      (21, "窗口内侧 · 左侧 · 探头"), (22, "窗口内侧 · 右侧 · 探头"),
      (12, "下沿 · 挖宝"), (13, "靠窗睡觉"), (23, "吊床睡觉"),
      (14, "悬挂秋千"), (24, "支架秋千"), (31, "推悬挂秋千"), (32, "推支架秋千"),
    ] + Rim.stars.map { ($0.kind, "屏幕 · " + $0.label) }
    + Duet.extras.map { ($0.code, $0.title) }
    + DuoExit.Action.allCases.map { ($0.rawValue, "退场 · " + $0.title) }
  static var touchStart: Int { Pet.actions.count + TapReaction.names.count * 2 }
  static var count: Int { scenes.count + touchStart + TouchAction.allCases.count }
  static func wrapped(_ i: Int) -> Int { (i % count + count) % count }
  private let canvas = NSImageView()
  private let caption = NSTextField(labelWithString: "")
  private let actor = NSSegmentedControl()
  private let elapsed = NSTextField(labelWithString: "")
  private let improve = NSButton()
  private let hideRandom = NSButton()
  private let note = NSButton()
  private let jumpToNote = NSButton()
  private var seekTarget: Int?
  private var frameNumber = -1 {
    didSet { elapsed.stringValue = stamp(frameNumber) }
  }
  private var reviewingJump: Bool {
    index == Self.scenes.count + DailyMotion.jump.rawValue
  }
  private var fps: Double { reviewingJump ? JumpPoses.fps : 30 }
  private func stamp(_ frame: Int) -> String {
    String(format: "%.2f 秒", Double(max(0, frame)) / fps)
  }
  private let slow = NSButton(checkboxWithTitle: "半速", target: nil, action: nil)
  private let pause = NSButton()
  private var team = [Pack]()
  private var renderer: Process?
  private var timer: Timer?
  private var index = 0
  private var paused = false {
    didSet { pause.title = paused ? "继续  空格" : "暂停  空格" }
  }
  private var dailyFrame = 0
  private var frames = [NSImage]()
  private var cursor = -1
  private var upcoming: NSImage?
  private var source: FileHandle?
  private var advancePending = false
  private var repeatAfter = 0.0

  init() {
    let frame = NSRect(x: 0, y: 0, width: 780, height: 630)
    super.init(
      contentRect: frame, styleMask: [.titled, .closable, .resizable],
      backing: .buffered, defer: false)
    isReleasedWhenClosed = false
    title = "快捷预览"
    collectionBehavior = [.moveToActiveSpace, .fullScreenAuxiliary]
    contentMinSize = NSSize(width: 630, height: 360)
    guard let view = contentView else { return }
    canvas.imageScaling = .scaleProportionallyUpOrDown
    canvas.wantsLayer = true
    canvas.layer?.cornerRadius = 12
    canvas.layer?.backgroundColor =
      NSColor(srgbRed: 0.89, green: 0.94, blue: 0.95, alpha: 1).cgColor
    caption.font = .systemFont(ofSize: 16, weight: .semibold)
    caption.setContentHuggingPriority(.defaultLow, for: .horizontal)
    actor.segmentCount = 4
    for (i, text) in ["双人", "换位", "单人 1", "单人 2"].enumerated() {
      actor.setLabel(text, forSegment: i)
    }
    actor.target = self
    actor.action = #selector(replay)
    slow.target = self
    slow.action = #selector(schedule)
    pause.bezelStyle = .rounded
    pause.target = self
    pause.action = #selector(toggle)
    elapsed.font = .monospacedDigitSystemFont(ofSize: 13, weight: .medium)
    elapsed.textColor = .secondaryLabelColor
    elapsed.setAccessibilityLabel("从本次播放起的时间")
    note.bezelStyle = .rounded
    note.target = self
    note.action = #selector(editNote)
    jumpToNote.bezelStyle = .rounded
    jumpToNote.title = "回到标注"
    jumpToNote.target = self
    jumpToNote.action = #selector(revisit)
    let head = NSStackView(views: [caption, elapsed, jumpToNote, note, actor])
    head.distribution = .fill
    elapsed.alignment = .right
    elapsed.widthAnchor.constraint(greaterThanOrEqualToConstant: 72).isActive = true
    improve.bezelStyle = .rounded
    improve.target = self
    improve.action = #selector(toggleImprove)
    hideRandom.bezelStyle = .rounded
    hideRandom.target = self
    hideRandom.action = #selector(toggleHidden)
    let marks = NSStackView(views: [improve, hideRandom])
    let bar = NSStackView(views: [
      NSButton(title: "上一项  ⌘↑", target: self, action: #selector(previous)),
      NSButton(title: "下一项  ⌘↓", target: self, action: #selector(nextScene)),
      pause, NSButton(title: "重播  ⌘R", target: self, action: #selector(replay)), slow,
    ])
    let help = NSTextField(labelWithString: "← → 逐帧查看（可回退 15 帧）     ·     循环播放     ·     Esc 退出")
    help.textColor = .secondaryLabelColor
    help.font = .systemFont(ofSize: 12)
    let stack = NSStackView(views: [head, canvas, bar, marks, help])
    stack.orientation = .vertical
    stack.spacing = 10
    stack.translatesAutoresizingMaskIntoConstraints = false
    view.addSubview(stack)
    canvas.setContentHuggingPriority(.defaultLow, for: .vertical)
    canvas.setContentCompressionResistancePriority(.defaultLow, for: .vertical)
    canvas.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
    NSLayoutConstraint.activate([
      stack.leadingAnchor.constraint(equalTo: view.leadingAnchor, constant: 16),
      stack.trailingAnchor.constraint(equalTo: view.trailingAnchor, constant: -16),
      stack.topAnchor.constraint(equalTo: view.topAnchor, constant: 12),
      stack.bottomAnchor.constraint(equalTo: view.bottomAnchor, constant: -12),
      canvas.widthAnchor.constraint(equalTo: stack.widthAnchor),
      head.widthAnchor.constraint(equalTo: stack.widthAnchor),
    ])
    center()
  }

  func open(_ actors: [Pack], startingAt kind: Int?, touches: Bool = false) {
    guard attachedSheet == nil else {
      makeKeyAndOrderFront(nil)
      return
    }
    team = actors
    actor.isHidden = team.count == 1
    actor.selectedSegment = 0
    if team.count == 2 {
      actor.setToolTip("\(team[0].name) 先 · \(team[1].name) 后", forSegment: 0)
      actor.setToolTip("\(team[1].name) 先 · \(team[0].name) 后", forSegment: 1)
    }
    if touches {
      index = Self.scenes.count + Self.touchStart
    } else if let kind, Pet.actions.indices.contains(kind - Interaction.daily) {
      index = Self.scenes.count + kind - Interaction.daily
    } else if let kind, let initial = Self.scenes.firstIndex(where: { $0.kind == kind }) {
      index = initial
    }
    NSApp.activate(ignoringOtherApps: true)
    makeKeyAndOrderFront(nil)
    replay()
  }

  override func close() {
    stop()
    team.removeAll()
    super.close()
  }

  private func stop() {
    timer?.invalidate()
    timer = nil
    if let renderer, renderer.isRunning { renderer.terminate() }
    renderer = nil
    source = nil
    advancePending = false
    seekTarget = nil
    dailyFrame = 0
    frameNumber = -1
    frames.removeAll()
    cursor = -1
    upcoming = nil
    canvas.image = nil
  }

  private var cast: [Pack] {
    guard team.count == 2 else { return team }
    switch actor.selectedSegment {
    case 1: return Array(team.reversed())
    case 2, 3: return [team[actor.selectedSegment - 2]]
    default: return team
    }
  }

  @objc private func replay() { playFrom(nil) }

  // Persist times in the original 30 Hz units for existing notes and
  // offline readers. Rounding both ways preserves every 25 Hz drawing.
  private func reviewFrame(_ stored: Int) -> Int {
    Int((Double(min(max(0, stored), Int(Int32.max))) * fps / 30).rounded())
  }

  @objc private func revisit() {
    guard let frame = prefs.dictionary(forKey: noteKey)?["frame"] as? Int,
      frame >= 0, frame <= Int32.max
    else { return }
    playFrom(reviewFrame(frame))
  }

  private func playFrom(_ markedFrame: Int?) {
    stop()
    // Decode just the trailing half-second so the left arrow also works
    // immediately on landing, even when the note is many loops in.
    let start = max(0, (markedFrame ?? 0) - 15)
    frameNumber = start - 1
    dailyFrame = start
    seekTarget = markedFrame
    paused = markedFrame != nil
    let daily = index - Self.scenes.count
    let name: String
    if daily >= Self.touchStart {
      name = "⌥ 触碰 · " + TouchAction.allCases[daily - Self.touchStart].label
    } else if daily >= Pet.actions.count {
      let tap = daily - Pet.actions.count
      name = (tap % 2 == 0 ? "点左 · " : "点右 · ") + TapReaction.names[tap / 2]
    } else {
      name = daily >= 0 ? "日常 · " + Pet.actions[daily] : Self.scenes[index].label
    }
    caption.stringValue = "\(index+1) / \(Self.count)    \(name)"
    refreshNote()
    refreshMarks()
    if daily < 0 {
      let process = Process()
      let pipe = Pipe()
      process.executableURL = Playground.helper
      process.arguments =
        ["pin", String(Self.scenes[index].kind)] + cast.compactMap { $0.dir?.path }
      if start > 0 {
        var environment = ProcessInfo.processInfo.environment
        environment["PANEPALS_REVIEW_START"] = String(start)
        process.environment = environment
      }
      process.standardOutput = pipe
      do { try process.run() } catch {
        caption.stringValue = "无法启动预览，请检查安装包"
        return
      }
      renderer = process
      source = pipe.fileHandleForReading
      fetch()
    }
    schedule()
    advance()
  }

  // Only read a single frame ahead. A paused preview naturally blocks the helper
  // on its output pipe. Ignore in-flight reads from an earlier selection.
  private func fetch() {
    guard let process = renderer, let source else { return }
    DispatchQueue.global(qos: .userInitiated).async { [weak self] in
      let cg = Playground.readFrame(from: source, width: 864)?.1
      DispatchQueue.main.async { [weak self] in
        guard let self, self.renderer === process else { return }
        guard let cg else {
          self.stop()
          self.caption.stringValue = "预览失败，请检查本地形象文件"
          return
        }
        self.upcoming = NSImage(cgImage: cg, size: NSSize(width: 864, height: 576))
        if self.advancePending { self.advance() }
      }
    }
  }

  @objc private func schedule() {
    timer?.invalidate()
    timer = Timer.scheduledTimer(
      withTimeInterval: (slow.state == .on ? 2.0 : 1.0) / fps,
      repeats: true
    ) { [weak self] _ in
      guard let self, !self.paused else { return }
      self.advance()
    }
  }

  private func advance() {
    advancePending = false
    if cursor + 1 == frames.count {
      if index >= Self.scenes.count {
        frames.append(dailyImage(index - Self.scenes.count))
        dailyFrame += 1
      } else {
        guard let next = upcoming else {
          advancePending = true
          return
        }
        frames.append(next)
        upcoming = nil
        fetch()
      }
      if frames.count > 16 {
        frames.removeFirst()
        cursor -= 1
      }
    }
    cursor += 1
    frameNumber += 1
    if let target = seekTarget, frameNumber < target {
      advance()
      return
    }
    seekTarget = nil
    canvas.image = frames[cursor]
  }

  // Reuse the desktop pose sequence without moving or saving the real pet.
  private func dailyImage(_ action: Int) -> NSImage {
    let time = Double(dailyFrame) / fps
    var pose = DailyMotion.Pose(slot: 0)
    var offset = 0.0
    var facing = 1
    if let motion = DailyMotion(rawValue: action) {
      let t =
        motion == .jump
        ? Double(dailyFrame % JumpPoses.count) / JumpPoses.fps
        : time.truncatingRemainder(dividingBy: motion.duration + 0.64)
      if t <= motion.duration {
        pose = motion.pose(
          at: t, reduced: NSWorkspace.shared.accessibilityDisplayShouldReduceMotion)
      }
      if motion == .walk {
        let distance = t <= motion.duration ? pose.distance : DailyMotion.strideDistance
        let direction = Int(time / (motion.duration + 0.64)) % 2 == 0 ? 1 : -1
        offset = (distance - DailyMotion.strideDistance / 2) * 200 * Double(direction)
        if t <= motion.duration { facing = direction }
      }
    } else {
      // A standalone wake-up has no preceding sleep state in the preview.
      let leadIn: [(Int, Double)] = action == 5 ? [(7, 0.72), (6, 0.52)] : []
      let poses = leadIn + Pet.poses(action) + [(action == 3 ? 7 : 0, action == 3 ? 2 : 0.75)]
      var t = time.truncatingRemainder(dividingBy: poses.reduce(0.0) { $0 + $1.1 })
      for (slot, duration) in poses {
        if t < duration {
          pose = DailyMotion.Pose(slot: slot)
          break
        }
        t -= duration
      }
    }
    let pictures = cast.map { pack -> NSImage in
      if action >= Self.touchStart {
        let kind = TouchAction.allCases[action - Self.touchStart]
        let elapsed = time.truncatingRemainder(dividingBy: kind.duration + 0.32)
        if elapsed >= kind.duration { return pack.frames[0] }
        return Contact(kind, .zero).image(
          pack, elapsed: elapsed,
          reduced: NSWorkspace.shared.accessibilityDisplayShouldReduceMotion)
      }
      if action >= Pet.actions.count {
        let tap = action - Pet.actions.count
        let extra = TapReaction(kind: tap / 2, facing: tap % 2 == 0 ? -1 : 1)
        return extra.image(pack, time.truncatingRemainder(dividingBy: TapReaction.duration + 0.3))
      }
      return pose.image(pack.frames, facing: facing, jump: pack.jump)
    }
    let size: CGFloat = action == 4 ? 200 : (action == DailyMotion.jump.rawValue ? 340 : 372)
    return NSImage(size: NSSize(width: 864, height: 576), flipped: false) { _ in
      for (i, image) in pictures.enumerated() {
        let x: CGFloat = pictures.count == 1 ? 432 : (i == 0 ? 260 : 604)
        let width = size * 192 / 208
        let jumping = action == DailyMotion.jump.rawValue
        let height = jumping && image.size.height == 624 ? size * 1.5 : size
        image.draw(
          in: CGRect(
            x: x + offset - width / 2, y: jumping ? 32 : 288 - size / 2,
            width: width, height: height))
      }
      return true
    }
  }

  @objc private func previous() {
    index = Self.wrapped(index - 1)
    replay()
  }
  @objc private func nextScene() {
    index = Self.wrapped(index + 1)
    replay()
  }
  @objc private func toggle() {
    guard seekTarget == nil else { return }
    paused.toggle()
    if paused && cursor >= 0 { advancePending = false }
  }

  // Keep a single editable note per scene and ordered cast. Only local
  // preferences store its timestamp and text, never the image or its path.
  private var noteKey: String {
    let kind =
      index < Self.scenes.count
      ? "stage.\(Self.scenes[index].kind)" : "daily.\(index - Self.scenes.count)"
    return "review.\(kind)." + cast.map(\.id).joined(separator: ".")
  }
  private var activity: Int? {
    let daily = index - Self.scenes.count
    if daily < 0 { return Self.scenes[index].kind }
    return daily < Pet.actions.count ? Interaction.daily + daily : nil
  }
  override func becomeKey() {
    super.becomeKey()
    refreshMarks()
  }
  private func refreshMarks() {
    improve.isHidden = activity == nil
    hideRandom.isHidden = activity == nil
    guard let id = activity else { return }
    let base = Interaction.family(id)
    let label = Interaction.activities.first { $0.id == base }?.name ?? ""
    improve.title = Interaction.shared.marked(.improve).contains(id) ? "移出待改进  M" : "加入待改进  M"
    hideRandom.title = (Interaction.shared.marked(.hidden).contains(base) ? "恢复随机" : "隐藏并跳过随机") + " · " + label + "  H"
  }
  @objc private func toggleImprove() {
    guard let id = activity else { return }
    Interaction.shared.toggle(.improve, id)
    refreshMarks()
  }
  @objc private func toggleHidden() {
    guard let id = activity else { return }
    let base = Interaction.family(id)
    Interaction.shared.toggle(.hidden, base)
    if Interaction.shared.marked(.hidden).contains(base) { controller.hideActivity(base) }
    refreshMarks()
  }
  private func refreshNote() {
    let saved = prefs.dictionary(forKey: noteKey)
    note.title = saved == nil ? "备注…" : "编辑备注…"
    jumpToNote.isHidden = saved?["frame"] as? Int == nil
  }
  @objc private func editNote() {
    guard seekTarget == nil else { return }
    let wasPaused = paused
    paused = true
    advancePending = cursor < 0
    let key = noteKey
    let frame = max(0, frameNumber)
    let storedFrame = Int((Double(frame) * 30 / fps).rounded())
    let saved = prefs.dictionary(forKey: key)
    let alert = NSAlert()
    alert.messageText = caption.stringValue
    let previous = (saved?["frame"] as? Int).map { "上次标注在 " + stamp(reviewFrame($0)) + "。" } ?? ""
    alert.informativeText = previous + "保存时会将本地备注标在当前的 " + stamp(frame) + "，仅对应当前动画和角色组合。"
    let editor = NSTextField(frame: NSRect(x: 0, y: 0, width: 340, height: 26))
    editor.placeholderString = "记录需要调整的动作"
    editor.stringValue = saved?["text"] as? String ?? ""
    alert.accessoryView = editor
    alert.window.initialFirstResponder = editor
    alert.addButton(withTitle: "保存")
    alert.addButton(withTitle: "取消")
    if saved != nil { alert.addButton(withTitle: "删除").hasDestructiveAction = true }
    alert.beginSheetModal(for: self) { [weak self] response in
      let text = editor.stringValue.trimmingCharacters(in: .whitespacesAndNewlines)
      if response == .alertFirstButtonReturn && !text.isEmpty {
        prefs.set(["text": text, "frame": storedFrame], forKey: key)
      } else if response == .alertThirdButtonReturn {
        prefs.removeObject(forKey: key)
      }
      guard let self, !self.team.isEmpty else { return }
      self.refreshNote()
      self.paused = wasPaused
    }
  }

  private func shortcut(_ event: NSEvent) -> Bool {
    guard isKeyWindow, attachedSheet == nil else { return false }
    let flags = event.modifierFlags.intersection([.shift, .command, .control, .option])
    switch (flags, event.keyCode) {
    case (.command, 126), (.command, 125):
      if !event.isARepeat || event.timestamp >= repeatAfter {
        repeatAfter = event.timestamp + 0.6
        if event.keyCode == 126 { previous() } else { nextScene() }
      }
    case (.command, 15): if !event.isARepeat { replay() }
    case (.command, 13), ([], 53): close()
    case ([], 46): if !event.isARepeat { toggleImprove() }
    case ([], 4): if !event.isARepeat { toggleHidden() }
    case ([], 49): if !event.isARepeat { toggle() }
    case ([], 123):
      guard seekTarget == nil else { return true }
      paused = true
      advancePending = cursor < 0
      if cursor > 0 {
        cursor -= 1
        frameNumber -= 1
        canvas.image = frames[cursor]
      }
    case ([], 124):
      guard seekTarget == nil else { return true }
      paused = true
      advance()
    default: return false
    }
    return true
  }
  override func performKeyEquivalent(with event: NSEvent) -> Bool {
    shortcut(event) || super.performKeyEquivalent(with: event)
  }
  override func keyDown(with event: NSEvent) {
    if !shortcut(event) { super.keyDown(with: event) }
  }
}

func verifyAnimationReview() {
  let kinds = AnimationReview.scenes.map(\.kind)
  precondition(
    kinds.sorted() == Array(0..<37) + Array(100...114) + Array(118...124) + Array(127...130))
  precondition(AnimationReview.wrapped(-1) == AnimationReview.count - 1)
  precondition(AnimationReview.wrapped(AnimationReview.count) == 0)
  for n in Pet.actions.indices where DailyMotion(rawValue: n) == nil {
    precondition(!Pet.poses(n).isEmpty)
  }
}
