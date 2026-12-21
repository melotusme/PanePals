import Cocoa

// Read only local session metadata. No hooks, transcript parsing or credential files.
enum ClaudeSource {
  static let cli = "Claude CLI"
  static let gui = "Claude Magpie"
  static let cliKey = "claudeCLIAlerts"
  static let guiKey = "claudeMagpieAlerts"
  static func enabled(_ source: String) -> Bool {
    prefs.bool(forKey: source == cli ? cliKey : guiKey)
  }
}

struct ClaudeProcess: Decodable {
  let pid: Int32
  let sessionId: String
  let entrypoint: String
  let kind: String?
  let startedAt: Int64
  let statusUpdatedAt: Int64?
  let status: String?
  let hostSessionId: String?
  var name: String? = nil
  var cwd: String? = nil
  var project: String? {
    guard let cwd, cwd.hasPrefix("/"), cwd != home.path,
      let leaf = cwd.split(separator: "/").last, leaf != ".", leaf != ".."
    else { return nil }
    let clean = leaf.filter { ch in
      !ch.unicodeScalars.contains {
        CharacterSet.controlCharacters.contains($0) || CharacterSet.newlines.contains($0)
      }
    }
    return clean.isEmpty ? nil : String(clean.prefix(60))
  }
  var valid: Bool {
    pid > 1 && UUID(uuidString: sessionId) != nil && startedAt > 0
  }
  var live: Bool {
    guard valid else { return false }
    var proc = proc_bsdinfo()
    let size = Int32(MemoryLayout.size(ofValue: proc))
    // Stale files can outlive a crashed CLI and PIDs can be recycled.
    guard proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &proc, size) == size,
      proc.pbi_uid == getuid(), proc.pbi_start_tvsec > 0
    else { return false }
    return Int64(proc.pbi_start_tvsec) <= startedAt / 1000
  }
  var state: String? {
    switch status {
    case "busy", "running", "working": return "working"
    case "waiting", "blocked", "needs_input", "waiting_for_input", "waiting_for_permission":
      return "blocked"
    case "idle", "done": return "done"
    case "error", "failed": return "error"
    default: return nil
    }
  }
  func change(from previous: ClaudeProcess?) -> String? {
    guard let state else { return nil }
    guard let previous, previous.startedAt == startedAt, previous.sessionId == sessionId else {
      return state == "done" ? nil : state
    }
    if previous.state != state { return state }
    // A fast turn can return to idle between two polls. Renames change updatedAt only.
    if state == "done", let stamp = statusUpdatedAt, let prior = previous.statusUpdatedAt,
      stamp > prior
    {
      return state
    }
    return nil
  }
}

struct MagpieRecord: Decodable {
  var title: String? = nil
  let sessionId: String
  let cliSessionId: String?
  let isArchived: Bool?
  let lastFocusedAt: Int64?
  let latestUserFrameAt: Int64?
  let lastTurnEdgeAt: Int64?
  let errorAt: Int64?
  let interruptedAwaitingPerson: Bool?
  static func valid(_ id: String) -> Bool {
    id.wholeMatch(of: /local_[a-zA-Z0-9-]{1,64}/) != nil
  }
  func transition(from previous: MagpieRecord?, since start: Int64) -> String? {
    guard isArchived != true, Self.valid(sessionId) else { return nil }
    let prompt = latestUserFrameAt ?? 0
    let edge = lastTurnEdgeAt ?? 0
    let failure = errorAt ?? 0
    if failure > max(start, previous?.errorAt ?? 0) && failure >= prompt && failure >= edge - 1000 {
      return "error"
    }
    if interruptedAwaitingPerson == true, previous?.interruptedAwaitingPerson != true {
      return "blocked"
    }
    if edge > max(start, previous?.lastTurnEdgeAt ?? 0) && edge >= prompt {
      if failure >= prompt && failure > 0 && failure >= edge - 1000 { return "error" }
      return "done"
    }
    if prompt > max(start, previous?.latestUserFrameAt ?? 0) && prompt > edge { return "working" }
    return nil
  }
}

