import Foundation

func testAlerts() {
  testNested()
  var parser = EventDecoder()
  func agent(_ state: String, _ seq: Int) -> [Signal] {
    let json =
      #"{"result":{"type":"agent_list","agents":[{"pane_id":"w1:p3","agent_status":"\#(state)","completion_seq":\#(seq)}]}}"#
    return parser.herdr(Data(json.utf8))
  }
  precondition(agent("done", 3).isEmpty)
  precondition(agent("working", 3).first?.state == "working")
  precondition(agent("blocked", 3).first?.state == "blocked")
  precondition(agent("blocked", 3).isEmpty)
  precondition(agent("idle", 4).first?.state == "done")
  precondition(agent("idle", 4).isEmpty)
  precondition(agent("working", 4).first?.state == "working")
  precondition(agent("done", 5).first?.target == "w1:p3")
  precondition(agent("done", 5).isEmpty)
  parser.clear()
  precondition(agent("done", 6).isEmpty)
  let rex =
    #"{"payload":{"session_id":"session:test","event":{"type":"block_event","payload":{"block_id":"block:abc","name":"program_status_changed","payload":{"record":{"state":"blocked","msg":"private"}}}}}}"#
  let bytes = Data(rex.utf8)
  precondition(parser.rex(bytes)?.state == "blocked")
  precondition(parser.rex(bytes)?.target == "block:abc")
  precondition(
    parser.rex(Data(rex.replacingOccurrences(of: "blocked", with: "done").utf8))?.state == "done")
  precondition(
    parser.rex(Data(rex.replacingOccurrences(of: "block:abc", with: "--help").utf8)) == nil)
  precondition(
    parser.rex(
      Data(rex.replacingOccurrences(of: "program_status_changed", with: "clipboard_written").utf8))
      == nil)
  precondition(
    parser.rex(
      Data(
        rex.replacingOccurrences(of: "program_status_changed", with: "desktop_notification").utf8))?
      .state == "notice")
  precondition(parser.rex(Data("broken".utf8)) == nil)
  precondition(parser.rex(bytes)?.session == "session:test")
  let state: [String: Any] = [
    "session_id": "s", "active_window_id": "w",
    "windows": [["window_id": "w", "focused_block_id": "b"]],
  ]
  precondition(isFocused(state, "s", "w", "b"))
  precondition(!isFocused(state, "s", "another-window", "b"))
  precondition(!isFocused(state, "s", "w", "other"))
  precondition(!isFocused(state, "other", "w", "b"))
  print("Terminal event and focus checks passed")
}

func testClaude() throws {
  let root = fm.temporaryDirectory.appendingPathComponent(
    UUID().uuidString.replacingOccurrences(of: "-", with: ""))
  try fm.createDirectory(
    at: root, withIntermediateDirectories: false, attributes: [.posixPermissions: 0o700])
  defer { try? fm.removeItem(at: root) }
  let store = ClaudeStore(root: root)
  let folder = store.desktop.appendingPathComponent("profile/workspace")
  try fm.createDirectory(at: folder, withIntermediateDirectories: true)
  func process(_ status: String, _ time: Int64, _ started: Int64 = 1) -> ClaudeProcess {
    ClaudeProcess(
      pid: 2, sessionId: "cccccccccccccccccccccccccccccccc", entrypoint: "cli", kind: "interactive",
      startedAt: started, statusUpdatedAt: time, status: status, hostSessionId: nil)
  }
  let idle = process("idle", 10)
  let working = process("busy", 12)
  precondition(idle.change(from: nil) == nil)
  precondition(idle.change(from: idle) == nil)
  precondition(working.change(from: idle) == "working")
  precondition(process("waiting", 13).change(from: working) == "blocked")
  precondition(process("idle", 15).change(from: working) == "done")
  precondition(process("idle", 15).change(from: idle) == "done")
  precondition(process("idle", 15, 14).change(from: idle) == nil)
  precondition(process("error", 14).change(from: working) == "error")
  precondition(process("newState", 12).change(from: idle) == nil)
  for bad in ["last", "local_", "local_a&session=last", "../local_a", "local_a?x"] {
    precondition(!MagpieRecord.valid(bad))
  }
  let a = folder.appendingPathComponent("local_first.json")
  let b = folder.appendingPathComponent("local_second.json")
  func write(
    _ file: URL, _ id: String, _ prompt: Int64, _ finish: Int64, _ archived: Bool = false,
    _ error: Bool = false
  ) throws {
    let value: [String: Any] = [
      "sessionId": id, "cliSessionId": "cli-" + id, "lastTurnEdgeAt": finish,
      "latestUserFrameAt": prompt, "lastFocusedAt": finish, "isArchived": archived,
      "errorAt": error ? finish : 0,
    ]
    try JSONSerialization.data(withJSONObject: value).write(to: file, options: .atomic)
    try fm.setAttributes(
      [.modificationDate: Date(timeIntervalSince1970: Double(finish + prompt) / 1000)],
      ofItemAtPath: file.path)
  }
  try write(a, "local_first", 1, 2)
  try write(b, "local_second", 1, 2)
  let watcher = ClaudeWatcher(store: store)
  precondition(watcher.scan(cli: true, gui: true).isEmpty)
  let t = Int64(Date().timeIntervalSince1970 * 1000) + 500
  try write(a, "local_first", t, 2)
  try write(b, "local_second", t, t + 5)
  let changes = watcher.scan(cli: true, gui: true)
  precondition(changes.count == 2)
  precondition(changes.contains { $0.target == "local_first" && $0.state == "working" })
  precondition(changes.contains { $0.target == "local_second" && $0.state == "done" })
  precondition(watcher.scan(cli: true, gui: true).isEmpty)
  try write(a, "local_first", t, t + 12, false, true)
  let failed = watcher.scan(cli: true, gui: true)
  precondition(failed.count == 1 && failed.first?.state == "error")
  precondition(
    store.locate("local_first")?.resolvingSymlinksInPath().path == a.resolvingSymlinksInPath().path)
  try write(a, "local_first", t, t + 14, true)
  precondition(store.locate("local_first") == nil)
  try write(b, "local_first", t, t + 18)
  precondition(store.locate("local_second") == nil)
  try write(b, "local_second", t, t + 20)
  let duplicate = store.desktop.appendingPathComponent("local_second.json")
  try fm.copyItem(at: b, to: duplicate)
  precondition(store.locate("local_second") == nil)
  precondition(watcher.scan(cli: true, gui: false).isEmpty)
  precondition(watcher.scan(cli: true, gui: true).isEmpty)
  print("Claude transitions, concurrent sessions, duplicate, invalid and archived targets passed")
}

