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
  private var panel: SessionPanel?
  @Published private(set) var expanded = false
  @Published var selected: Conversation?
  @Published private(set) var preview = [Conversation]()
  private(set) var hidden = prefs.bool(forKey: "hideSessionBubble")
  private var anchorIndex = prefs.integer(forKey: "sessionPet")
  private var lastFrame: NSRect?
  private var lastSize = NSSize.zero
  private var lastAlert: NSRect?
  private var lastScreen: NSRect?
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
    refreshPreview()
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
      refreshPreview()
      warning = ""
    } catch { warning = "保存会话失败，请检查目录权限和磁盘空间" }
  }

  @Published private(set) var removed: Conversation?
  private var expireUndo: DispatchWorkItem?

  func remove(_ id: String) {
    guard let row = book.rows[id] else { return }
    update { $0.remove(id) }
    guard book.rows[id] == nil else { return }
    if selected?.id == id { selected = nil }
    expireUndo?.cancel()
    removed = row
    let timeout = DispatchWorkItem { [weak self] in self?.removed = nil }
    expireUndo = timeout
    DispatchQueue.main.asyncAfter(deadline: .now() + 5, execute: timeout)
  }

  func undo() {
    guard let row = removed else { return }
    update { book in
      guard book.rows[row.id] == nil else { return }
      book.dismissed[row.id] = nil
      book.accept(row)
    }
    if book.rows[row.id] != nil { removed = nil }
  }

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

  private func refreshPreview() {
    preview = Self.recent(book.rows.values)
    if let selected { self.selected = book.rows[selected.id] }
  }

  static func recent(_ rows: some Sequence<Conversation>) -> [Conversation] {
    func rank(_ row: Conversation) -> Int {
      switch row.state {
      case "blocked": return 0
      case "working": return 1
      default: return 2
      }
    }
    return Array(
      rows.sorted {
        if rank($0) != rank($1) { return rank($0) < rank($1) }
        if $0.time != $1.time { return $0.time > $1.time }
        return $0.id < $1.id
      }.prefix(3))
  }

  func attach(_ index: Int?) {
    guard let index, index != anchorIndex else { return }
    anchorIndex = index
    prefs.set(index, forKey: "sessionPet")
    lastFrame = nil
  }

  func toggleBubble(_ index: Int?) {
    attach(index)
    hidden.toggle()
    prefs.set(hidden, forKey: "hideSessionBubble")
    collapse()
    if !hidden && (!tracking || preview.isEmpty) { show(index, force: true) }
  }

  func collapse() {
    selected = nil
    expanded = false
    panel?.resignKey()
    follow()
  }

  func show(_ index: Int?, force: Bool = false, row: Conversation? = nil) {
    attach(index)
    if expanded && !force {
      collapse()
      return
    }
    hidden = false
    prefs.set(false, forKey: "hideSessionBubble")
    selected = row
    expanded = true
    follow()
    panel?.makeKeyAndOrderFront(nil)
  }

  func follow() {
    guard expanded || (!hidden && tracking && (!preview.isEmpty || removed != nil)) else {
      if panel?.isVisible == true { panel?.orderOut(nil) }
      return
    }
    let pets = controller.pets.filter { $0.visible && $0.panel.isVisible }
    let pet = pets.first { $0.index == anchorIndex } ?? pets.first
    let stage = controller.playground.panel
    guard pet != nil || stage.isVisible || expanded else {
      if panel?.isVisible == true { panel?.orderOut(nil) }
      return
    }
    guard
      let screen = pet?.boundsOnScreen ?? stage.screen?.visibleFrame ?? NSScreen.main?.visibleFrame
    else { return }
    let anchor =
      pet?.panel.frame
      ?? (stage.isVisible
        ? stage.frame : NSRect(x: screen.maxX - 250, y: screen.minY + 12, width: 1, height: 1))
    let size =
      expanded
      ? NSSize(width: min(screen.width - 16, 470), height: min(screen.height - 16, 390))
      : NSSize(width: 288, height: CGFloat(preview.count * 38 + 34))
    let alert = controller.alerts.occupied
    if panel == nil {
      let window = SessionPanel(
        contentRect: NSRect(origin: .zero, size: size),
        styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false)
      window.isOpaque = false
      window.backgroundColor = .clear
      window.hasShadow = true
      window.isReleasedWhenClosed = false
      window.hidesOnDeactivate = false
      window.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .ignoresCycle]
      window.contentView = SessionHost(rootView: SessionBubble(center: self))
      panel = window
    }
    guard let window = panel else { return }
    let level: NSWindow.Level = expanded ? .floating : (pet?.panel.level ?? .floating)
    if window.level != level { window.level = level }
    let pass = !expanded && prefs.bool(forKey: "pass")
    if window.ignoresMouseEvents != pass { window.ignoresMouseEvents = pass }
    if anchor != lastFrame || screen != lastScreen || size != lastSize || alert != lastAlert
      || !window.isVisible
    {
      let rect = Self.position(anchor, size, screen, alert)
      window.setFrame(rect, display: true)
      lastFrame = anchor
      lastSize = size
      lastAlert = alert
      lastScreen = screen
    }
    if !window.isVisible { window.orderFrontRegardless() }
  }

  static func position(_ pet: NSRect, _ size: NSSize, _ screen: NSRect, _ alert: NSRect?) -> NSRect
  {
    let bounds = screen.insetBy(dx: 8, dy: 8)
    let above = pet.maxY + 3
    let below = pet.minY - size.height - 3
    let x = min(bounds.maxX - size.width, max(bounds.minX, pet.midX - size.width / 2))
    let y = min(bounds.maxY - size.height, max(bounds.minY, pet.midY - size.height / 2))
    var options = [
      CGPoint(x: x, y: above), CGPoint(x: x, y: below),
      CGPoint(x: pet.minX - size.width - 5, y: y), CGPoint(x: pet.maxX + 5, y: y),
    ]
    if let alert, alert.intersects(NSRect(x: x, y: above, width: size.width, height: size.height)) {
      options.insert(CGPoint(x: x, y: alert.maxY + 5), at: 1)
    }
    for point in options {
      let rect = NSRect(origin: point, size: size)
      if bounds.contains(rect) && !rect.intersects(pet) && alert?.intersects(rect) != true {
        return rect
      }
    }
    return NSRect(
      x: x, y: max(bounds.minY, min(above, bounds.maxY - size.height)), width: size.width,
      height: size.height)
  }
}