private func metadata<T: Decodable>(_ url: URL, _ type: T.Type, limit: Int) -> T? {
  guard let attrs = try? fm.attributesOfItem(atPath: url.path),
    attrs[.type] as? FileAttributeType == .typeRegular,
    (attrs[.ownerAccountID] as? NSNumber)?.uint32Value == getuid(),
    let n = attrs[.size] as? Int, n > 0, n <= limit,
    let bytes = try? Data(contentsOf: url, options: .mappedIfSafe)
  else { return nil }
  return try? JSONDecoder().decode(type, from: bytes)
}

struct ClaudeStore {
  let cli: URL
  let gui: URL
  let desktop: URL
  init(root: URL = home) {
    let override = ProcessInfo.processInfo.environment["CLAUDE_CONFIG_DIR"]
    if root == home, let override, override.hasPrefix("/") {
      cli = URL(fileURLWithPath: override).appendingPathComponent("sessions")
    } else {
      cli = root.appendingPathComponent(".claude/sessions")
    }
    gui = root.appendingPathComponent(".claude-magpie-desktop/sessions")
    desktop = root.appendingPathComponent(
      "Library/Application Support/Claude-Magpie-3p/claude-code-sessions")
  }
  func process(_ pid: Int32, guiMode: Bool = false) -> ClaudeProcess? {
    let dir = guiMode ? gui : cli
    guard pid > 1,
      let item = metadata(
        dir.appendingPathComponent("\(pid).json"), ClaudeProcess.self, limit: 65536),
      item.pid == pid, item.live
    else { return nil }
    if guiMode {
      guard item.entrypoint.hasPrefix("claude-desktop"),
        MagpieRecord.valid(item.hostSessionId ?? "")
      else { return nil }
    } else if item.entrypoint != "cli" || item.kind != "interactive" {
      return nil
    }
    return item
  }
  func processes(guiMode: Bool) -> [ClaudeProcess] {
    let dir = guiMode ? gui : cli
    return ((try? fm.contentsOfDirectory(atPath: dir.path)) ?? []).compactMap { file in
      guard file.hasSuffix(".json"), let pid = Int32(file.dropLast(5)), pid > 1 else { return nil }
      return process(pid, guiMode: guiMode)
    }
  }
  func records() -> [URL] {
    guard
      let files = fm.enumerator(
        at: desktop, includingPropertiesForKeys: [.isDirectoryKey], options: [.skipsHiddenFiles])
    else { return [] }
    var urls = [URL]()
    for case let file as URL in files {
      if files.level >= 3 { files.skipDescendants() }
      if file.pathExtension == "json"
        && MagpieRecord.valid(file.deletingPathExtension().lastPathComponent)
      {
        urls.append(file)
      }
    }
    return urls
  }
  func record(_ file: URL) -> MagpieRecord? {
    guard let item = metadata(file, MagpieRecord.self, limit: 8 << 20),
      item.sessionId + ".json" == file.lastPathComponent
    else { return nil }
    return item
  }
  func locate(_ id: String) -> URL? {
    guard MagpieRecord.valid(id) else { return nil }
    let matches = records().filter { $0.lastPathComponent == id + ".json" }
    guard matches.count == 1, let file = matches.first, let item = record(file),
      item.isArchived != true
    else { return nil }
    return file
  }
}

