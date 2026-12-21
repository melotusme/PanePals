import Cocoa
import SQLite3

struct Conversation: Codable, Identifiable, Equatable {
  let id: String
  var source, title, state, turn: String
  var time: Int64

  init(
    _ source: String, _ key: String, _ title: String?, _ state: String, _ turn: String,
    _ time: Int64
  ) {
    self.source = source
    id = source + "." + key
    let clean = (title ?? "").prefix(240).split(whereSeparator: { $0.isWhitespace }).joined(
      separator: " ")
    self.title = clean.isEmpty ? source + " · " + String(key.suffix(8)) : clean
    self.state = state
    self.turn = turn
    self.time = time
  }
}

func sessionNow() -> Int64 { Int64(Date().timeIntervalSince1970 * 1000) }

struct SessionSources {
  var root = home

  // Open both databases read-only. Never fetch prompts, responses or tool arguments.
  private func query(
    _ path: String, _ sql: String, since: Int64, attach: String? = nil,
    read: ([String]) -> Conversation?
  ) -> [Conversation]? {
    var db: OpaquePointer?
    defer { sqlite3_close(db) }
    guard
      sqlite3_open_v2(
        root.appendingPathComponent(path).path, &db,
        SQLITE_OPEN_READONLY | SQLITE_OPEN_URI, nil) == SQLITE_OK
    else { return nil }
    sqlite3_busy_timeout(db, 150)
    if let attach {
      var stmt: OpaquePointer?
      defer { sqlite3_finalize(stmt) }
      let uri = root.appendingPathComponent(attach).absoluteString + "?mode=ro"
      guard sqlite3_prepare_v2(db, "ATTACH ? AS history", -1, &stmt, nil) == SQLITE_OK,
        sqlite3_bind_text(stmt, 1, uri, -1, unsafeBitCast(-1, to: sqlite3_destructor_type.self))
          == SQLITE_OK,
        sqlite3_step(stmt) == SQLITE_DONE
      else { return nil }
    }
    var stmt: OpaquePointer?
    defer { sqlite3_finalize(stmt) }
    guard sqlite3_prepare_v2(db, sql, -1, &stmt, nil) == SQLITE_OK else { return nil }
    sqlite3_bind_int64(stmt, 1, since)
    var result = [Conversation]()
    while true {
      switch sqlite3_step(stmt) {
      case SQLITE_DONE: return result
      case SQLITE_ROW:
        let fields = (0..<sqlite3_column_count(stmt)).map { index in
          sqlite3_column_text(stmt, index).map { String(cString: $0) } ?? ""
        }
        if let row = read(fields) { result.append(row) }
      default: return nil
      }
    }
  }

  func codex(since: Int64) -> [Conversation]? {
    query(
      ".codex/state_5.sqlite",
      """
      SELECT t.id, substr(coalesce(nullif(t.name,''),t.title),1,240),
             h.status,h.turn_id,t.updated_at_ms,h.started_at,h.completed_at
      FROM threads t JOIN history.thread_turns h ON h.rowid=(
        SELECT rowid FROM history.thread_turns WHERE thread_id=t.id ORDER BY rollout_ordinal DESC LIMIT 1)
      WHERE t.updated_at >= ?1/1000 AND t.updated_at_ms >= ?1 AND t.archived=0
        AND t.source NOT LIKE '%subagent%' AND t.attached_thread_parent_id IS NULL
      """, since: since, attach: ".codex/thread_history_1.sqlite"
    ) { f in
      let states = [
        "inProgress": "working", "completed": "done", "failed": "error", "interrupted": "stopped",
      ]
      guard let state = states[f[2]], let time = Int64(f[4]) else { return nil }
      // A rename of an old, completed thread is not new activity.
      guard state == "working" || (Int64(f[6]) ?? Int64(f[5]) ?? 0) >= since / 1000 else {
        return nil
      }
      return Conversation("Codex", f[0], f[1], state, f[3], time)
    }
  }