func testNested() {
  let root = "/config"
  let sockets = """
    p50
    d0x1
    n/config/sessions/lab/herdr.sock
    d0x2
    n/config/sessions/lab/herdr-client.sock
    p60
    d0x3
    n->0x2
    p61
    d0x4
    n->0x9
    """
  func host(_ text: String) -> HerdrHost? {
    HerdrHost.parse(text, server: 50, root: root)
  }
  precondition(host(sockets) == HerdrHost(server: 50, session: "lab", clients: [60]))
  precondition(host(sockets + "\np62\nd0x5\nn->0x2")?.clients == [60, 62])
  precondition(
    host(sockets.replacingOccurrences(of: "/sessions/lab", with: ""))?.session == "default")
  precondition(host(sockets.replacingOccurrences(of: "lab", with: "..")) == nil)
  precondition(host(sockets.replacingOccurrences(of: "lab", with: "--help")) == nil)
  precondition(
    host(sockets.replacingOccurrences(of: "->0x2", with: "->0x8"))?.clients.isEmpty == true)
  var e = Signal(
    source: ClaudeSource.cli, target: "first-abcd", state: "done",
    rexBlock: "block:outer", project: "example")
  let minimal = AlertDisplay()
  let detailed = AlertDisplay(showLayers: true)
  precondition(e.heading(minimal) == "Claude · example · ABCD ↗")
  precondition(e.heading(detailed) == "Claude · Rex · example · ABCD ↗")
  e.nested = true
  e.herdrPane = NestedPane(session: "default", pane: "w2:p3")
  precondition(e.heading(minimal) == "Claude · example · ABCD ↗")
  precondition(e.heading(detailed) == "Claude · Rex › Herdr · example · ABCD ↗")
  precondition(e.heading(AlertDisplay(hideProject: true)) == "Claude · ABCD ↗")
  precondition(
    e.heading(AlertDisplay(showLayers: true, hideProject: true)) == "Claude · Rex › Herdr · ABCD ↗")
  var privateName = e
  for name in ["REX", "tools-herdr", "Herdr_demo"] {
    privateName.project = name
    precondition(privateName.heading(minimal) == "Claude · ABCD ↗")
  }
  for source in ["Rex", "Herdr"] {
    let event = Signal(source: source, target: "pane", state: "blocked")
    precondition(!event.heading(minimal).contains(source))
    precondition(!event.heading(minimal, retry: true).contains(source))
    precondition(event.heading(detailed).contains(source))
    for text in ["未找到承载 Herdr 的 Rex 分屏", "请打开 Rex 后点击重试", "原 Herdr 会话已结束"] {
      precondition(!minimal.failure(text).contains(source))
      precondition(detailed.failure(text) == text)
    }
  }
  let gui = Signal(source: ClaudeSource.gui, target: "local_abcd", state: "done")
  precondition(gui.heading(minimal) == "Claude Magpie · ABCD ↗")
  precondition(e.aliases == ["Herdr.w2:p3", "Rex.block:outer"])
  e.herdrPane = NestedPane(session: "lab", pane: "w2:p3")
  precondition(e.aliases == ["Rex.block:outer"])
  let other = Signal(
    source: ClaudeSource.cli, target: "other-abcd", state: "done",
    rexBlock: "block:outer", project: "example", nested: true)
  precondition(!e.aliases.contains(other.key) && other.key != e.key)
  print("Herdr peer discovery, project labels and nested alert identity checks passed")
}
