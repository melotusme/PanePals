import Cocoa

func testSessions() {
  let point = CGPoint(x: 40, y: -80)
  precondition(PetGesture.offset(point, mode: .shift, horizontal: false) == CGPoint(x: 0, y: -80))
  precondition(PetGesture.offset(point, mode: .option, horizontal: true) == CGPoint(x: 10, y: -20))
  precondition(PetGesture.offset(point, mode: .control, horizontal: true) == .zero)
  precondition(PetGesture.offset(point, mode: .command, horizontal: true) == point)
  precondition(PetMode([.control, .shift]) == .control && PetMode(.command) == .command)
  precondition(
    PetGesture.arc(0) == 0 && PetGesture.arc(1) == 0
      && PetGesture.arc(31.0 / 64) == 0 && PetGesture.arc(48.0 / 64) == 0
      && abs(PetGesture.arc(39.5 / 64) - 1) < 0.001)
  let screen = NSRect(x: -1200, y: 20, width: 1200, height: 760)
  let pet = NSRect(x: -160, y: 60, width: 154, height: 170)
  let size = NSSize(width: 288, height: 148)
  let above = SessionCenter.position(pet, size, screen, nil)
  precondition(screen.contains(above) && above.minY > pet.maxY)
  let moved = SessionCenter.position(pet, size, screen, above)
  precondition(!above.intersects(moved) && screen.contains(moved))
  let top = pet.offsetBy(dx: 0, dy: 540)
  precondition(SessionCenter.position(top, size, screen, nil).maxY < top.minY)
  let sample = ["done", "working", "blocked", "error"].enumerated().map { i, state in
    Conversation("Codex", String(i), "同名", state, "one", Int64(i))
  }
  precondition(SessionCenter.recent(sample).map(\.state) == ["blocked", "working", "error"])
  precondition(sample[0].threadURL == nil)
  var book = SessionBook()
  var a = Conversation("Codex", "alpha", "会话 A", "working", "first", 10)
  book.accept(a)
  book.accept(Conversation("Codex", "beta", "会话 A", "working", "other", 10))
  precondition(book.rows.count == 2)
  book.remove(a.id)
  a.state = "done"
  book.accept(a)
  precondition(book.rows.count == 1)
  a.turn = "second"
  book.accept(a)
  precondition(book.rows.count == 2)
  var terminal = Conversation("Herdr", "pane", nil, "working", "", 12)
  book.accept(terminal)
  book.remove(terminal.id)
  book.accept(terminal)
  precondition(book.rows[terminal.id] == nil)
  terminal.state = "done"
  book.accept(terminal)
  terminal.state = "working"
  book.accept(terminal)
  precondition(book.rows[terminal.id] != nil)
  book.remove(a.id)
  let encoded = try! JSONEncoder().encode(book)
  var restored = try! JSONDecoder().decode(SessionBook.self, from: encoded)
  restored.accept(a)
  precondition(restored.rows[a.id] == nil && restored.rows.count == 2)
  let page = ListPage(Array(0..<41), page: 5, size: 20)
  precondition(page.count == 3 && page.current == 3 && page.rows.first == 40)
  let data = Data(
    #"{"result":{"agents":[{"orcaSessionId":"a","agent":"pi","title":"test","state":"waiting","updatedAt":11},{"orcaSessionId":"b","state":"done","updatedAt":1}]}}"#
      .utf8)
  let rows = SessionSources.parseOrca(data, since: 10)
  precondition(rows?.count == 1 && rows?.first?.state == "blocked")
}
