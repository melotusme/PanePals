import Foundation

func testSessions() {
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
