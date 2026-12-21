import Cocoa
import SwiftUI

struct SessionBook: Codable {
  var rows = [String: Conversation]()
  // Keep only source keys and turn identifiers for dismissed rows, never their titles.
  struct Dismissal: Codable, Equatable {
    let turn: String
    var waitingForEnd: Bool
  }
  var dismissed = [String: Dismissal]()

  mutating func remove(_ id: String) {
    if let old = rows.removeValue(forKey: id) {
      dismissed[id] = Dismissal(
        turn: old.turn, waitingForEnd: ["working", "blocked"].contains(old.state))
    }
  }

  mutating func accept(_ incoming: Conversation) {
    var item = incoming
    if let hidden = dismissed[item.id] {
      if hidden.turn.isEmpty {
        if hidden.waitingForEnd {
          if ["done", "error", "idle", "stopped"].contains(item.state) {
            dismissed[item.id]?.waitingForEnd = false
          }
          return
        }
        guard item.state == "working" else { return }
      } else if hidden.turn == item.turn {
        return
      }
      dismissed[item.id] = nil
    }
    if let old = rows[item.id] {
      guard old.time <= item.time else { return }
      if item.title == item.source + " · " + String(item.id.suffix(8)) { item.title = old.title }
    }
    rows[item.id] = item
  }
}

final class SessionCenter: ObservableObject {
  @Published private(set) var book = SessionBook()
  @Published var tracking = prefs.bool(forKey: "sessionTracking")
  @Published var warning = ""
  @Published var connections = [String]()
  private var timer: Timer?
  private var panel: NSPanel?
  private var since = sessionNow()
  private var codexCursor: Int64 = 0
  private var openCursor: Int64 = 0
  private var busy = false
  private var lastOrca: Int64 = 0
  private var orcaReady = false
  private let file = packsRoot.deletingLastPathComponent().appendingPathComponent("sessions.json")

  func start() {
    if fm.fileExists(atPath: file.path) {
      do { book = try JSONDecoder().decode(SessionBook.self, from: Data(contentsOf: file)) } catch {
        warning = "会话文件读取失败，已暂停写入"
        return
      }
    }
    for (key, row) in book.rows where ["working", "blocked"].contains(row.state) {
      book.rows[key]?.state = "unknown"
    }
    timer = Timer.scheduledTimer(withTimeInterval: 2, repeats: true) { [weak self] _ in self?.poll()
    }
    timer?.tolerance = 0.3
    poll()
  }

  func toggle() {
    tracking.toggle()
    prefs.set(tracking, forKey: "sessionTracking")
    since = sessionNow()
    connections = []
    poll()
  }

  private func update(_ change: (inout SessionBook) -> Void) {
    var next = book
    change(&next)
    guard next.rows != book.rows || next.dismissed != book.dismissed else { return }
    do {
      try fm.createDirectory(
        at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
      try JSONEncoder().encode(next).write(to: file, options: .atomic)
      try fm.setAttributes([.posixPermissions: 0o600], ofItemAtPath: file.path)
      book = next
      warning = ""
    } catch { warning = "保存会话失败，请检查目录权限和磁盘空间" }
  }

  func remove(_ id: String) { update { $0.remove(id) } }

  func record(_ event: Signal) {
    guard tracking, timer != nil else { return }
    let name = event.conversation ?? (AlertDisplay.current.hideProject ? nil : event.project)
    let row = Conversation(event.source, event.target, name, event.state, "", sessionNow())
    update { book in
      for alias in event.aliases { book.rows[alias] = nil }
      book.accept(row)
    }
  }

  private func poll() {
    guard tracking, !busy else { return }
    busy = true
    let now = sessionNow()
    let baseline = since
    let codexStart = max(baseline, codexCursor)
    let openStart = max(baseline, openCursor)
    let checkOrca = now - lastOrca >= 8000
    if checkOrca { lastOrca = now }
    let running =
      checkOrca
      && NSWorkspace.shared.runningApplications.contains {
        $0.bundleURL?.lastPathComponent == "Orca.app"
      }
    DispatchQueue.global(qos: .utility).async {
      let sources = SessionSources()
      let codex = sources.codex(since: codexStart)
      let openCode = sources.openCode(since: openStart)
      let external = sources.external(since: baseline)
      let orca = running ? sources.orca(since: baseline) : nil
      DispatchQueue.main.async {
        self.busy = false
        guard self.tracking, baseline == self.since else { return }
        if checkOrca { self.orcaReady = orca != nil }
        var connected = ["Claude"]
        if codex != nil {
          connected.append("Codex")
          self.codexCursor = now - 30000
        }
        if openCode != nil {
          connected.append("OpenCode")
          self.openCursor = now - 30000
        }
        if self.orcaReady { connected.append("Orca") }
        if connected != self.connections { self.connections = connected }
        let direct = (codex ?? []) + (openCode ?? [])
        self.update { book in
          for row in direct { book.accept(row) }
          for row in external { book.accept(row) }
          for row in orca ?? [] { book.accept(row) }
        }
      }
    }
  }

  func show(near anchor: NSRect?) {
    if let panel, panel.isVisible {
      panel.orderOut(nil)
      return
    }
    let window =
      panel
      ?? NSPanel(
        contentRect: NSRect(x: 0, y: 0, width: 484, height: 416),
        styleMask: [.titled, .closable, .resizable, .utilityWindow], backing: .buffered,
        defer: false)
    if panel == nil {
      panel = window
      window.title = "PanePals · Agent 会话"
      window.isReleasedWhenClosed = false
      window.hidesOnDeactivate = false
      window.level = .floating
      window.collectionBehavior = [.moveToActiveSpace, .fullScreenAuxiliary]
      window.contentView = NSHostingView(rootView: SessionList(center: self))
      window.minSize = NSSize(width: 466, height: 330)
      window.setContentSize(NSSize(width: 484, height: 416))
    }
    let pet = anchor ?? controller.pets.first(where: { $0.visible })?.panel.frame
    if let pet, let screen = NSScreen.screens.first(where: { $0.frame.intersects(pet) }) {
      let bounds = screen.visibleFrame.insetBy(dx: 8, dy: 8)
      let size = window.frame.size
      let y = pet.maxY + 6 + size.height <= bounds.maxY ? pet.maxY + 6 : pet.minY - size.height - 6
      window.setFrameOrigin(
        NSPoint(
          x: max(bounds.minX, min(pet.midX - size.width / 2, bounds.maxX - size.width)),
          y: max(bounds.minY, min(y, bounds.maxY - size.height))))
    } else {
      window.center()
    }
    NSApp.activate(ignoringOtherApps: true)
    window.makeKeyAndOrderFront(nil)
  }
}
