import Foundation

// Herdr is a persistent server. A pane can outlive the Rex block that started it.
// Match an attached local TUI by its Unix socket peer, never by cwd or tab order.
struct HerdrHost: Equatable {
  let server: Int32
  let session: String
  let clients: Set<Int32>

  static func ancestor(of pid: Int32) -> Int32? {
    var current = pid
    for _ in 0..<24 {
      var info = proc_bsdinfo()
      let size = Int32(MemoryLayout.size(ofValue: info))
      guard current > 1, proc_pidinfo(current, PROC_PIDTBSDINFO, 0, &info, size) == size,
        info.pbi_uid == getuid()
      else { return nil }
      var name = [CChar](repeating: 0, count: 128)
      if proc_name(current, &name, UInt32(name.count)) > 0, String(cString: name) == "herdr" {
        return current
      }
      current = Int32(info.pbi_ppid)
    }
    return nil
  }

  static func parse(_ text: String, server: Int32, root: String) -> HerdrHost? {
    var pid: Int32?
    var device: String?
    var session: String?
    var sockets = Set<String>()
    var peers = [String: Set<Int32>]()
    for row in text.split(separator: "\n") {
      let value = String(row.dropFirst())
      switch row.first {
      case "p":
        pid = Int32(value)
        device = nil
      case "d": device = value
      case "n":
        if pid == server, value.hasPrefix(root + "/") {
          let relative = String(value.dropFirst(root.count + 1))
          if relative == "herdr.sock" { session = "default" }
          if relative.wholeMatch(of: #/sessions/[A-Za-z0-9_][A-Za-z0-9_.-]*/herdr\.sock/#) != nil {
            session = String(relative.split(separator: "/")[1])
          }
          if value.hasSuffix("/herdr-client.sock"), let device,
            device.wholeMatch(of: /0x[0-9a-fA-F]+/) != nil && device != "0x0"
          {
            sockets.insert(device)
          }
        } else if let pid, pid > 1, pid != server, value.hasPrefix("->") {
          peers[String(value.dropFirst(2)), default: []].insert(pid)
        }
        device = nil
      default: break
      }
    }
    guard let session else { return nil }
    return HerdrHost(
      server: server, session: session,
      clients: sockets.reduce(into: Set<Int32>()) { $0.formUnion(peers[$1] ?? []) })
  }

  static func discover(server: Int32) -> HerdrHost? {
    let p = Process()
    let pipe = Pipe()
    p.executableURL = URL(fileURLWithPath: "/usr/sbin/lsof")
    p.arguments = ["-nP", "-a", "-U", "-c", "/^herdr$/", "-u", String(getuid()), "-Fpdn"]
    p.standardOutput = pipe
    p.standardError = FileHandle.nullDevice
    do { try p.run() } catch { return nil }
    DispatchQueue.global().asyncAfter(deadline: .now() + 2) { if p.isRunning { p.terminate() } }
    let data = pipe.fileHandleForReading.readDataToEndOfFile()
    p.waitUntilExit()
    guard p.terminationStatus == 0, let text = String(data: data, encoding: .utf8) else {
      return nil
    }
    return parse(text, server: server, root: home.appendingPathComponent(".config/herdr").path)
  }

  private var prefix: [String] { session == "default" ? [] : ["--session", session] }
  private func call<T: Decodable>(_ args: [String], _ type: T.Type) -> T? {
    guard let data = request("Herdr", prefix + args) else { return nil }
    return (try? JSONDecoder().decode(Response<T>.self, from: data))?.result
  }
  private struct Response<T: Decodable>: Decodable { let result: T }
  private struct Listing: Decodable {
    struct Agent: Decodable {
      let pane_id: String
      let agent: String?
    }
    let agents: [Agent]
  }
  private struct Processes: Decodable {
    struct Info: Decodable {
      struct ProcessID: Decodable { let pid: Int32 }
      let foreground_processes: [ProcessID]
    }
    let process_info: Info
  }
  private struct Snapshot: Decodable {
    struct Focus: Decodable { let focused_pane_id: String? }
    let snapshot: Focus
  }

  func owns(_ pid: Int32, pane: String) -> Bool {
    guard pane.wholeMatch(of: /w[0-9]+:p[0-9]+/) != nil,
      let info = call(["pane", "process-info", "--pane", pane], Processes.self)
    else { return false }
    return info.process_info.foreground_processes.contains { $0.pid == pid }
  }

  func pane(for pid: Int32) -> String? {
    guard let list = call(["agent", "list"], Listing.self) else { return nil }
    for agent in list.agents where agent.agent?.lowercased() == "claude" {
      if owns(pid, pane: agent.pane_id) { return agent.pane_id }
    }
    return nil
  }

  func focus(_ pane: String, pid: Int32) -> Bool {
    guard owns(pid, pane: pane),
      request("Herdr", prefix + ["agent", "focus", pane]) != nil
    else { return false }
    for delay in [0.08, 0.2, 0.4] {
      Thread.sleep(forTimeInterval: delay)
      if call(["api", "snapshot"], Snapshot.self)?.snapshot.focused_pane_id == pane,
        owns(pid, pane: pane)
      {
        return true
      }
    }
    return false
  }
}

struct NestedPane: Equatable {
  let session: String
  let pane: String
  var defaultPane: String? { session == "default" ? pane : nil }
}

func focusNested(_ event: Signal, pids: Set<pid_t>, server: Int32) -> RouteResult {
  let failure = RouteResult(failure: "未确认 Herdr 面板，点击重试")
  guard let pid = event.claudePID, let original = ClaudeStore().process(pid),
    original.sessionId == event.target, original.startedAt == event.started
  else { return RouteResult(failure: "原 CLI 会话已结束") }
  guard let host = HerdrHost.discover(server: server),
    let pane = host.pane(for: pid)
  else { return failure }
  guard host.clients.count == 1, let client = host.clients.first else {
    return RouteResult(failure: "请只保留一个连接此会话的 Herdr 窗口")
  }
  guard let block = rexBlocks(for: [client])[client] else {
    return RouteResult(failure: "未找到承载 Herdr 的 Rex 分屏")
  }
  func live() -> Bool {
    guard let process = ClaudeStore().process(pid),
      process.sessionId == event.target, process.startedAt == event.started,
      HerdrHost.ancestor(of: pid) == server, rexHas(client, in: block)
    else { return false }
    return HerdrHost.discover(server: server)?.clients == [client]
  }
  guard live() else { return failure }
  let outer = route(Signal(source: "Rex", target: block, state: event.state), pids: pids)
  guard outer.failure == nil else { return outer }
  guard live(), host.focus(pane, pid: pid), live() else { return failure }
  return outer
}