// A single utility queue owns the baseline and caches. Never replay pre-existing idle sessions.
final class ClaudeWatcher {
  let store: ClaudeStore
  private var previous = [Int32: ClaudeProcess]()
  private var priorFiles = [URL: (Date, MagpieRecord)]()
  private var start: Int64?
  private var readCLI = false
  private var readGUI = false
  private var rexCache = [Int32: String]()
  private let queue = DispatchQueue(label: "PanePals.Claude", qos: .utility)
  private var pending = false
  init(store: ClaudeStore = ClaudeStore()) { self.store = store }
  func poll(_ emit: @escaping (Signal) -> Void) {
    guard !pending else { return }
    let collect = prefs.bool(forKey: "sessionTracking")
    let cli = collect || ClaudeSource.enabled(ClaudeSource.cli)
    let gui = collect || ClaudeSource.enabled(ClaudeSource.gui)
    if !cli && !gui && !readCLI && !readGUI { return }
    pending = true
    queue.async {
      let changes = self.scan(cli: cli, gui: gui)
      DispatchQueue.main.async {
        self.pending = false
        for change in changes {
          controller.sessions.record(change)
          if ClaudeSource.enabled(change.source) { emit(change) }
        }
      }
    }
  }
  func scan(cli: Bool, gui: Bool) -> [Signal] {
    var changes = [Signal]()
    let now = Int64(Date().timeIntervalSince1970 * 1000)
    if !gui {
      start = nil
      priorFiles.removeAll()
    }
    if !cli { rexCache.removeAll() }
    var processes = [ClaudeProcess]()
    if gui {
      processes += store.processes(guiMode: true)
      var fresh = [URL: (Date, MagpieRecord)]()
      for file in store.records() {
        guard
          let time = try? file.resourceValues(forKeys: [.contentModificationDateKey])
            .contentModificationDate
        else { continue }
        let old = priorFiles[file]
        if let old, old.0 == time {
          fresh[file] = old
          continue
        }
        guard let item = store.record(file) else {
          if let old { fresh[file] = old }
          continue
        }
        fresh[file] = (time, item)
        if let start, let state = item.transition(from: old?.1, since: start) {
          changes.append(
            Signal(
              source: ClaudeSource.gui, target: item.sessionId, state: state,
              session: item.cliSessionId, conversation: item.title))
        }
      }
      priorFiles = fresh
      if start == nil { start = now }
    }
    if cli { processes += store.processes(guiMode: false) }
    var current = [Int32: ClaudeProcess]()
    for process in processes {
      let old = previous[process.pid]
      current[process.pid] = process
      guard let state = process.change(from: old) else { continue }
      if let id = process.hostSessionId, process.entrypoint.hasPrefix("claude-desktop") {
        // Desktop turn metadata distinguishes a failed turn from an idle CLI.
        if readGUI && (state == "blocked" || state == "working")
          && !changes.contains(where: { $0.target == id })
        {
          changes.append(
            Signal(source: ClaudeSource.gui, target: id, state: state, session: process.sessionId, conversation: process.name))
        }
      } else if readCLI {
        changes.append(
          Signal(
            source: ClaudeSource.cli, target: process.sessionId, state: state,
            session: process.sessionId, claudePID: process.pid, started: process.startedAt,
            project: process.project, conversation: process.name))
      }
    }
    readCLI = cli
    readGUI = gui
    var hosts = [Int32: HerdrHost]()
    var direct = Set<Int32>()
    var clients = Set<Int32>()
    for i in changes.indices {
      guard let pid = changes[i].claudePID else { continue }
      guard let server = HerdrHost.ancestor(of: pid) else {
        direct.insert(pid)
        continue
      }
      changes[i].nested = true
      if changes[i].state == "working" { continue }
      if hosts[server] == nil { hosts[server] = HerdrHost.discover(server: server) }
      guard let host = hosts[server] else { continue }
      if host.clients.count == 1 { clients.formUnion(host.clients) }
      if let pane = host.pane(for: pid) {
        changes[i].herdrPane = NestedPane(session: host.session, pane: pane)
      }
    }
    rexCache = rexCache.filter {
      current[$0.key]?.startedAt == previous[$0.key]?.startedAt && current[$0.key] != nil
    }
    let blocks = rexBlocks(for: direct.subtracting(rexCache.keys).union(clients))
    rexCache.merge(blocks.filter { direct.contains($0.key) }) { _, new in new }
    for i in changes.indices {
      guard let pid = changes[i].claudePID else { continue }
      if !changes[i].nested {
        changes[i].rexBlock = rexCache[pid]
      } else if let server = HerdrHost.ancestor(of: pid), let host = hosts[server],
        host.clients.count == 1, let client = host.clients.first
      {
        changes[i].rexBlock = blocks[client]
      }
    }
    previous = current
    return changes
  }
}

