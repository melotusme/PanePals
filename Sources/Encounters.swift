import Cocoa

// The renderer writes this catalogue when the app is built. A cut number
// identifies a choreography in both the preview and the saved annotation.
struct Duet: Decodable {
  let code: Int
  let title: String
  static let idle = -1
  static let choices: [Int: [Duet]] = {
    guard let url = Bundle.main.url(forResource: "Duets", withExtension: "json"),
      let data = try? Data(contentsOf: url),
      let table = try? JSONDecoder().decode([Int: [Duet]].self, from: data)
    else { return [:] }
    return table
  }()
  static let extras = choices.flatMap { key, entries in
    entries.filter { key == idle ? (25...26).contains($0.code) : $0.code >= 100 }
  }.sorted { $0.code < $1.code }
  static func base(_ code: Int) -> Int { code >= 100 ? code - 100 : code }
}

// One lap in the original roles, then one with the roles exchanged.
struct Invitation {
  let choices: [Duet]
  private(set) var index = 0
  var swapped: Bool { index >= choices.count }
  var duet: Duet { choices[index % choices.count] }
  mutating func advance() { index = (index + 1) % (2 * choices.count) }
}

struct Encounter {
  let host: Pet
  let source: Int
  let box: CGRect
  var selection: Invitation
  var swapped: Bool { selection.swapped }
  var duet: Duet { selection.duet }
  let dock: DockTarget?

  // A slight brush of the wide transparent margins does not count.
  static func overlaps(_ guest: CGRect, _ host: CGRect, at point: CGPoint) -> Bool {
    let body = host.insetBy(dx: host.width * 0.17, dy: host.height * 0.09)
    return body.contains(point) || body.contains(CGPoint(x: guest.midX, y: guest.midY))
  }

  static func find(_ guest: Pet, at point: NSPoint, keeping prior: Encounter?) -> Encounter? {
    let visible = controller.pets.filter { $0.visible }
    guard visible.count == 2, guest.visible, let host = visible.first(where: { $0 !== guest })
    else { return nil }
    let stage = controller.playground
    var box = host.panel.frame
    var source = Duet.idle
    var dock: DockTarget?
    let guestBox = guest.dragFrame(at: point)
    if stage.contains(host) {
      guard stage.currentActors.count == 1, let kind = stage.currentKind,
        stage.hitSolo(at: point, guest: guestBox)
      else { return nil }
      source = kind
      box = stage.panel.frame
      dock = stage.currentDock
    } else {
      guard host.panel.isVisible, overlaps(guestBox, box, at: point) else { return nil }
      if host.nap {
        source = 13
      } else if host.dailyMotion == .jump || host.gesture.jumping {
        source = 2
      } else if host.queue.contains(where: { (18...20).contains($0.0) }) {
        source = 7
      }
    }
    guard let choices = Duet.choices[source], !choices.isEmpty else { return nil }
    let prior = prior.flatMap { $0.host === host && $0.source == source ? $0.selection : nil }
    return Encounter(
      host: host, source: source, box: box,
      selection: prior ?? Invitation(choices: choices), dock: dock)
  }
}

func verifyEncounters() {
  let host = CGRect(x: -830, y: 50, width: 148, height: 162)
  let side = host.offsetBy(dx: 130, dy: 0)
  precondition(!Encounter.overlaps(side, host, at: CGPoint(x: side.midX, y: side.midY)))
  precondition(Encounter.overlaps(host, host, at: .zero))
  precondition(Encounter.overlaps(side, host, at: CGPoint(x: host.midX, y: host.midY)))
  for k in [Duet.idle] + Array(0...14) + Array(18...24) + Array(27...30) {
    let choices = Duet.choices[k]!
    var turns = Invitation(choices: choices)
    precondition(choices.count >= 2)
    for reverse in [false, true] {
      for choice in choices {
        precondition(turns.swapped == reverse && turns.duet.code == choice.code)
        turns.advance()
      }
    }
    precondition(!turns.swapped && turns.duet.code == choices[0].code)
  }
  precondition(Duet.choices[15] == nil)
}
