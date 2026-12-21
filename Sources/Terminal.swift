import Cocoa

private typealias Map = [String: Any]
// Only presentation uses these preferences. Never change the routing or deduplication keys.
struct AlertDisplay {
  static let layersKey = "showTerminalLayers"
  var showLayers = false
  var hideProject = false

  static var current: AlertDisplay {
    AlertDisplay(
      showLayers: prefs.bool(forKey: layersKey),
      hideProject: prefs.bool(forKey: "hideCLIProject"))
  }

  func name(_ source: String) -> String {
    if showLayers { return source }
    switch source {
    case "Rex": return "终端窗口"
    case "Herdr": return "终端面板"
    default: return source
    }
  }

  func failure(_ text: String) -> String {
    guard !showLayers else { return text }
    return text.replacingOccurrences(of: "承载 Herdr 的 Rex 分屏", with: "原终端分屏")
      .replacingOccurrences(
        of: " ?Herdr ?", with: "", options: [.regularExpression, .caseInsensitive]
      )
      .replacingOccurrences(
        of: " ?Rex ?", with: "终端", options: [.regularExpression, .caseInsensitive])
  }
}

struct Signal {
  let source: String, target: String
  var state: String
  var message: String {
    switch state {
    case "done": return source == ClaudeSource.cli ? "本轮已结束，点击查看" : "做好啦，来看看吧"
    case "blocked": return "等你来确认一下"
    case "error": return "任务出错了，来看看吧"
    case "notice": return "有一条新提醒"
    default: return "正在忙"
    }
  }
  var petIndex: Int { source == "Rex" || source == ClaudeSource.cli ? 0 : 1 }
  var key: String { source + "." + target }
  var session: String? = nil
  var claudePID: Int32? = nil
  var started: Int64? = nil
  var rexBlock: String? = nil
  var project: String? = nil
  var conversation: String? = nil
  var nested = false
  var herdrPane: NestedPane? = nil
  var aliases: Set<String> {
    guard source == ClaudeSource.cli else { return [] }
    var result = Set<String>()
    if let block = rexBlock { result.insert("Rex." + block) }
    if let pane = herdrPane?.defaultPane { result.insert("Herdr." + pane) }
    return result
  }
  func heading(_ display: AlertDisplay, retry: Bool = false) -> String {
    if !isClaude {
      let action = retry ? "点击重试" : (target.isEmpty ? "测试提醒" : "打开会话 ↗")
      return display.name(source) + " · " + action
    }
    let suffix = String(target.suffix(4)).uppercased() + " ↗"
    if source == ClaudeSource.gui { return source + " · " + suffix }
    let host =
      nested ? (rexBlock == nil ? "Herdr" : "Rex › Herdr") : (rexBlock == nil ? nil : "Rex")
    let label = display.showLayers && host == nil ? source : "Claude"
    var visibleProject = display.hideProject ? nil : project
    if !display.showLayers, let name = visibleProject,
      name.range(of: #"(?i)(?<![a-z0-9])(rex|herdr)(?![a-z0-9])"#, options: .regularExpression)
        != nil
    {
      visibleProject = nil
    }
    return [label, display.showLayers ? host : nil, visibleProject, suffix]
      .compactMap { $0 }.joined(separator: " · ")
  }
  var isClaude: Bool { source == ClaudeSource.cli || source == ClaudeSource.gui }
  let token = UUID()
}
struct EventDecoder {
  private var previous: [String: (String, Int64?)] = [:]
  private var ready = false
  mutating func clear() {
    previous.removeAll()
    ready = false
  }
  func rex(_ line: Data) -> Signal? {
    guard let obj = try? JSONSerialization.jsonObject(with: line) as? Map,
      let packet = obj["payload"] as? Map
    else { return nil }
    let event = (packet["event"] as? Map) ?? obj
    guard let block = event["payload"] as? Map, let id = block["block_id"] as? String,
      id.range(of: "^block:[a-zA-Z0-9-]+$", options: .regularExpression) != nil,
      let name = block["name"] as? String
    else { return nil }
    let body = block["payload"] as? Map ?? [:]
    var state: String
    switch name {
    case "desktop_notification", "bell": state = "notice"
    case "program_status_changed":
      guard let record = body["record"] as? Map, let s = record["state"] as? String,
        ["done", "error", "blocked", "working", "idle"].contains(s)
      else { return nil }
      state = s
    default: return nil
    }
    return Signal(source: "Rex", target: id, state: state, session: packet["session_id"] as? String)
  }
  mutating func herdr(_ data: Data) -> [Signal] {
    guard let obj = try? JSONSerialization.jsonObject(with: data) as? Map,
      let agents = ((obj["result"] as? Map) ?? obj)["agents"] as? [Map]
    else { return [] }
    var current: [String: (String, Int64?)] = [:]
    var changes = [Signal]()
    for agent in agents {
      guard let pane = agent["pane_id"] as? String,
        pane.range(of: "^w[0-9]+:p[0-9]+$", options: .regularExpression) != nil,
        let status = agent["agent_status"] as? String
      else { continue }
      let seq = (agent["completion_seq"] as? NSNumber)?.int64Value
      let prior = previous[pane]
      current[pane] = (status, seq)
      guard ready else { continue }
      let finished =
        seq != nil && prior != nil && prior?.1 != seq && (status == "idle" || status == "done")
      if finished
        || (status != prior?.0 && ["working", "blocked", "done", "idle"].contains(status))
      {
        changes.append(Signal(source: "Herdr", target: pane, state: finished ? "done" : status))
      }
    }
    previous = current
    ready = true
    return changes
  }
}
private func command(_ name: String) -> URL? {
  for path in [
    "/opt/homebrew/bin/", "/usr/local/bin/", fm.homeDirectoryForCurrentUser.path + "/.local/bin/",
    "/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/",
  ] {
    if fm.isExecutableFile(atPath: path + name) { return URL(fileURLWithPath: path + name) }
  }
  return nil
}
private func cli(_ source: String, _ args: [String]) -> Process? {
  guard let path = command(source.lowercased()) else { return nil }
  let p = Process()
  p.executableURL = path
  p.arguments = args
  p.standardInput = FileHandle.nullDevice
  p.standardError = FileHandle.nullDevice
  p.standardOutput = FileHandle.nullDevice
  return p
}
final class Bubble: NSView {
  let title = NSTextField(labelWithString: "")
  let line = NSTextField(labelWithString: "")
  var open: (() -> Void)?
  var close: (() -> Void)?
  var cycle: (() -> Void)?
  let more = NSButton(title: "", target: nil, action: nil)
  init() {
    super.init(frame: NSRect(x: 0, y: 0, width: 356, height: 76))
    wantsLayer = true
    layer?.cornerRadius = 19
    layer?.borderWidth = 1
    layer?.borderColor = NSColor.white.withAlphaComponent(0.75).cgColor
    for l in [title, line] {
      addSubview(l)
      l.isSelectable = false
    }
    title.font = .systemFont(ofSize: 12, weight: .semibold)
    line.font = .systemFont(ofSize: 15, weight: .semibold)
    line.textColor = NSColor(srgbRed: 0.12, green: 0.18, blue: 0.18, alpha: 1)
    title.frame = NSRect(x: 17, y: 41, width: 251, height: 19)
    title.lineBreakMode = .byTruncatingMiddle
    line.frame = NSRect(x: 17, y: 12, width: 322, height: 24)
    let b = NSButton(
      image: NSImage(systemSymbolName: "xmark.circle.fill", accessibilityDescription: "关闭提醒")!,
      target: self, action: #selector(dismiss))
    b.contentTintColor = NSColor.darkGray
    b.isBordered = false
    b.frame = NSRect(x: 319, y: 37, width: 27, height: 27)
    addSubview(b)
    more.frame = NSRect(x: 266, y: 38, width: 53, height: 25)
    more.isBordered = false
    more.target = self
    more.action = #selector(nextAlert)
    more.font = .systemFont(ofSize: 12, weight: .medium)
    more.contentTintColor = .darkGray
    more.toolTip = "下一条提醒"
    addSubview(more)
    // Give the text area an explicit press action for VoiceOver as well as mouse input.
    let jump = NSButton(title: "打开提醒会话", target: self, action: #selector(openAlert))
    jump.isTransparent = true
    jump.setAccessibilityLabel("打开提醒会话")
    jump.frame = NSRect(x: 4, y: 4, width: 348, height: 33)
    addSubview(jump)
  }
  required init?(coder: NSCoder) { fatalError() }
  private var failure: String?
  func refreshDisplay(_ event: Signal) {
    let display = AlertDisplay.current
    title.stringValue = event.heading(display, retry: failure != nil)
    title.toolTip = title.stringValue
    if let failure { line.stringValue = display.failure(failure) }
  }
  func showFailure(_ text: String, for event: Signal) {
    failure = text
    refreshDisplay(event)
  }
  func opening(_ event: Signal) {
    failure = nil
    refreshDisplay(event)
    line.stringValue = "正在打开会话…"
  }
  func update(_ event: Signal) {
    let ok = event.state == "done" || event.state == "notice"
    layer?.backgroundColor =
      (ok
      ? NSColor(srgbRed: 0.88, green: 0.98, blue: 0.93, alpha: 1)
      : NSColor(srgbRed: 1, green: 0.93, blue: 0.84, alpha: 1)).cgColor
    title.textColor =
      ok
      ? NSColor(srgbRed: 0.07, green: 0.38, blue: 0.29, alpha: 1)
      : NSColor(srgbRed: 0.61, green: 0.28, blue: 0.08, alpha: 1)
    failure = nil
    refreshDisplay(event)
    line.stringValue = event.message
  }
  override func hitTest(_ point: NSPoint) -> NSView? {
    guard let hit = super.hitTest(point) else { return nil }
    return hit is NSButton ? hit : self
  }
  override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
  override func mouseDown(with event: NSEvent) { open?() }
  @objc func openAlert() { open?() }
  @objc func nextAlert() { cycle?() }
  @objc func dismiss() { close?() }
}
final class TerminalAlerts {
  var showing: Bool { panel.isVisible }
  var occupied: NSRect? { showing ? panel.frame : nil }
  private var rex: Process?, herdr: Process?
  private var poll: Timer?
  private let claude = ClaudeWatcher()
  private var claudePoll: Timer?
  private var lastClaudeAlias = [String: Double]()
  private var decoder = EventDecoder()
  private var pending = [Signal]()
  private var recent: [String: (String, Double)] = [:]
  private var current: Signal?
  private var busy = false
  var hasAlerts: Bool { current != nil || busy }
  private func count() {
    bubble.more.isHidden = pending.isEmpty
    bubble.more.title = "+" + String(pending.count) + " ›"
  }
  private let bubble = Bubble()
  private let panel = NSPanel(
    contentRect: NSRect(x: 0, y: 0, width: 356, height: 76),
    styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
  private var last: Signal?
  private var backoff = 0.0
  init() {
    panel.contentView = bubble
    panel.backgroundColor = .clear
    panel.isOpaque = false
    panel.isReleasedWhenClosed = false
    panel.hidesOnDeactivate = false
    panel.level = .statusBar
    panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
    bubble.close = { [weak self] in self?.dismiss() }
    bubble.cycle = { [weak self] in
      guard let self, let e = self.current, !self.pending.isEmpty else { return }
      self.pending.append(e)
      self.dismiss()
    }
    bubble.open = { [weak self] in
      guard let self = self, let e = self.current else { return }
      if e.target.isEmpty { self.dismiss() } else { self.focus(e) }
    }
  }
  func start() {
    sync()
    let watch = Timer.scheduledTimer(withTimeInterval: 0.7, repeats: true) { [weak self] _ in
      self?.claude.poll { [weak self] e in self?.receive(e) }
    }
    watch.tolerance = 0.1
    claudePoll = watch
    watch.fire()
    poll = Timer.scheduledTimer(withTimeInterval: 3, repeats: true) { [weak self] _ in self?.sync()
    }
  }
  func stop() {
    poll?.invalidate()
    claudePoll?.invalidate()
    for p in [rex, herdr] { if let p = p, p.isRunning { p.terminate() } }
    rex = nil
    herdr = nil
  }
  private func sync() {
    if prefs.bool(forKey: "rexAlerts") {
      if rex == nil && ProcessInfo.processInfo.systemUptime > backoff { startRex() }
    } else if let p = rex {
      rex = nil
      if p.isRunning { p.terminate() }
    }
    if prefs.bool(forKey: "herdrAlerts") {
      if herdr == nil { readHerdr() }
    } else {
      decoder.clear()
      if let p = herdr {
        herdr = nil
        if p.isRunning { p.terminate() }
      }
    }
  }
  private func startRex() {
    backoff = ProcessInfo.processInfo.systemUptime + 12
    guard let p = cli("Rex", ["events", "--all", "--json", "--autostart=false"]) else { return }
    let pipe = Pipe()
    p.standardOutput = pipe
    do { try p.run() } catch { return }
    rex = p
    DispatchQueue.global(qos: .utility).async {
      var buffer = Data()
      let parser = EventDecoder()
      var dropping = false
      while true {
        let chunk = pipe.fileHandleForReading.availableData
        if chunk.isEmpty { break }
        buffer.append(chunk)
        while let idx = buffer.firstIndex(of: 10) {
          let row = buffer.prefix(upTo: idx)
          if !dropping && row.count < 262144
            && (row.range(of: Data("program_status_changed".utf8)) != nil
              || row.range(of: Data("desktop_notification".utf8)) != nil
              || row.range(of: Data("bell".utf8)) != nil),
            let e = parser.rex(row)
          {
            DispatchQueue.main.async { if self.rex === p { self.receive(e) } }
          }
          buffer.removeSubrange(...idx)
          dropping = false
        }
        if buffer.count > 262144 {
          buffer.removeAll()
          dropping = true
        }
      }
      DispatchQueue.main.async { if self.rex === p { self.rex = nil } }
    }
  }
  private func readHerdr() {
    let sock = home.appendingPathComponent(".config/herdr/herdr.sock")
    guard (try? fm.attributesOfItem(atPath: sock.path)[.type] as? FileAttributeType) == .typeSocket
    else {
      decoder.clear()
      return
    }
    guard let p = cli("Herdr", ["agent", "list"]) else { return }
    let pipe = Pipe()
    p.standardOutput = pipe
    do { try p.run() } catch { return }
    herdr = p
    DispatchQueue.main.asyncAfter(deadline: .now() + 2) { if p.isRunning { p.terminate() } }
    DispatchQueue.global(qos: .utility).async {
      let data = pipe.fileHandleForReading.readDataToEndOfFile()
      p.waitUntilExit()
      DispatchQueue.main.async {
        guard self.herdr === p else { return }
        self.herdr = nil
        if p.terminationStatus == 0 {
          for e in self.decoder.herdr(data) { self.receive(e) }
        }
      }
    }
  }
  private func receive(_ incoming: Signal) {
    if !incoming.isClaude { controller.sessions.record(incoming) }
    var e = incoming
    let now = ProcessInfo.processInfo.systemUptime
    recent = recent.filter { now - $0.value.1 < 60 }
    lastClaudeAlias = lastClaudeAlias.filter { now - $0.value < 4 }
    if e.state != "error", lastClaudeAlias[e.key] != nil { return }
    if e.source == "Rex" && e.state == "error" {
      if var item = current, item.rexBlock == e.target, !item.nested {
        item.state = "error"
        current = item
        bubble.update(item)
        return
      }
      if let i = pending.firstIndex(where: { $0.rexBlock == e.target && !$0.nested }) {
        pending[i].state = "error"
        return
      }
    }
    let previous = recent[e.key]
    if e.state == "working" || e.state == "idle" {
      if e.state == "working", previous?.0 != "working", let pet = preferred(e), !pet.nap {
        pet.performAction(6)
      }
      return
    }
    if let previous, now - previous.1 < 2 && (previous.0 == e.state || e.state == "notice") {
      return
    }
    recent[e.key] = (e.state, now)
    let aliases = e.aliases
    if !aliases.isEmpty {
      if !e.nested, let block = e.rexBlock,
        e.state == "done" && recent["Rex." + block]?.0 == "error",
        now - (recent["Rex." + block]?.1 ?? 0) < 4
      {
        e.state = "error"
      }
      for key in aliases { lastClaudeAlias[key] = now }
      func duplicate(_ other: Signal) -> Bool {
        guard aliases.contains(other.key) else { return false }
        // Other agents can share the same outer Rex block. Keep older alerts and errors.
        if e.nested && other.source == "Rex" {
          return other.state != "error" && now - (recent[other.key]?.1 ?? 0) < 4
        }
        return true
      }
      pending.removeAll { duplicate($0) }
      count()
      if let active = current, duplicate(active) {
        pending.removeAll { $0.key == e.key }
        count()
        current = e
        last = e
        bubble.update(e)
        return
      }
    }
    if !e.target.isEmpty { last = e }
    if current?.key == e.key {
      current = e
      bubble.update(e)
      return
    }
    if let i = pending.firstIndex(where: { $0.key == e.key }) {
      pending[i] = e
    } else {
      pending.append(e)
    }
    if current == nil { presentNext() } else { count() }
  }
  private func preferred(_ e: Signal) -> Pet? {
    let pets = controller.pets
    return pets.indices.contains(e.petIndex) ? pets[e.petIndex] : pets.first
  }
  private func presentNext() {
    guard !pending.isEmpty else { return }
    let e = pending.removeFirst()
    current = e
    guard let preferred = preferred(e) else { return }
    count()
    let pet =
      preferred.visible ? preferred : (controller.pets.first(where: { $0.visible }) ?? preferred)
    if !pet.nap { pet.performAction(e.state == "done" ? 7 : e.state == "error" ? 8 : 0) }
    bubble.update(e)
    let screen = pet.boundsOnScreen
    let f = pet.panel.frame
    let x = min(
      screen.maxX - panel.frame.width - 8, max(screen.minX + 8, f.midX - panel.frame.width / 2))
    let y = pet.visible ? (f.maxY + 88 < screen.maxY ? f.maxY + 4 : f.minY - 82) : screen.maxY - 86
    panel.setFrameOrigin(NSPoint(x: x, y: y))
    panel.orderFrontRegardless()
  }
  private func dismiss() {
    current = nil
    if pending.isEmpty { panel.orderOut(nil) } else { presentNext() }
  }
  private func focus(_ e: Signal) {
    guard !e.target.isEmpty, !busy else { return }
    busy = true
    if current?.token == e.token { bubble.opening(e) }
    let owner = e.source == ClaudeSource.cli ? "Rex" : e.source
    let apps = NSWorkspace.shared.runningApplications.filter { $0.localizedName == owner }
    if e.source == "Rex" || (e.source == ClaudeSource.cli && e.rexBlock != nil) {
      NSApp.activate(ignoringOtherApps: true)
      apps.first?.activate(options: [])
    }
    let pids = Set(apps.map { $0.processIdentifier })
    DispatchQueue.global(qos: .userInitiated).async {
      let result = route(e, pids: pids)
      DispatchQueue.main.async {
        self.busy = false
        var failure = result.failure
        if failure == nil {
          let app =
            result.pid.flatMap { NSRunningApplication(processIdentifier: $0) }
            ?? (e.isClaude ? nil : apps.first)
          if let app {
            if !app.activate(options: []) && !app.isActive { failure = "无法前置窗口，点击重试" }
          } else if result.pid != nil || e.source == "Rex" {
            failure = "请打开 Rex 后点击重试"
          }
        }
        if self.current?.token == e.token {
          if let failure {
            self.bubble.showFailure(failure, for: e)
          } else {
            self.dismiss()
          }
        } else if let failure, self.current == nil {
          alert("未能跳转", AlertDisplay.current.failure(failure))
        }
      }
    }
  }
  func addMenu(_ menu: NSMenu) {
    for (source, key) in [
      (ClaudeSource.cli, ClaudeSource.cliKey), (ClaudeSource.gui, ClaudeSource.guiKey),
    ] {
      let enabled = prefs.bool(forKey: key)
      menu.addItem(
        Item(source + " 桌宠提醒", enabled) {
          prefs.set(!enabled, forKey: key)
          if enabled {
            self.pending.removeAll { $0.source == source }
            self.count()
            if self.last?.source == source { self.last = nil }
            if source == ClaudeSource.cli { self.lastClaudeAlias.removeAll() }
            if self.current?.source == source { self.dismiss() }
          }
        })
    }
    let display = AlertDisplay.current
    menu.addItem(
      Item("显示终端层级", display.showLayers) {
        prefs.set(!display.showLayers, forKey: AlertDisplay.layersKey)
        if let event = self.current { self.bubble.refreshDisplay(event) }
      })
    let hidden = display.hideProject
    menu.addItem(
      Item("Claude CLI 提醒显示项目名", !hidden) {
        prefs.set(!hidden, forKey: "hideCLIProject")
        if let event = self.current { self.bubble.refreshDisplay(event) }
      })
    for source in ["Rex", "Herdr"] {
      let key = source.lowercased() + "Alerts"
      let enabled = prefs.bool(forKey: key)
      let active =
        source == "Rex"
        ? rex?.isRunning == true
        : fm.fileExists(atPath: home.appendingPathComponent(".config/herdr/herdr.sock").path)
      menu.addItem(
        Item(display.name(source) + " 桌宠提醒" + (enabled && !active ? "（等待连接）" : ""), enabled) {
          prefs.set(!enabled, forKey: key)
          if enabled {
            self.pending.removeAll { $0.source == source }
            self.count()
            if self.last?.source == source { self.last = nil }
            if self.current?.source == source { self.dismiss() }
          }
          self.sync()
        })
    }
    menu.addItem(
      Item("试一下提醒") {
        self.receive(Signal(source: "Rex", target: "", state: "done"))
        self.receive(Signal(source: "Herdr", target: "", state: "blocked"))
      })
    if current != nil {
      menu.addItem(
        Item("清空提醒（" + String(pending.count + 1) + "）") {
          self.pending.removeAll()
          self.dismiss()
        })
    }
    if let e = last {
      let title =
        !display.showLayers && !e.isClaude ? "返回最近的会话" : "返回最近的 " + display.name(e.source) + " 面板"
      menu.addItem(Item(title) { self.focus(e) })
    }
  }
}

struct RouteResult {
  var pid: pid_t?
  var failure: String?
}

func request(_ app: String, _ args: [String]) -> Data? {
  guard
    let p = cli(
      app,
      args
        + (app == "Rex"
          ? ["--autostart=false"]
            + (args.contains(where: { $0.hasPrefix("--timeout=") }) ? [] : ["--timeout=8s"]) : []))
  else {
    return nil
  }
  let pipe = Pipe()
  p.standardOutput = pipe
  do { try p.run() } catch { return nil }
  DispatchQueue.global().asyncAfter(deadline: .now() + 10) { if p.isRunning { p.terminate() } }
  let data = pipe.fileHandleForReading.readDataToEndOfFile()
  p.waitUntilExit()
  return p.terminationStatus == 0 ? data : nil
}
private func rexJSON(_ args: [String]) -> Map? {
  guard let data = request("Rex", args + ["--json"]) else { return nil }
  return try? JSONSerialization.jsonObject(with: data) as? Map
}
func isFocused(_ info: [String: Any], _ session: String, _ window: String, _ block: String) -> Bool
{
  guard info["session_id"] as? String == session, info["active_window_id"] as? String == window,
    let windows = info["windows"] as? [[String: Any]]
  else { return false }
  return windows.contains {
    $0["window_id"] as? String == window && $0["focused_block_id"] as? String == block
  }
}
func route(_ e: Signal, pids: Set<pid_t>) -> RouteResult {
  if e.source == ClaudeSource.gui { return openMagpie(e) }
  if e.source == ClaudeSource.cli {
    if let pid = e.claudePID, let server = HerdrHost.ancestor(of: pid) {
      return focusNested(e, pids: pids, server: server)
    }
    if e.nested { return RouteResult(failure: "原 Herdr 会话已结束") }
    guard let block = resolveCLI(e) else { return focusTerminal(e) }
    guard let pid = e.claudePID, let process = ClaudeStore().process(pid),
      process.sessionId == e.target, process.startedAt == e.started, rexHas(pid, in: block)
    else { return RouteResult(failure: "原 CLI 会话已结束") }
    return route(Signal(source: "Rex", target: block, state: e.state), pids: pids)
  }
  let missing = RouteResult(failure: "原面板不可用，点击重试")
  if e.source == "Herdr" {
    return request("Herdr", ["agent", "focus", e.target]) == nil ? missing : RouteResult()
  }
  // Resolve live ownership again. A block can move between the event and click.
  guard let info = rexJSON(["block", "inspect", e.target]),
    let block = info["block"] as? Map, block["block_id"] as? String == e.target,
    let session = info["session_id"] as? String, session.hasPrefix("session:"),
    let window = block["window_id"] as? String, window.hasPrefix("window:")
  else { return missing }
  let clients = rexJSON(["client", "ls"])?["clients"] as? [Map] ?? []
  let local = clients.filter { c in
    guard let app = c["info"] as? Map, app["kind"] as? String == "app",
      app["platform"] as? String == "macos",
      let peer = c["principal"] as? Map, peer["transport"] as? String == "unix",
      let pid = peer["pid"] as? NSNumber
    else { return false }
    return pids.contains(pid.int32Value)
  }
  guard
    let client = local.first(where: { ($0["session_ids"] as? [String])?.contains(session) == true })
      ?? local.first,
    let id = client["client_id"] as? String, id.hasPrefix("client:"),
    let pid = (client["principal"] as? Map)?["pid"] as? NSNumber
  else { return RouteResult(failure: "请打开 Rex 后点击重试") }
  guard
    request(
      "Rex", ["-C", id, "do", "session.select", "session_id=" + session, "window_id=" + window])
      != nil
  else { return RouteResult(failure: "请检查 Rex 远程控制设置") }
  for delay in [0.08, 0.25, 0.5] {
    Thread.sleep(forTimeInterval: delay)
    guard request("Rex", ["block", "focus", "-s", session, "-w", window, e.target]) != nil else {
      return missing
    }
    if let status = rexJSON(["session", "inspect", session]),
      isFocused(status, session, window, e.target)
    {
      return RouteResult(pid: pid.int32Value)
    }
  }
  return RouteResult(failure: "未能定位分屏，点击重试")
}