  func openCode(since: Int64) -> [Conversation]? {
    query(
      ".local/share/opencode/opencode.db",
      """
      SELECT s.id,s.title,m.time_updated,json_extract(m.data,'$.role'),
        json_extract(m.data,'$.finish'),json_type(m.data,'$.error'),
        coalesce(json_extract(m.data,'$.parentID'),m.id)
      FROM session s JOIN message m ON m.id=(
        SELECT id FROM message WHERE session_id=s.id ORDER BY time_created DESC,id DESC LIMIT 1)
      WHERE s.parent_id IS NULL AND s.time_archived IS NULL AND m.time_updated >= ?1
      """, since: since
    ) { f in
      guard let time = Int64(f[2]) else { return nil }
      let state =
        !["", "null"].contains(f[5])
        ? "error" : (f[3] == "user" || ["", "tool-calls"].contains(f[4]) ? "working" : "done")
      return Conversation("OpenCode", f[0], f[1], state, f[6], time)
    }
  }

  // Each adapter atomically replaces one small JSON file per conversation.
  func external(since: Int64) -> [Conversation] {
    struct Entry: Decodable {
      let agent, session, title, state, turn: String
      let updatedAt: Int64
    }
    let dir = root.appendingPathComponent("Library/Application Support/PanePals/Events")
    let files =
      (try? FileManager.default.contentsOfDirectory(
        at: dir,
        includingPropertiesForKeys: [.contentModificationDateKey], options: [.skipsHiddenFiles]))
      ?? []
    return files.compactMap { url in
      guard url.pathExtension == "json",
        let time = try? url.resourceValues(forKeys: [.contentModificationDateKey])
          .contentModificationDate,
        time.timeIntervalSince1970 * 1000 >= Double(since) - 1000,
        let file = Pack.file(dir, url.lastPathComponent, limit: 16384),
        let data = try? Data(contentsOf: file),
        let item = try? JSONDecoder().decode(Entry.self, from: data),
        !item.agent.isEmpty, !item.session.isEmpty, !item.turn.isEmpty,
        item.updatedAt >= since, item.updatedAt <= sessionNow() + 5000,
        ["working", "blocked", "done", "error", "stopped", "idle"].contains(item.state)
      else { return nil }
      return Conversation(
        "Hook · " + item.agent, item.session, item.title, item.state, item.turn, item.updatedAt)
    }
  }

  struct OrcaReply: Decodable {
    struct Result: Decodable {
      struct Agent: Decodable {
        let orcaSessionId, agent, title: String?
        let state: String
        let updatedAt: Int64?
      }
      let agents: [Agent]
    }
    let result: Result
  }

  static func parseOrca(_ data: Data, since: Int64) -> [Conversation]? {
    guard let reply = try? JSONDecoder().decode(OrcaReply.self, from: data) else { return nil }
    return reply.result.agents.compactMap { entry in
      guard let id = entry.orcaSessionId, let time = entry.updatedAt, time >= since else {
        return nil
      }
      let state = entry.state == "waiting" ? "blocked" : entry.state
      return Conversation("Orca · " + (entry.agent ?? "Agent"), id, entry.title, state, "", time)
    }
  }

  func orca(since: Int64) -> [Conversation]? {
    let process = Process()
    let pipe = Pipe()
    process.executableURL = URL(
      fileURLWithPath: "/Applications/Orca.app/Contents/Resources/bin/orca")
    process.arguments = ["agent", "list", "--json"]
    process.standardOutput = pipe
    process.standardError = FileHandle.nullDevice
    process.standardInput = FileHandle.nullDevice
    do { try process.run() } catch { return nil }
    DispatchQueue.global().asyncAfter(deadline: .now() + 4) {
      if process.isRunning { process.terminate() }
    }
    let data = pipe.fileHandleForReading.readDataToEndOfFile()
    process.waitUntilExit()
    return process.terminationStatus == 0 ? Self.parseOrca(data, since: since) : nil
  }
}