private struct TerminalProcesses: Decodable {
  struct ProcessID: Decodable { let pid: Int32? }
  let foreground: ProcessID?
  let child: ProcessID?
  let ancestors: [ProcessID]?
  var pids: Set<Int32> {
    Set(([foreground, child] + (ancestors ?? []).map { Optional($0) }).compactMap { $0?.pid })
  }
}
func rexHas(_ pid: Int32, in block: String) -> Bool {
  guard block.wholeMatch(of: /block:[A-Za-z0-9-]+/) != nil,
    let data = request("Rex", ["block", "call", "process", "-b", block, "--timeout=1s"]),
    let processes = try? JSONDecoder().decode(TerminalProcesses.self, from: data)
  else { return false }
  return processes.pids.contains(pid)
}
func rexBlocks(for pids: Set<Int32>) -> [Int32: String] {
  guard !pids.isEmpty, let data = request("Rex", ["block", "ls", "-A", "-q", "--short=false"]),
    let list = String(data: data, encoding: .utf8)
  else { return [:] }
  var result = [Int32: String]()
  let stop = ProcessInfo.processInfo.systemUptime + 4
  for block in list.split(separator: "\n").map(String.init)
  where block.wholeMatch(of: /block:[A-Za-z0-9-]+/) != nil {
    if result.count == pids.count || ProcessInfo.processInfo.systemUptime > stop { break }
    guard let data = request("Rex", ["block", "call", "process", "-b", block, "--timeout=1s"]),
      let processes = try? JSONDecoder().decode(TerminalProcesses.self, from: data)
    else { continue }
    for pid in pids.intersection(processes.pids) { result[pid] = block }
  }
  return result
}
func resolveCLI(_ event: Signal) -> String? {
  guard let pid = event.claudePID, let process = ClaudeStore().process(pid),
    process.startedAt == event.started, process.sessionId == event.target
  else { return nil }
  if let block = event.rexBlock, rexHas(pid, in: block) { return block }
  return rexBlocks(for: [pid])[pid]
}

// Never use the default scheme handler: the regular Claude app may be running too.
func openMagpie(_ event: Signal) -> RouteResult {
  let store = ClaudeStore()
  guard let file = store.locate(event.target), let original = store.record(file) else {
    return RouteResult(failure: "原会话已关闭或归档")
  }
  let wrappers = [
    home.appendingPathComponent("Applications/Claude Magpie.app"),
    URL(fileURLWithPath: "/Applications/Claude Magpie.app"),
  ]
  guard
    let wrapper = wrappers.first(where: {
      Bundle(url: $0)?.bundleIdentifier == "ai.usemagpie.claude-desktop"
    })
  else {
    return RouteResult(failure: "找不到 Claude Magpie")
  }
  let copy = wrapper.appendingPathComponent("Contents/Helpers/Claude.app")
  func running() -> NSRunningApplication? {
    NSRunningApplication.runningApplications(withBundleIdentifier: "com.anthropic.claudefordesktop")
      .first {
        $0.bundleURL?.resolvingSymlinksInPath().path == copy.resolvingSymlinksInPath().path
      }
  }
  func open(_ args: [String]) -> Bool {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: "/usr/bin/open")
    p.arguments = args
    p.standardError = FileHandle.nullDevice
    do {
      try p.run()
      p.waitUntilExit()
      return p.terminationStatus == 0
    } catch { return false }
  }
  let failure = RouteResult(failure: "未确认会话已打开，点击重试")
  if running() == nil {
    guard open([wrapper.path]) else { return failure }
    for _ in 0..<80 {
      if running()?.isFinishedLaunching == true { break }
      Thread.sleep(forTimeInterval: 0.15)
    }
  }
  guard let app = running(), app.isFinishedLaunching,
    let baseline = store.record(file), baseline.isArchived != true,
    baseline.sessionId == original.sessionId,
    open(["-a", copy.path, "claude://code/continue?session=" + original.sessionId])
  else { return failure }
  // A successful Launch Services handoff does not prove that the Code tab switched.
  for _ in 0..<48 {
    Thread.sleep(forTimeInterval: 0.15)
    guard let fresh = store.record(file), fresh.sessionId == event.target, fresh.isArchived != true
    else { continue }
    if (fresh.lastFocusedAt ?? 0) > (baseline.lastFocusedAt ?? 0) {
      return RouteResult(pid: app.processIdentifier)
    }
  }
  return failure
}

// Terminal and iTerm2 are addressed by the tty belonging to this live Claude process.
// Only send automation requests to the terminal that actually owns the process.
func focusTerminal(_ event: Signal) -> RouteResult {
  guard let pid = event.claudePID, let live = ClaudeStore().process(pid),
    live.sessionId == event.target, live.startedAt == event.started
  else { return RouteResult(failure: "原 CLI 会话已结束") }
  var parent = pid
  var terminal: String?
  for _ in 0..<12 {
    var b = proc_bsdinfo()
    let n = Int32(MemoryLayout.size(ofValue: b))
    guard parent > 1, proc_pidinfo(parent, PROC_PIDTBSDINFO, 0, &b, n) == n else { break }
    if let id = NSRunningApplication(processIdentifier: parent)?.bundleIdentifier,
      ["com.apple.Terminal", "com.googlecode.iterm2"].contains(id)
    {
      terminal = id
      break
    }
    parent = Int32(b.pbi_ppid)
  }
  guard let terminal else { return RouteResult(failure: "未找到原终端分屏") }
  let command = Process()
  let pipe = Pipe()
  command.executableURL = URL(fileURLWithPath: "/bin/ps")
  command.arguments = ["-p", String(pid), "-o", "tty="]
  command.standardOutput = pipe
  let failed = RouteResult(failure: "请检查终端自动化权限")
  do { try command.run() } catch { return failed }
  let data = pipe.fileHandleForReading.readDataToEndOfFile()
  command.waitUntilExit()
  guard command.terminationStatus == 0,
    let tty = String(data: data, encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines),
    tty.wholeMatch(of: /ttys[0-9]+/) != nil
  else { return failed }
  let script =
    terminal == "com.apple.Terminal"
    ? """
    tell application id "com.apple.Terminal"
      repeat with w in windows
        repeat with t in tabs of w
          if tty of t is "/dev/\(tty)" then
            set selected tab of w to t
            set miniaturized of w to false
            set index of w to 1
            activate
            if tty of selected tab of front window is "/dev/\(tty)" then return
          end if
        end repeat
      end repeat
    end tell
    error "Session unavailable"
    """
    : """
    tell application id "com.googlecode.iterm2"
      repeat with w in windows
        repeat with t in tabs of w
          repeat with s in sessions of t
            if tty of s is "/dev/\(tty)" then
              select w
              select t
              select s
              activate
              if tty of current session of current window is "/dev/\(tty)" then return
            end if
          end repeat
        end repeat
      end repeat
    end tell
    error "Session unavailable"
    """
  let p = Process()
  p.executableURL = URL(fileURLWithPath: "/usr/bin/osascript")
  p.arguments = ["-e", script]
  p.standardOutput = FileHandle.nullDevice
  p.standardError = FileHandle.nullDevice
  do {
    try p.run()
    p.waitUntilExit()
    return p.terminationStatus == 0 ? RouteResult() : failed
  } catch { return failed }
}
